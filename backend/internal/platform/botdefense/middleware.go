// Package botdefense provides adaptive bot defense with pluggable challenge providers.
//
// This file contains Fiber middleware wrappers that expose BotDefenseManager
// as composable HTTP middleware. They are transport-layer only: they extract
// request signals, compute risk, and store results in fiber context locals.
// Handlers read those locals and apply policy, which keeps the middleware
// reusable across routes (OTP request, onboarding, challenge, etc.).
package botdefense

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v3"

	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
	"somotracker/internal/platform/metrics"
	"somotracker/internal/platform/middleware"
	"somotracker/internal/platform/ratelimit"
	"somotracker/internal/platform/turnstile"
)

// RequestExtractor extracts bot defense signals from an HTTP request.
// Implementations are provided by the handler that owns the request DTO,
// avoiding coupling between botdefense and any specific handler's request types.
type RequestExtractor func(c fiber.Ctx) (
	email string,          // normalized email
	turnstileToken string, // Turnstile token from request body
	powChallengeID string, // PoW challenge ID
	powNonce string,       // PoW nonce
	honeypotField string,  // honeypot field value
	err error,
)

// BotDefenseMiddleware exposes bot defense as composable Fiber middleware.
// Construct with NewBotDefenseMiddleware.
type BotDefenseMiddleware struct {
	botDefense *BotDefenseManager
	turnstile  turnstile.Verifier
	cfg        *config.Config
	keyBuilder ratelimit.KeyBuilder
	log        *logger.Logger
}

// NewBotDefenseMiddleware creates a new bot defense middleware.
func NewBotDefenseMiddleware(
	botDefense *BotDefenseManager,
	turnstile turnstile.Verifier,
	cfg *config.Config,
	keyBuilder ratelimit.KeyBuilder,
	log *logger.Logger,
) *BotDefenseMiddleware {
	return &BotDefenseMiddleware{
		botDefense: botDefense,
		turnstile:  turnstile,
		cfg:        cfg,
		keyBuilder: keyBuilder,
		log:        log,
	}
}

// AssessRisk extracts request signals, runs a preliminary risk assessment, and
// stores results in context locals. It does not block by itself — handlers
// read locals (riskScore, riskLevel, turnstileVerified, etc.) to decide policy.
func (m *BotDefenseMiddleware) AssessRisk(extract RequestExtractor) fiber.Handler {
	return func(c fiber.Ctx) error {
		normalizedEmail, turnstileToken, powChallengeID, powNonce, honeypotField, err := extract(c)
		if err != nil {
			return err
		}

		if normalizedEmail == "" || !strings.Contains(normalizedEmail, "@") {
			metrics.RecordAuthOTPRequest("invalid_email")
			return apperr.New(apperr.INVALID_REQUEST, "invalid email address")
		}

		// Store parsed values for downstream handlers and middleware.
		c.Locals("normalizedEmail", normalizedEmail)
		c.Locals("turnstileToken", turnstileToken)
		c.Locals("powChallengeID", powChallengeID)
		c.Locals("powNonce", powNonce)
		c.Locals("honeypotField", honeypotField)

		turnstileVerified := false

		// --- Phase 1: Quick risk signals (no Turnstile required yet) ---

		// Honeypot validation.
		honeypotTriggered := false
		if m.botDefense != nil && m.botDefense.HoneypotVal() != nil {
			if m.botDefense.HoneypotVal().Validate(map[string]string{m.cfg.BotHoneypotFieldPrefix: honeypotField}) {
				honeypotTriggered = true
				m.log.Warn("honeypot triggered", "email", m.keyBuilder.EmailLogID(normalizedEmail))
			}
		}
		c.Locals("honeypotTriggered", honeypotTriggered)

		// Dwell time validation.
		dwellTimeMs := int64(0)
		if m.botDefense != nil && m.botDefense.DwellValidator() != nil {
			cookieVal := c.Cookies(m.cfg.BFFDwellCookieName)
			if cookieVal != "" {
				if d, _, _, err := m.botDefense.DwellValidator().ValidateCookie(cookieVal); err == nil {
					dwellTimeMs = d
				}
			}
		}
		c.Locals("dwellTimeMs", dwellTimeMs)

		// Disposable domain check.
		disposableDomain := false
		if m.cfg.RateLimitDisposableDomains != "" {
			if atIdx := strings.Index(normalizedEmail, "@"); atIdx > 0 {
				domain := normalizedEmail[atIdx+1:]
				for _, d := range strings.Split(m.cfg.RateLimitDisposableDomains, ",") {
					d = strings.TrimSpace(strings.ToLower(d))
					if d == domain {
						disposableDomain = true
						break
					}
				}
			}
		}
		c.Locals("disposableDomain", disposableDomain)

		// Preliminary risk assessment WITHOUT Turnstile.
		preliminaryScore := 0
		if m.botDefense != nil {
			preliminarySignals := BaselineSignals{
				TurnstileSuccess:  false,
				DwellTimeMs:       dwellTimeMs,
				HoneypotTriggered: honeypotTriggered,
				PoWSolved:         false,
				DisposableDomain:  disposableDomain,
			}
			preliminaryScore, _, _ = m.botDefense.AssessRisk(c.Context(), preliminarySignals)
		}

		c.Locals("preliminaryScore", preliminaryScore)
		c.Locals("turnstileVerified", turnstileVerified)

		return c.Next()
	}
}

// requireTurnstile verifies a Turnstile token and returns whether verification
// succeeded. Extracted to avoid duplicating the verify + error-handling block.
func (m *BotDefenseMiddleware) verifyTurnstile(c fiber.Ctx, token string) (bool, error) {
	if m.turnstile == nil {
		return false, nil
	}

	remoteIP := c.Get("CF-Connecting-IP")
	if remoteIP == "" {
		remoteIP = c.IP()
	}

	result, err := m.turnstile.Verify(c.Context(), token, remoteIP)
	if err != nil {
		if errors.Is(err, turnstile.ErrUpstream) {
			return false, apperr.New(apperr.BAD_GATEWAY, "turnstile verification unavailable")
		}
		m.log.Error(c.Context(), err, "turnstile verification failed",
			"error_codes", result.ErrorCodes,
			"hostname", result.Hostname,
		)
		metrics.RecordAuthOTPRequest("turnstile_failed")
		return false, apperr.New(apperr.FORBIDDEN, "turnstile verification failed")
	}

	return true, nil
}

// RequireTurnstile performs step-up Turnstile verification when risk warrants it.
// If botDefense is not configured (e.g. tests) and a verifier is present, Turnstile
// is always required. Otherwise, Turnstile is required when the preliminary risk
// score meets the step-up threshold. Critical preliminary risk is blocked here.
func (m *BotDefenseMiddleware) RequireTurnstile() fiber.Handler {
	return func(c fiber.Ctx) error {
		turnstileToken, _ := c.Locals("turnstileToken").(string)
		normalizedEmail, _ := c.Locals("normalizedEmail").(string)
		preliminaryScore, _ := c.Locals("preliminaryScore").(int)

		turnstileVerified := false

		// When botDefense is not configured (e.g., tests), fall back to
		// always requiring Turnstile when a verifier is present.
		if m.botDefense == nil {
			if m.turnstile != nil {
				if turnstileToken == "" {
					return apperr.New(apperr.INVALID_REQUEST, "turnstile token required")
				}
				verified, err := m.verifyTurnstile(c, turnstileToken)
				if err != nil {
					return err
				}
				turnstileVerified = verified
			}
			c.Locals("turnstileVerified", turnstileVerified)
			return c.Next()
		}

		// Critical preliminary risk: block immediately.
		if preliminaryScore >= int(m.cfg.BotRiskBlockThreshold) {
			metrics.RecordAuthOTPRequest("blocked")
			metrics.RecordBotStepUp("critical")
			m.log.Warn("critical preliminary risk - blocking request",
				"score", preliminaryScore,
				"email", m.keyBuilder.EmailLogID(normalizedEmail),
			)
			return apperr.New(apperr.RATE_LIMITED, "request blocked due to high risk")
		}

		// Step-up: require Turnstile for medium/high preliminary risk.
		if preliminaryScore >= int(m.cfg.BotRiskStepUpThreshold) {
			if turnstileToken == "" {
				return apperr.New(apperr.INVALID_REQUEST, "turnstile token required")
			}
			if m.turnstile != nil {
				verified, err := m.verifyTurnstile(c, turnstileToken)
				if err != nil {
					return err
				}
				turnstileVerified = verified
			}
		}
		c.Locals("turnstileVerified", turnstileVerified)

		return c.Next()
	}
}

// VerifyPoW verifies a submitted Proof-of-Work solution if one was provided.
// Stores the result in c.Locals("powSolved").
func (m *BotDefenseMiddleware) VerifyPoW() fiber.Handler {
	return func(c fiber.Ctx) error {
		powSolved := false

		powChallengeID, _ := c.Locals("powChallengeID").(string)
		powNonce, _ := c.Locals("powNonce").(string)
		normalizedEmail, _ := c.Locals("normalizedEmail").(string)

		if powChallengeID != "" && powNonce != "" && m.botDefense != nil {
			verifyReq := VerifyRequest{
				ChallengeID:  powChallengeID,
				Type:         "pow",
				Solution:     PowSolution{Nonce: powNonce},
				EmailHash:    m.keyBuilder.EmailKey(normalizedEmail),
				ClientSubnet: middleware.ClientIPFromContext(c),
			}
			powResult, _ := m.botDefense.VerifyChallenge(c.Context(), verifyReq)
			powSolved = powResult.Valid
			if !powResult.Valid {
				m.log.Warn("pow verification failed", "error", powResult.Error)
			}
		}
		c.Locals("powSolved", powSolved)

		return c.Next()
	}
}

// FinalRiskAssessment computes the full risk score with the Turnstile result and
// applies the escalation policy (block / challenge-required / medium-PoW / low).
// Stores riskScore and riskLevel in context locals for handlers to read.
func (m *BotDefenseMiddleware) FinalRiskAssessment() fiber.Handler {
	return func(c fiber.Ctx) error {
		turnstileVerified, _ := c.Locals("turnstileVerified").(bool)
		dwellTimeMs, _ := c.Locals("dwellTimeMs").(int64)
		honeypotTriggered, _ := c.Locals("honeypotTriggered").(bool)
		powSolved, _ := c.Locals("powSolved").(bool)
		disposableDomain, _ := c.Locals("disposableDomain").(bool)
		normalizedEmail, _ := c.Locals("normalizedEmail").(string)

		// When botDefense is not configured, there is nothing to assess.
		if m.botDefense == nil {
			return c.Next()
		}

		// --- Phase 3: Full risk assessment WITH Turnstile result ---
		signals := BaselineSignals{
			TurnstileSuccess:  turnstileVerified,
			DwellTimeMs:       dwellTimeMs,
			HoneypotTriggered: honeypotTriggered,
			PoWSolved:         powSolved,
			DisposableDomain:  disposableDomain,
		}

		riskScore, riskLevel, _ := m.botDefense.AssessRisk(c.Context(), signals)
		metrics.RecordBotRiskScore("otp_request", float64(riskScore))

		switch riskLevel {
		case RiskLevelCritical:
			metrics.RecordAuthOTPRequest("blocked")
			metrics.RecordBotStepUp("critical")
			m.log.Warn("critical risk level - blocking request",
				"score", riskScore,
				"email", m.keyBuilder.EmailLogID(normalizedEmail),
			)
			return apperr.New(apperr.RATE_LIMITED, "request blocked due to high risk")
		case RiskLevelHigh:
			metrics.RecordBotStepUp("high")
			m.log.Warn("high risk level - step-up required", "score", riskScore)
			return apperr.New(apperr.CHALLENGE_REQUIRED, "additional verification required").WithDetails(fiber.Map{
				"type":    "webauthn",
				"message": "Please use your passkey to continue",
			})
		case RiskLevelMedium:
			m.log.Info(c.Context(), "medium risk level - increased PoW", "score", riskScore)
			c.Locals("increasedPoW", true)
		}

		c.Locals("riskScore", riskScore)
		c.Locals("riskLevel", string(riskLevel))

		return c.Next()
	}
}
