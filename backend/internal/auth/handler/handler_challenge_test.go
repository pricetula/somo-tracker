package handler

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"somotracker/internal/platform/botdefense"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/httpserver"
	"somotracker/internal/platform/logger"
	"somotracker/internal/platform/turnstile"
)

// TestIssueChallenge_RedisUnavailable_ReturnsCanonicalError verifies that a
// Redis failure during PoW challenge issuance does not panic or return an
// empty successful response when Turnstile is configured.
func TestIssueChallenge_RedisUnavailable_ReturnsCanonicalError(t *testing.T) {
	ts := &mockTurnstile{
		result:  &turnstile.Result{Success: true, Hostname: "example.com"},
		siteKey: "test-site-key",
	}
	h := newTestHandler(ts, &mockLimiter{}, &mockKeyBuilder{})
	h.botDefense = botdefense.NewBotDefenseManagerWithSiteKey(
		nil,
		h.cfg.POWSecret,
		h.cfg.POWBaseDifficulty,
		h.cfg.POWChallengeTTLSeconds,
		ts,
		h.cfg.TurnstileSiteKey,
		h.cfg.BFFDwellCookieName,
		h.cfg.RateLimitKeyHMACSecret,
		h.cfg.BFFDwellSubHumanMS,
		h.cfg.BFFDwellStaleMS,
		h.cfg.BotHoneypotFieldPrefix,
		h.cfg.BotRiskStepUpThreshold,
		h.cfg.BotRiskBlockThreshold,
		h.cfg.BotRiskCriticalThreshold,
		h.cfg.RateLimitCriticalBudgetPct,
		h.keyBuilder,
		h.cfg.RateLimitOTPSendBudgetPerDay,
	)

	app := httpserver.New(&config.Config{CORSOrigins: "*"}, logger.Default()).App()
	app.Post("/api/v1/auth/challenge", h.IssueChallenge)

	body := `{"action":"otp_request","email_hash":"email-hash","client_subnet":"192.0.2.1/32"}`
	resp, err := postJSON(t, app, "/api/v1/auth/challenge", body)
	require.NoError(t, err)
	require.NotNil(t, resp)

	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	responseBody := parseBody(t, resp)
	assert.Equal(t, "internal_error", responseBody["code"])
}
