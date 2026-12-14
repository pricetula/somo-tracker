package handler

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"somotracker/internal/auth/service"
	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/botdefense"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/email"
	"somotracker/internal/platform/logger"
	"somotracker/internal/platform/metrics"
	"somotracker/internal/platform/middleware"
	"somotracker/internal/platform/ratelimit"
	"somotracker/internal/platform/rbac"
	"somotracker/internal/platform/redis"
	"somotracker/internal/platform/turnstile"
	"somotracker/internal/platform/validation"
)

// Handler is the HTTP handler for the auth domain.
type Handler struct {
	svc                  *service.Service
	cfg                  *config.Config
	log                  *logger.Logger
	turnstile            turnstile.Verifier
	rateLimiter          ratelimit.Limiter
	keyBuilder           ratelimit.KeyBuilder
	botDefense           *botdefense.BotDefenseManager
	validator            *validation.Validator
	sessionCookieName    string
	onboardingCookieName string
	rbacCfg              rbac.MiddlewareConfig
}

// New creates an auth handler.
func New(svc *service.Service, cfg *config.Config, log *logger.Logger, rateLimiter ratelimit.Limiter, keyBuilder ratelimit.KeyBuilder, redisClient *redis.Client, rbacCfg rbac.MiddlewareConfig) *Handler {
	sessionCookieName := cfg.SessionCookieName
	// Derive onboarding cookie name from session cookie name
	onboardingCookieName := deriveOnboardingCookieName(sessionCookieName)

	// Turnstile verifier for OTP request protection
	var ts turnstile.Verifier
	if cfg.TurnstileSecretKey != "" {
		ts = turnstile.New(turnstile.Config{
			SecretKey:    cfg.TurnstileSecretKey,
			SiteKey:      cfg.TurnstileSiteKey,
			ExpectedHost: cfg.TurnstileExpectedHost,
		})
	}

	// Bot defense manager with Redis-backed PoW challenges
	botDefense := botdefense.NewBotDefenseManagerWithSiteKey(
		redisClient,
		cfg.POWSecret,
		cfg.POWBaseDifficulty,
		cfg.POWChallengeTTLSeconds,
		ts,
		cfg.TurnstileSiteKey,
		cfg.BFFDwellCookieName,
		cfg.RateLimitKeyHMACSecret, // reuse HMAC secret for dwell cookie
		cfg.BFFDwellSubHumanMS,
		cfg.BFFDwellStaleMS,
		cfg.BotHoneypotFieldPrefix,
		cfg.BotRiskStepUpThreshold,
		cfg.BotRiskBlockThreshold,
		cfg.BotRiskCriticalThreshold,
		cfg.RateLimitCriticalBudgetPct,
		keyBuilder,
		cfg.RateLimitOTPSendBudgetPerDay,
	)

	// Shared request validator.
	val := validation.New()

	log.Info(context.Background(), "auth handler initialized",
		"session_cookie", sessionCookieName,
		"onboarding_cookie", onboardingCookieName,
		"app_env", cfg.AppEnv,
		"is_production", cfg.IsProduction(),
		"turnstile_enabled", ts != nil,
		"rate_limiter_enabled", rateLimiter != nil,
		"bot_defense_enabled", true,
	)

	return &Handler{
		svc:                  svc,
		cfg:                  cfg,
		log:                  log,
		turnstile:            ts,
		rateLimiter:          rateLimiter,
		keyBuilder:           keyBuilder,
		botDefense:           botDefense,
		validator:            val,
		sessionCookieName:    sessionCookieName,
		onboardingCookieName: onboardingCookieName,
		rbacCfg:              rbacCfg,
	}
}

// deriveOnboardingCookieName derives the onboarding cookie name from session cookie name.
// If session cookie starts with "__Host-", onboarding cookie must also start with "__Host-".
func deriveOnboardingCookieName(sessionCookieName string) string {
	if strings.HasPrefix(sessionCookieName, "__Host-") {
		return "__Host-needs_onboarding"
	}
	return "needs_onboarding"
}

// RequestOTPRequest is the request body for POST /api/v1/auth/otp/request.
type RequestOTPRequest struct {
	Email          string       `json:"email" validate:"required,email,max=254"`
	TurnstileToken string       `json:"turnstile_token,omitempty" validate:"omitempty,max=2048"`
	PowSolution    *PowSolution `json:"pow_solution,omitempty" validate:"omitempty"`
	HoneypotField  string       `json:"honeypot_field,omitempty"` // Hidden honeypot field, bots may fill it in
}

// PowSolution represents a Proof-of-Work solution.
type PowSolution struct {
	ChallengeID string `json:"challenge_id" validate:"required,uuid"`
	Nonce       string `json:"nonce" validate:"required,max=128"`
}

// RequestOTPResponse is the response body.
type RequestOTPResponse struct {
	OK          bool   `json:"ok"`
	Message     string `json:"message"`
	ChallengeID string `json:"challenge_id"`
}

// VerifyOTPRequest is the request body for POST /api/v1/auth/otp/verify.
type VerifyOTPRequest struct {
	ChallengeID string `json:"challenge_id" validate:"required,uuid"`
	Code        string `json:"code" validate:"required,len=6,numeric"`
}

// VerifyOTPResponse is the response body.
// SessionToken is NOT returned to the browser - it's only set via HttpOnly cookie.
type VerifyOTPResponse struct {
	OK              bool   `json:"ok"`
	Message         string `json:"message"`
	NeedsOnboarding bool   `json:"needs_onboarding"`
}

// ChallengeRequest is the request body for POST /api/v1/auth/challenge.
type ChallengeRequest struct {
	Action       string `json:"action" validate:"required,oneof=otp_request onboard"`
	EmailHash    string `json:"email_hash" validate:"required,max=128"`
	ClientSubnet string `json:"client_subnet" validate:"required,max=64"`
}

// ChallengeResponse is the response body for challenge issuance.
type ChallengeResponse struct {
	ChallengeID string `json:"challenge_id"`
	Type        string `json:"type"` // "pow" | "turnstile"
	Difficulty  int    `json:"difficulty,omitempty"`
	Seed        string `json:"seed,omitempty"`
	ExpiresAt   string `json:"expires_at,omitempty"`
	SiteKey     string `json:"site_key,omitempty"`
	Action      string `json:"action,omitempty"`
}

// OnboardRequest is the request body for POST /api/v1/auth/onboard.
type OnboardRequest struct {
	OrganizationName  string       `json:"organization_name" validate:"required,max=255"`
	SchoolName        string       `json:"school_name" validate:"required,max=255"`
	UserName          string       `json:"user_name" validate:"required,max=255"`
	CountryID         string       `json:"country_id" validate:"required,uuid"`
	EducationSystemID string       `json:"education_system_id" validate:"required,uuid"`
	PowSolution       *PowSolution `json:"pow_solution,omitempty" validate:"omitempty"`
	HoneypotField     string       `json:"-"`
}

// RecoveryRequest is the request body for POST /api/v1/auth/recovery.
type RecoveryRequest struct {
	TargetUserID string `json:"target_user_id" validate:"required,uuid"`
	NewEmail     string `json:"new_email" validate:"required,email,max=254"`
	Reason       string `json:"reason" validate:"required,max=1024"`
}

// RecoveryResponse is the response body for POST /api/v1/auth/recovery.
type RecoveryResponse struct {
	OK      bool   `json:"ok"`
	Message string `json:"message"`
}

// SessionResponse is the response body for GET /api/v1/auth/session.
type SessionResponse struct {
	OK              bool   `json:"ok"`
	Authenticated   bool   `json:"authenticated"`
	SessionType     string `json:"session_type,omitempty"`
	NeedsOnboarding bool   `json:"needs_onboarding,omitempty"`
}

// botDefenseMiddleware runs step-up bot defense before OTP request processing.
// Low-risk requests proceed without Turnstile; medium/high-risk requests are
// challenged with Turnstile. Short-circuits with an error response for
// critical risk.
func (h *Handler) botDefenseMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		var req RequestOTPRequest
		if err := h.validator.BindAndValidate(c, &req); err != nil {
			return err
		}

		normalizedEmail := email.NormalizeEmail(req.Email)
		if normalizedEmail == "" || !strings.Contains(normalizedEmail, "@") {
			metrics.RecordAuthOTPRequest("invalid_email")
			return apperr.New(apperr.INVALID_REQUEST, "invalid email address")
		}

		// Set parsed values for handler
		c.Locals("normalizedEmail", normalizedEmail)
		c.Locals("turnstileToken", req.TurnstileToken)
		c.Locals("powSolution", req.PowSolution)
		c.Locals("honeypotField", req.HoneypotField)

		// --- Phase 1: Quick risk signals (no Turnstile required yet) ---
		turnstileVerified := false

		// Honeypot validation
		if h.botDefense != nil && h.botDefense.HoneypotVal() != nil {
			if h.botDefense.HoneypotVal().Validate(map[string]string{h.cfg.BotHoneypotFieldPrefix: req.HoneypotField}) {
				h.log.Warn("honeypot triggered", "email", h.keyBuilder.EmailLogID(normalizedEmail))
				c.Locals("honeypotTriggered", true)
			}
		}

		// Dwell time validation
		dwellTimeMs := int64(0)
		if h.botDefense != nil && h.botDefense.DwellValidator() != nil {
			cookieVal := c.Cookies(h.cfg.BFFDwellCookieName)
			if cookieVal != "" {
				if d, _, _, err := h.botDefense.DwellValidator().ValidateCookie(cookieVal); err == nil {
					dwellTimeMs = d
				}
			}
		}
		c.Locals("dwellTimeMs", dwellTimeMs)

		// Disposable domain check
		if h.cfg.RateLimitDisposableDomains != "" {
			if atIdx := strings.Index(normalizedEmail, "@"); atIdx > 0 {
				domain := normalizedEmail[atIdx+1:]
				for _, d := range strings.Split(h.cfg.RateLimitDisposableDomains, ",") {
					d = strings.TrimSpace(strings.ToLower(d))
					if d == domain {
						c.Locals("disposableDomain", true)
						break
					}
				}
			}
		}

		// Preliminary risk assessment WITHOUT Turnstile
		preliminaryScore := 0
		if h.botDefense != nil {
			preliminarySignals := botdefense.BaselineSignals{
				TurnstileSuccess:  false,
				DwellTimeMs:       dwellTimeMs,
				HoneypotTriggered: c.Locals("honeypotTriggered") != nil,
				PoWSolved:         false,
				DisposableDomain:  c.Locals("disposableDomain") != nil,
			}
			preliminaryScore, _, _ = h.botDefense.AssessRisk(c.Context(), preliminarySignals)
		}

		// --- Phase 2: Step-up decision ---
		// When botDefense is not configured (e.g., tests), fall back to
		// always requiring Turnstile when a verifier is present.
		if h.botDefense == nil {
			if h.turnstile != nil {
				if req.TurnstileToken == "" {
					return apperr.New(apperr.INVALID_REQUEST, "turnstile token required")
				}
				remoteIP := c.Get("CF-Connecting-IP")
				if remoteIP == "" {
					remoteIP = c.IP()
				}
				result, err := h.turnstile.Verify(c.Context(), req.TurnstileToken, remoteIP)
				if err != nil {
					if errors.Is(err, turnstile.ErrUpstream) {
						return apperr.New(apperr.BAD_GATEWAY, "turnstile verification unavailable")
					}
					h.log.Error(c.Context(), err, "turnstile verification failed",
						"error_codes", result.ErrorCodes,
						"hostname", result.Hostname,
					)
					metrics.RecordAuthOTPRequest("turnstile_failed")
					return apperr.New(apperr.FORBIDDEN, "turnstile verification failed")
				}
				turnstileVerified = true
			}
			c.Locals("turnstileVerified", turnstileVerified)
			return c.Next()
		}

		// Low risk: skip Turnstile entirely, proceed with minimal friction.
		// Medium/high risk: require Turnstile verification.
		// Critical risk: block immediately.
		if preliminaryScore >= int(h.cfg.BotRiskBlockThreshold) {
			metrics.RecordAuthOTPRequest("blocked")
			metrics.RecordBotStepUp("critical")
			h.log.Warn("critical preliminary risk - blocking request", "score", preliminaryScore, "email", h.keyBuilder.EmailLogID(normalizedEmail))
			return apperr.New(apperr.RATE_LIMITED, "request blocked due to high risk")
		}

		if preliminaryScore >= int(h.cfg.BotRiskStepUpThreshold) {
			// Require Turnstile for medium/high preliminary risk
			if req.TurnstileToken == "" {
				return apperr.New(apperr.INVALID_REQUEST, "turnstile token required")
			}
			if h.turnstile != nil {
				remoteIP := c.Get("CF-Connecting-IP")
				if remoteIP == "" {
					remoteIP = c.IP()
				}
				result, err := h.turnstile.Verify(c.Context(), req.TurnstileToken, remoteIP)
				if err != nil {
					if errors.Is(err, turnstile.ErrUpstream) {
						return apperr.New(apperr.BAD_GATEWAY, "turnstile verification unavailable")
					}
					h.log.Error(c.Context(), err, "turnstile verification failed",
						"error_codes", result.ErrorCodes,
						"hostname", result.Hostname,
					)
					metrics.RecordAuthOTPRequest("turnstile_failed")
					return apperr.New(apperr.FORBIDDEN, "turnstile verification failed")
				}
				turnstileVerified = true
			}
		}
		c.Locals("turnstileVerified", turnstileVerified)

		// PoW verification
		powSolved := false
		if req.PowSolution != nil && h.botDefense != nil {
			verifyReq := botdefense.VerifyRequest{
				ChallengeID:  req.PowSolution.ChallengeID,
				Type:         "pow",
				Solution:     botdefense.PowSolution{Nonce: req.PowSolution.Nonce},
				EmailHash:    h.keyBuilder.EmailKey(normalizedEmail),
				ClientSubnet: middleware.ClientIPFromContext(c),
			}
			powResult, _ := h.botDefense.VerifyChallenge(c.Context(), verifyReq)
			powSolved = powResult.Valid
			if !powResult.Valid && req.PowSolution != nil {
				h.log.Warn("pow verification failed", "error", powResult.Error)
			}
		}
		c.Locals("powSolved", powSolved)

		// --- Phase 3: Full risk assessment WITH Turnstile result ---
		signals := botdefense.BaselineSignals{
			TurnstileSuccess:  turnstileVerified,
			DwellTimeMs:       dwellTimeMs,
			HoneypotTriggered: c.Locals("honeypotTriggered") != nil,
			PoWSolved:         powSolved,
			DisposableDomain:  c.Locals("disposableDomain") != nil,
		}

		if h.botDefense != nil {
			riskScore, riskLevel, _ := h.botDefense.AssessRisk(c.Context(), signals)
			metrics.RecordBotRiskScore("otp_request", float64(riskScore))

			switch riskLevel {
			case botdefense.RiskLevelCritical:
				metrics.RecordAuthOTPRequest("blocked")
				metrics.RecordBotStepUp("critical")
				h.log.Warn("critical risk level - blocking request", "score", riskScore, "email", h.keyBuilder.EmailLogID(normalizedEmail))
				return apperr.New(apperr.RATE_LIMITED, "request blocked due to high risk")
			case botdefense.RiskLevelHigh:
				metrics.RecordBotStepUp("high")
				h.log.Warn("high risk level - step-up required", "score", riskScore)
				return apperr.New(apperr.CHALLENGE_REQUIRED, "additional verification required").WithDetails(fiber.Map{
					"type":    "webauthn",
					"message": "Please use your passkey to continue",
				})
			case botdefense.RiskLevelMedium:
				h.log.Info(c.Context(), "medium risk level - increased PoW", "score", riskScore)
				c.Locals("increasedPoW", true)
			}

			c.Locals("riskScore", riskScore)
			c.Locals("riskLevel", string(riskLevel))
		}

		return c.Next()
	}
}

// @Summary      Request OTP
// @Description  Request a verification code via email
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body RequestOTPRequest true "OTP request"
// @Success      200 {object} RequestOTPResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      429 {object} apperr.ErrorResponse
// @Router       /api/v1/auth/otp/request [post]
func (h *Handler) RequestOTP(c fiber.Ctx) error {
	// Read values set by botDefenseMiddleware, or parse directly if called standalone
	normalizedEmail, _ := c.Locals("normalizedEmail").(string)
	if normalizedEmail == "" {
		var req RequestOTPRequest
		if err := h.validator.BindAndValidate(c, &req); err != nil {
			return err
		}
		normalizedEmail = email.NormalizeEmail(req.Email)
		if normalizedEmail == "" || !strings.Contains(normalizedEmail, "@") {
			metrics.RecordAuthOTPRequest("invalid_email")
			return apperr.New(apperr.INVALID_REQUEST, "invalid email address")
		}
	}

	// Rate limit per email (before any OTP generation or DB access).
	if h.rateLimiter != nil {
		emailKey := h.keyBuilder.EmailKey(normalizedEmail)
		start := time.Now()
		decision, err := h.rateLimiter.Allow(c.Context(), emailKey, h.cfg.RateLimitOTPRequestEmail, 15*time.Minute)
		decision = ratelimit.ApplyShadowMode(h.cfg, "otp_request_email", decision)
		metrics.RecordRateLimitCheckDuration("otp_request_email", time.Since(start).Seconds())
		if err != nil {
			h.log.Error(c.Context(), err, "email rate limit check failed", "email", h.keyBuilder.EmailLogID(normalizedEmail))
			metrics.RecordRateLimitFailOpen("otp_request_email")
			return apperr.New(apperr.INTERNAL_ERROR, "rate limit check failed")
		}
		if !decision.Allowed {
			metrics.RecordRateLimitDecision("otp_request_email", "denied")
			metrics.RecordRateLimit429("otp_request_email")
			metrics.RecordAuthOTPRequest("rate_limited")
			h.setRateLimitHeaders(c, decision)
			return apperr.New(apperr.RATE_LIMITED, "too many requests for this email")
		}
		metrics.RecordRateLimitDecision("otp_request_email", "allowed")
		h.setRateLimitHeaders(c, decision)
	}

	// Rate limit per IP (from BFF via X-Client-IP header).
	if h.rateLimiter != nil {
		clientIP := middleware.ClientIPFromContext(c)
		if clientIP == "" {
			remoteIP := c.Get("CF-Connecting-IP")
			if remoteIP == "" {
				remoteIP = c.IP()
			}
			clientIP = ratelimit.NormalizeIP(remoteIP)
		}
		ipKey := ratelimit.BuildKey("otp_request", "ip", clientIP)
		start := time.Now()
		decision, err := h.rateLimiter.Allow(c.Context(), ipKey, h.cfg.RateLimitOTPRequestIP, 15*time.Minute)
		decision = ratelimit.ApplyShadowMode(h.cfg, "otp_request_ip", decision)
		metrics.RecordRateLimitCheckDuration("otp_request_ip", time.Since(start).Seconds())
		if err != nil {
			h.log.Error(c.Context(), err, "IP rate limit check failed", "ip", clientIP)
			metrics.RecordRateLimitFailOpen("otp_request_ip")
			return apperr.New(apperr.INTERNAL_ERROR, "rate limit check failed")
		}
		if !decision.Allowed {
			metrics.RecordRateLimitDecision("otp_request_ip", "denied")
			metrics.RecordRateLimit429("otp_request_ip")
			metrics.RecordAuthOTPRequest("rate_limited")
			h.setRateLimitHeaders(c, decision)
			return apperr.New(apperr.RATE_LIMITED, "too many requests from this IP")
		}
		metrics.RecordRateLimitDecision("otp_request_ip", "allowed")
		h.setRateLimitHeaders(c, decision)
	}

	// Domain velocity check
	if h.rateLimiter != nil {
		if atIdx := strings.Index(normalizedEmail, "@"); atIdx > 0 {
			domain := normalizedEmail[atIdx+1:]
			domainKey := h.keyBuilder.DomainKey(domain)
			start := time.Now()
			decision, err := h.rateLimiter.Allow(c.Context(), domainKey, h.cfg.RateLimitOTPDomainVelocityPerHour, time.Hour)
			metrics.RecordRateLimitCheckDuration("otp_request_domain", time.Since(start).Seconds())
			if err != nil {
				h.log.Error(c.Context(), err, "domain velocity check failed", "domain", domain)
				metrics.RecordRateLimitFailOpen("otp_request_domain")
			} else if !decision.Allowed {
				metrics.RecordRateLimitDecision("otp_request_domain", "denied")
				h.setRateLimitHeaders(c, decision)
				c.Locals("domainVelocityExceeded", true)
			} else {
				metrics.RecordRateLimitDecision("otp_request_domain", "allowed")
				h.setRateLimitHeaders(c, decision)
			}
		}
	}

	// Consume the provider-send budget only after request validation,
	// Turnstile verification, PoW evaluation, and risk assessment have
	// completed. Earlier request-abuse counters protect those stages.
	if h.rateLimiter != nil {
		globalKey := h.keyBuilder.GlobalKey()
		start := time.Now()
		decision, err := h.rateLimiter.Allow(c.Context(), globalKey, h.cfg.RateLimitOTPSendBudgetPerDay, 24*time.Hour)
		decision = ratelimit.ApplyShadowMode(h.cfg, "otp_request_global", decision)
		metrics.RecordRateLimitCheckDuration("otp_request_global", time.Since(start).Seconds())
		if err != nil {
			h.log.Error(c.Context(), err, "global OTP budget check failed")
			metrics.RecordRateLimitFailOpen("otp_request_global")
			return apperr.New(apperr.INTERNAL_ERROR, "rate limit check failed")
		}
		if !decision.Allowed {
			metrics.RecordRateLimitDecision("otp_request_global", "denied")
			metrics.RecordRateLimit429("otp_request_global")
			metrics.RecordAuthOTPRequest("rate_limited")
			h.setRateLimitHeaders(c, decision)
			return apperr.New(apperr.RATE_LIMITED, "daily OTP limit exceeded")
		}
		metrics.RecordRateLimitDecision("otp_request_global", "allowed")
		if decision.Limit > 0 {
			metrics.SetBrevoBudgetUtilization("general", float64(decision.Current)/float64(decision.Limit))
		}
		h.setRateLimitHeaders(c, decision)
	}

	resp, err := h.svc.RequestOTP(c.Context(), service.RequestOTPRequest{
		Email: normalizedEmail,
	})
	if err != nil {
		metrics.RecordAuthOTPRequest("internal_error")
		return err
	}

	metrics.RecordAuthOTPRequest("sent")
	return c.Status(http.StatusOK).JSON(resp)
}

// @Summary      Issue challenge
// @Description  Issue PoW/Turnstile challenge
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body ChallengeRequest true "Challenge request"
// @Success      200 {object} ChallengeResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      500 {object} apperr.ErrorResponse
// @Router       /api/v1/auth/challenge [post]
func (h *Handler) IssueChallenge(c fiber.Ctx) error {
	var req ChallengeRequest
	if err := h.validator.BindAndValidate(c, &req); err != nil {
		return err
	}

	if h.botDefense == nil {
		return apperr.New(apperr.INTERNAL_ERROR, "bot defense not configured")
	}

	challengeReq := botdefense.ChallengeRequest{
		Action:        req.Action,
		EmailHash:     req.EmailHash,
		ClientSubnet:  req.ClientSubnet,
		RiskScore:     0, // Would be computed from signals
		ReturningUser: false,
	}

	resp, err := h.botDefense.IssueChallenge(c.Context(), challengeReq)
	if err != nil {
		h.log.Error(c.Context(), err, "issue challenge failed")
		metrics.RecordBotChallenge("pow", "failed")
		return apperr.New(apperr.INTERNAL_ERROR, "failed to issue challenge")
	}

	metrics.RecordBotChallenge(resp.Type, "issued")

	return c.Status(http.StatusOK).JSON(ChallengeResponse{
		ChallengeID: resp.ChallengeID,
		Type:        resp.Type,
		Difficulty:  resp.Difficulty,
		Seed:        resp.Seed,
		ExpiresAt:   resp.ExpiresAt.Format(time.RFC3339),
		SiteKey:     resp.SiteKey,
		Action:      resp.Action,
	})
}

// @Summary      Verify OTP
// @Description  Verify a 6-digit OTP code and create a session
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body VerifyOTPRequest true "OTP verification"
// @Success      200 {object} VerifyOTPResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      429 {object} apperr.ErrorResponse
// @Router       /api/v1/auth/otp/verify [post]
func (h *Handler) VerifyOTP(c fiber.Ctx) error {
	var req VerifyOTPRequest
	if err := h.validator.BindAndValidate(c, &req); err != nil {
		return err
	}

	challengeID, err := uuid.Parse(req.ChallengeID)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid challenge ID")
	}

	// Rate limit per challenge (max 5 attempts per challenge) — checked before DB lookup
	if h.rateLimiter != nil {
		challengeKey := h.keyBuilder.ChallengeKey(req.ChallengeID)
		decision, err := h.rateLimiter.Allow(c.Context(), challengeKey, h.cfg.OTPVerifyMaxAttemptsPerChallenge, 10*time.Minute)
		decision = ratelimit.ApplyShadowMode(h.cfg, "otp_verify", decision)
		if err != nil {
			h.log.Error(c.Context(), err, "challenge rate limit check failed", "challenge_id", req.ChallengeID)
			return apperr.New(apperr.INTERNAL_ERROR, "rate limit check failed")
		}
		if !decision.Allowed {
			h.setRateLimitHeaders(c, decision)
			return apperr.New(apperr.RATE_LIMITED, "max attempts exceeded for this challenge")
		}
		h.setRateLimitHeaders(c, decision)
	}

	resp, err := h.svc.VerifyOTP(c.Context(), service.VerifyOTPRequest{
		ChallengeID: challengeID,
		Code:        req.Code,
		ClientIP:    c.Get("X-Client-IP"),
	})
	if err != nil {
		metrics.RecordAuthOTPVerifyAttempt("failed")
		return err
	}

	metrics.RecordAuthOTPVerifyAttempt("success")

	// If verification succeeded and a session token was returned, set the cookie
	if resp.OK && resp.SessionToken != "" {
		sessionTTL := h.cfg.SessionAbsoluteTimeout()
		if resp.NeedsOnboarding {
			sessionTTL = 30 * time.Minute
			// Set onboarding flag cookie so frontend proxy can route without
			// calling the backend. HttpOnly so JS can't read it, but proxy.ts
			// (server-side) can.
			h.setOnboardingCookie(c, "true", int(sessionTTL.Seconds()))
		}
		h.setSessionCookie(c, resp.SessionToken, time.Now().Add(sessionTTL))
	}

	// Return response WITHOUT session_token - it's in the HttpOnly cookie
	return c.Status(http.StatusOK).JSON(VerifyOTPResponse{
		OK:              resp.OK,
		Message:         resp.Message,
		NeedsOnboarding: resp.NeedsOnboarding,
	})
}

// @Summary      Onboard user
// @Description  Complete organization onboarding and upgrade session
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body OnboardRequest true "Onboard request"
// @Success      200 {object} map[string]interface{}
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      429 {object} apperr.ErrorResponse
// @Router       /api/v1/auth/onboard [post]
func (h *Handler) Onboard(c fiber.Ctx) error {
	var req OnboardRequest
	if err := h.validator.BindAndValidate(c, &req); err != nil {
		return err
	}

	// Read session token from cookie
	sessionToken := c.Cookies(h.sessionCookieName)
	if sessionToken == "" {
		return apperr.New(apperr.UNAUTHENTICATED, "session required")
	}

	// Hash the token to look up the session
	tokenHash := service.HashToken(sessionToken)

	session, err := h.svc.GetSessionByTokenHash(c.Context(), tokenHash)
	if err != nil {
		return apperr.New(apperr.UNAUTHENTICATED, "invalid session")
	}

	if session.SessionType != "temporary" {
		metrics.RecordAuthOnboarding("invalid_session")
		return apperr.New(apperr.INVALID_REQUEST, "session is not temporary")
	}

	// Rate limit per user (onboard is expensive).
	// Use a dedicated onboard:user key so it doesn't share the global:user
	// key with the global middleware and session handler (which have much
	// higher limits and would otherwise consume the onboard budget).
	if h.rateLimiter != nil {
		userKey := ratelimit.BuildKey("onboard", "user", session.UserID.String())
		decision, err := h.rateLimiter.Allow(c.Context(), userKey, h.cfg.RateLimitOnboardUserPerMin, time.Minute)
		decision = ratelimit.ApplyShadowMode(h.cfg, "onboard", decision)
		if err != nil {
			h.log.Error(c.Context(), err, "onboard rate limit check failed", "user_id", session.UserID)
			return apperr.New(apperr.INTERNAL_ERROR, "rate limit check failed")
		}
		if !decision.Allowed {
			metrics.RecordAuthOnboarding("rate_limited")
			h.setRateLimitHeaders(c, decision)
			return apperr.New(apperr.RATE_LIMITED, "too many onboarding attempts")
		}
		h.setRateLimitHeaders(c, decision)
	}

	// Rate limit per IP for onboard (prevents IP-based brute force of onboarding).
	if h.rateLimiter != nil && h.cfg.RateLimitOnboardIPPerMin > 0 {
		clientIP := middleware.ClientIPFromContext(c)
		if clientIP == "" {
			clientIP = ratelimit.NormalizeIP(c.IP())
		}
		onboardIPKey := ratelimit.BuildKey("onboard", "ip", clientIP)
		onboardIPDecision, err := h.rateLimiter.Allow(c.Context(), onboardIPKey, h.cfg.RateLimitOnboardIPPerMin, time.Minute)
		onboardIPDecision = ratelimit.ApplyShadowMode(h.cfg, "onboard", onboardIPDecision)
		if err != nil {
			h.log.Error(c.Context(), err, "onboard IP rate limit check failed", "ip", clientIP)
			return apperr.New(apperr.INTERNAL_ERROR, "rate limit check failed")
		}
		if !onboardIPDecision.Allowed {
			metrics.RecordAuthOnboarding("rate_limited")
			h.setRateLimitHeaders(c, onboardIPDecision)
			return apperr.New(apperr.RATE_LIMITED, "too many onboarding attempts from this IP")
		}
		h.setRateLimitHeaders(c, onboardIPDecision)
	}

	// Complete onboarding. The service rotates the session token: the old
	// temporary session is revoked and a new full session is created with
	// the active school set and an extended expiry.
	var countryID, educationSystemID uuid.NullUUID
	if parsed, err := uuid.Parse(req.CountryID); err == nil {
		countryID = uuid.NullUUID{UUID: parsed, Valid: true}
	}
	if parsed, err := uuid.Parse(req.EducationSystemID); err == nil {
		educationSystemID = uuid.NullUUID{UUID: parsed, Valid: true}
	}
	newToken, err := h.svc.Onboard(c.Context(), session.UserID, session.OrganizationID, tokenHash, req.OrganizationName, req.SchoolName, req.UserName, countryID, educationSystemID)
	if err != nil {
		metrics.RecordAuthOnboarding("internal_error")
		return err
	}

	metrics.RecordAuthOnboarding("success")

	// Set the new full-session cookie with extended expiry
	sessionTTL := h.cfg.SessionAbsoluteTimeout()
	h.setSessionCookie(c, newToken, time.Now().Add(sessionTTL))

	// Clear onboarding flag cookie
	h.clearOnboardingCookie(c)

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"ok":               true,
		"message":          "Onboarding complete",
		"needs_onboarding": false,
	})
}

// @Summary      Get session
// @Description  Get current session info
// @Tags         auth
// @Produce      json
// @Success      200 {object} SessionResponse
// @Failure      429 {object} apperr.ErrorResponse
// @Router       /api/v1/auth/session [get]
func (h *Handler) Session(c fiber.Ctx) error {
	sessionToken := c.Cookies(h.sessionCookieName)

	// Rate limit per user or IP (session polling doesn't consume global budget).
	if h.rateLimiter != nil && sessionToken != "" {
		tokenHash := service.HashToken(sessionToken)
		if sess, err := h.svc.GetSessionByTokenHash(c.Context(), tokenHash); err == nil {
			userKey := ratelimit.BuildKey("session", "user", sess.UserID.String())
			decision, err := h.rateLimiter.Allow(c.Context(), userKey, h.cfg.RateLimitSessionUserPerMin, time.Minute)
			decision = ratelimit.ApplyShadowMode(h.cfg, "session", decision)
			if err != nil {
				h.log.Error(c.Context(), err, "session rate limit check failed", "user_id", sess.UserID)
				return apperr.New(apperr.INTERNAL_ERROR, "rate limit check failed")
			}
			if !decision.Allowed {
				h.setRateLimitHeaders(c, decision)
				return apperr.New(apperr.RATE_LIMITED, "too many session requests")
			}
			h.setRateLimitHeaders(c, decision)
		} else {
			// Fallback to IP when no valid session
			clientIP := middleware.ClientIPFromContext(c)
			if clientIP == "" {
				clientIP = ratelimit.NormalizeIP(c.IP())
			}
			ipKey := ratelimit.BuildKey("session", "ip", clientIP)
			decision, err := h.rateLimiter.Allow(c.Context(), ipKey, h.cfg.RateLimitSessionIPPerMin, time.Minute)
			decision = ratelimit.ApplyShadowMode(h.cfg, "session", decision)
			if err != nil {
				h.log.Error(c.Context(), err, "session rate limit check failed", "ip", clientIP)
				return apperr.New(apperr.INTERNAL_ERROR, "rate limit check failed")
			}
			if !decision.Allowed {
				h.setRateLimitHeaders(c, decision)
				return apperr.New(apperr.RATE_LIMITED, "too many session requests")
			}
			h.setRateLimitHeaders(c, decision)
		}
	}

	if sessionToken == "" {
		return c.Status(http.StatusOK).JSON(SessionResponse{
			OK:            true,
			Authenticated: false,
		})
	}

	tokenHash := service.HashToken(sessionToken)

	session, err := h.svc.GetSessionByTokenHash(c.Context(), tokenHash)
	if err != nil {
		return c.Status(http.StatusOK).JSON(SessionResponse{
			OK:            true,
			Authenticated: false,
		})
	}

	// Determine if onboarding is needed based on session type
	needsOnboarding := session.SessionType == "temporary"

	return c.Status(http.StatusOK).JSON(SessionResponse{
		OK:              true,
		Authenticated:   true,
		SessionType:     session.SessionType,
		NeedsOnboarding: needsOnboarding,
	})
}

// @Summary      Logout
// @Description  Log out and clear session cookies
// @Tags         auth
// @Produce      json
// @Success      200 {object} map[string]interface{}
// @Router       /api/v1/auth/logout [post]
func (h *Handler) Logout(c fiber.Ctx) error {
	sessionToken := c.Cookies(h.sessionCookieName)
	if sessionToken != "" {
		tokenHash := service.HashToken(sessionToken)
		if err := h.svc.RevokeSession(c.Context(), tokenHash, "logout"); err != nil {
			h.log.Error(c.Context(), err, "failed to revoke session on logout")
		}
	}
	h.clearSessionCookie(c)
	h.clearOnboardingCookie(c)
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"ok":      true,
		"message": "logged out",
	})
}

// @Summary      Recover account
// @Description  Recover a user account by updating their email and invalidating all sessions.
//
//	Requires admin role. The admin must be in the same organization as the target user.
//
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body RecoveryRequest true "Account recovery request"
// @Success      200 {object} RecoveryResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      401 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Failure      429 {object} apperr.ErrorResponse
// @Router       /api/v1/auth/recovery [post]
func (h *Handler) Recovery(c fiber.Ctx) error {
	var req RecoveryRequest
	if err := h.validator.BindAndValidate(c, &req); err != nil {
		return err
	}

	// Read session token from cookie
	sessionToken := c.Cookies(h.sessionCookieName)
	if sessionToken == "" {
		return apperr.New(apperr.UNAUTHENTICATED, "session required")
	}

	// Hash the token to look up the session
	tokenHash := service.HashToken(sessionToken)

	session, err := h.svc.GetSessionByTokenHash(c.Context(), tokenHash)
	if err != nil {
		return apperr.New(apperr.UNAUTHENTICATED, "invalid session")
	}

	if session.SessionType != "full" {
		return apperr.New(apperr.INVALID_REQUEST, "full session required")
	}

	// Rate limit per admin (recovery is expensive and sensitive)
	if h.rateLimiter != nil {
		adminKey := ratelimit.BuildKey("recovery", "admin", session.UserID.String())
		decision, err := h.rateLimiter.Allow(c.Context(), adminKey, h.cfg.RateLimitRecoveryAdminPerMin, time.Minute)
		decision = ratelimit.ApplyShadowMode(h.cfg, "recovery", decision)
		if err != nil {
			h.log.Error(c.Context(), err, "recovery rate limit check failed", "admin_id", session.UserID)
			return apperr.New(apperr.INTERNAL_ERROR, "rate limit check failed")
		}
		if !decision.Allowed {
			h.setRateLimitHeaders(c, decision)
			return apperr.New(apperr.RATE_LIMITED, "too many recovery attempts")
		}
		h.setRateLimitHeaders(c, decision)
	}

	// Parse target user ID
	targetUserID, err := uuid.Parse(req.TargetUserID)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid target user ID")
	}

	// Perform account recovery
	if err := h.svc.RecoverAccount(c.Context(), session.UserID, targetUserID, req.NewEmail, req.Reason); err != nil {
		metrics.RecordAuthRecovery("failed")
		return err
	}

	metrics.RecordAuthRecovery("success")
	return c.Status(http.StatusOK).JSON(RecoveryResponse{
		OK:      true,
		Message: "Account recovered successfully",
	})
}

// RegisterRoutes registers auth routes under /api/v1/auth.
func (h *Handler) RegisterRoutes(auth fiber.Router) {
	// Content-Type validation applies to all auth routes as a safety net.
	// Individual handlers still call BindAndValidate for field-level checks.
	auth.Use(validation.ContentTypeMiddleware())

	auth.Post("/otp/request", h.botDefenseMiddleware(), h.RequestOTP)
	auth.Post("/otp/verify", h.VerifyOTP)
	auth.Post("/onboard", h.Onboard)
	auth.Post("/recovery", rbac.RequireAdmin(h.rbacCfg), h.Recovery)
	auth.Get("/session", h.Session)
	auth.Post("/logout", h.Logout)
	auth.Post("/challenge", h.IssueChallenge) // New: PoW/Turnstile challenge endpoint
}

// secureCookie returns true if the cookie should be Secure.
// In production (APP_ENV=production), always true because TLS is terminated at load balancer.
// In dev, false for HTTP localhost.
func (h *Handler) secureCookie() bool {
	return h.cfg.IsProduction()
}

// setSessionCookie sets the session cookie on the response.
func (h *Handler) setSessionCookie(c fiber.Ctx, token string, expiresAt time.Time) {
	maxAge := int(time.Until(expiresAt).Seconds())
	if maxAge < 0 {
		maxAge = 0
	}
	c.Cookie(&fiber.Cookie{
		Name:     h.sessionCookieName,
		Value:    token,
		Path:     "/",
		HTTPOnly: true,
		Secure:   h.secureCookie(),
		SameSite: fiber.CookieSameSiteLaxMode,
		MaxAge:   maxAge,
		// NO Domain attribute - __Host- cookies forbid it
	})
}

// clearSessionCookie clears the session cookie.
func (h *Handler) clearSessionCookie(c fiber.Ctx) {
	c.Cookie(&fiber.Cookie{
		Name:     h.sessionCookieName,
		Value:    "",
		Path:     "/",
		HTTPOnly: true,
		Secure:   h.secureCookie(),
		SameSite: fiber.CookieSameSiteLaxMode,
		MaxAge:   -1,
		// NO Domain attribute
	})
}

// setOnboardingCookie sets the needs_onboarding flag cookie.
func (h *Handler) setOnboardingCookie(c fiber.Ctx, value string, maxAgeSeconds int) {
	c.Cookie(&fiber.Cookie{
		Name:     h.onboardingCookieName,
		Value:    value,
		Path:     "/",
		HTTPOnly: true,
		Secure:   h.secureCookie(),
		SameSite: fiber.CookieSameSiteLaxMode,
		MaxAge:   maxAgeSeconds,
		// NO Domain attribute
	})
}

// clearOnboardingCookie removes the needs_onboarding flag cookie.
func (h *Handler) clearOnboardingCookie(c fiber.Ctx) {
	c.Cookie(&fiber.Cookie{
		Name:     h.onboardingCookieName,
		Value:    "",
		Path:     "/",
		HTTPOnly: true,
		Secure:   h.secureCookie(),
		SameSite: fiber.CookieSameSiteLaxMode,
		MaxAge:   -1,
		// NO Domain attribute
	})
}

// setRateLimitHeaders sets standard rate limit headers on the response.
func (h *Handler) setRateLimitHeaders(c fiber.Ctx, d ratelimit.Decision) {
	c.Set("RateLimit-Limit", fmt.Sprintf("%d", d.Limit))
	c.Set("RateLimit-Remaining", fmt.Sprintf("%d", d.Remaining))
	c.Set("RateLimit-Reset", fmt.Sprintf("%d", int(d.ResetAfter.Seconds())))
	c.Set("X-RateLimit-Limit", fmt.Sprintf("%d", d.Limit))
	c.Set("X-RateLimit-Remaining", fmt.Sprintf("%d", d.Remaining))
	c.Set("X-RateLimit-Reset", fmt.Sprintf("%d", time.Now().Add(d.ResetAfter).Unix()))
	if d.RetryAfter > 0 {
		c.Set("Retry-After", fmt.Sprintf("%d", int(d.RetryAfter.Seconds())))
	}
}
