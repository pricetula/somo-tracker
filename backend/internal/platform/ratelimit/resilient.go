// Package ratelimit provides Redis-backed rate limiting with in-memory fallback.
package ratelimit

import (
	"context"
	"time"

	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
	"somotracker/internal/platform/metrics"
)

// resilientLimiter wraps a Redis Limiter with an in-memory fallback.
// When Redis is unavailable, requests are routed to the token bucket fallback.
type resilientLimiter struct {
	redis    Limiter
	fallback *FallbackLimiter
	cfg      *config.Config
	log      *logger.Logger
}

// NewResilientLimiter creates a limiter that falls back to in-memory token
// buckets when Redis is unavailable.
func NewResilientLimiter(redis Limiter, fallback *FallbackLimiter, cfg *config.Config, log *logger.Logger) *resilientLimiter {
	return &resilientLimiter{
		redis:    redis,
		fallback: fallback,
		cfg:      cfg,
		log:      log,
	}
}

// Allow checks the rate limit, trying Redis first and falling back to
// in-memory buckets on error.
func (rl *resilientLimiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (Decision, error) {
	// Try Redis first
	decision, err := rl.redis.Allow(ctx, key, limit, window)
	if err != nil {
		// Redis unavailable - fall back to in-memory token bucket
		rl.log.Error(ctx, err, "redis rate limit unavailable, using fallback", "key", key)
		metrics.RecordRateLimitFailOpen("fallback")

		return rl.fallbackAllow(key, limit, window), nil
	}

	return decision, nil
}

// fallbackAllow uses the in-memory token bucket as a fallback.
func (rl *resilientLimiter) fallbackAllow(key string, limit int, window time.Duration) Decision {
	bucket := rl.fallback.getOrCreateBucket(key)
	allowed := bucket.Allow()

	remaining := bucket.Remaining()
	if remaining < 0 {
		remaining = 0
	}

	// RetryAfter is based on refill rate: time needed to accumulate 1 token.
	var retryAfter time.Duration
	if !allowed {
		retryAfter = time.Duration(float64(time.Second) / rl.fallback.refillRate)
	}

	return Decision{
		Allowed:    allowed,
		Current:    int64(limit - remaining),
		Limit:      limit,
		Remaining:  int64(remaining),
		ResetAfter: window,
		RetryAfter: retryAfter,
	}
}

// isShadowMode returns true if the given tier is configured in shadow mode.
// In shadow mode, rate limiting is evaluated but requests are not blocked.
func (rl *resilientLimiter) IsShadowMode(tier string) bool {
	mode := rl.cfg.RateLimitMode
	switch tier {
	case "otp_request":
		if rl.cfg.RateLimitModeOTPRequest != "" {
			mode = rl.cfg.RateLimitModeOTPRequest
		}
	case "otp_verify":
		if rl.cfg.RateLimitModeOTPVerify != "" {
			mode = rl.cfg.RateLimitModeOTPVerify
		}
	case "onboard":
		if rl.cfg.RateLimitModeOnboard != "" {
			mode = rl.cfg.RateLimitModeOnboard
		}
	case "session":
		if rl.cfg.RateLimitModeSession != "" {
			mode = rl.cfg.RateLimitModeSession
		}
	case "global":
		if rl.cfg.RateLimitModeGlobal != "" {
			mode = rl.cfg.RateLimitModeGlobal
		}
	}
	return mode == "shadow"
}

// shouldEnforce checks if a tier should enforce (not shadow). Returns the
// decision and whether it should be enforced. In shadow mode, the decision
// is returned but allowed is forced to true.
func (rl *resilientLimiter) WithShadow(tier string, decision Decision) Decision {
	if rl.IsShadowMode(tier) {
		decision.Allowed = true
	}
	return decision
}

// ApplyShadowMode returns a decision with Allowed forced to true when the
// tier is configured in shadow mode. In shadow mode, rate limiting decisions
// are evaluated and recorded but never block requests.
func ApplyShadowMode(cfg *config.Config, tier string, decision Decision) Decision {
	mode := cfg.RateLimitMode
	switch tier {
	case "otp_request":
		if cfg.RateLimitModeOTPRequest != "" {
			mode = cfg.RateLimitModeOTPRequest
		}
	case "otp_verify":
		if cfg.RateLimitModeOTPVerify != "" {
			mode = cfg.RateLimitModeOTPVerify
		}
	case "onboard":
		if cfg.RateLimitModeOnboard != "" {
			mode = cfg.RateLimitModeOnboard
		}
	case "session":
		if cfg.RateLimitModeSession != "" {
			mode = cfg.RateLimitModeSession
		}
	case "global":
		if cfg.RateLimitModeGlobal != "" {
			mode = cfg.RateLimitModeGlobal
		}
	}
	if mode == "shadow" {
		decision.Allowed = true
	}
	return decision
}
