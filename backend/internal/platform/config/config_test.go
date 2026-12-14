package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// baseEnv returns a complete valid environment variable set.
func baseEnv() map[string]string {
	return map[string]string{
		"APP_ENV":                                 "development",
		"PORT":                                    "8080",
		"DATABASE_URL":                            "postgres://user:pass@localhost:5432/db",
		"REDIS_URL":                               "redis://localhost:6379",
		"BREVO_API_KEY":                           "brevo-key-123456789012345678901234",
		"EMAIL_HMAC_KEY":                          "email-hmac-key-123456789012345678901234",
		"SESSION_COOKIE_NAME":                     "session",
		"TURNSTILE_SECRET_KEY":                    "turnstile-secret-key-1234567890123456",
		"CORS_ORIGINS":                            "https://example.com",
		"BFF_SERVICE_SECRET":                      "bff-service-secret-1234567890123456",
		"POW_SECRET":                              "pow-secret-123456789012345678901234",
		"RATE_LIMIT_KEY_HMAC_SECRET":              "rl-hmac-key-123456789012345678901234",
		"TURNSTILE_SITE_KEY":                      "turnstile-site-key",
		"TURNSTILE_EXPECTED_HOST":                 "example.com",
		"RATE_LIMIT_REDIS_TIMEOUT_MS":             "100",
		"RATE_LIMIT_OTP_REQUEST_EMAIL":            "3",
		"RATE_LIMIT_OTP_REQUEST_IP":               "30",
		"RATE_LIMIT_OTP_SEND_BUDGET_PER_DAY":      "250",
		"RATE_LIMIT_OTP_RESERVED_RETURNING_PCT":   "40",
		"RATE_LIMIT_OTP_DOMAIN_VELOCITY_PER_HOUR": "20",
		"RATE_LIMIT_RETURNING_USER_TTL_DAYS":      "30",
		"OTP_VERIFY_MAX_ATTEMPTS_PER_CHALLENGE":   "5",
		"RATE_LIMIT_OTP_VERIFY_EMAIL_PER_DAY":     "20",
		"RATE_LIMIT_OTP_VERIFY_IP_PER_MIN":        "50",
		"POW_BASE_DIFFICULTY":                     "4",
		"POW_CHALLENGE_TTL_SECONDS":               "120",
		"BOT_RISK_STEPUP_THRESHOLD":               "50",
		"BOT_RISK_BLOCK_THRESHOLD":                "85",
		"BOT_RISK_CRITICAL_THRESHOLD":             "95",
		"BFF_DWELL_COOKIE_NAME":                   "__Host-dwell_ts",
		"BFF_DWELL_SUB_HUMAN_MS":                  "800",
		"BFF_DWELL_STALE_MS":                      "14400000",
		"BOT_HONEYPOT_FIELD_PREFIX":               "hp_",
		"RATE_LIMIT_CRITICAL_BUDGET_PCT":          "90",
		"RATE_LIMIT_ONBOARD_USER_PER_MIN":         "5",
		"RATE_LIMIT_ONBOARD_USER_PER_DAY":         "20",
		"RATE_LIMIT_ONBOARD_IP_PER_MIN":           "50",
		"RATE_LIMIT_RECOVERY_ADMIN_PER_MIN":       "10",
		"RATE_LIMIT_SESSION_USER_PER_MIN":         "30",
		"RATE_LIMIT_SESSION_IP_PER_MIN":           "100",
		"RATE_LIMIT_GLOBAL_USER_PER_MIN":          "300",
		"RATE_LIMIT_GLOBAL_IP_PER_MIN":            "600",
		"RATE_LIMIT_MODE":                         "shadow",
		"RATE_LIMIT_MODE_OTP_REQUEST":             "shadow",
		"RATE_LIMIT_MODE_OTP_VERIFY":              "shadow",
		"RATE_LIMIT_MODE_ONBOARD":                 "shadow",
		"RATE_LIMIT_MODE_SESSION":                 "shadow",
		"RATE_LIMIT_MODE_GLOBAL":                  "shadow",
		"BODY_LIMIT_MB":                           "10",
		"READ_TIMEOUT_SECONDS":                    "30",
		"WRITE_TIMEOUT_SECONDS":                   "30",
		"IDLE_TIMEOUT_SECONDS":                    "120",
		"DEFAULT_PAGE_SIZE":                       "20",
		"MAX_PAGE_SIZE":                           "100",
		"MAX_BATCH_SIZE":                          "100",
	}
}

func loadWithEnv(t *testing.T, env map[string]string) *Config {
	t.Helper()
	for k, v := range env {
		t.Setenv(k, v)
	}
	cfg, err := Load()
	require.NoError(t, err, "config should load successfully")
	require.NotNil(t, cfg)
	return cfg
}

func TestConfig_Load_Valid(t *testing.T) {
	loadWithEnv(t, baseEnv())
}

func TestConfig_Load_MissingAppEnv(t *testing.T) {
	env := baseEnv()
	env["APP_ENV"] = ""
	_, err := LoadWithEnvForTest(env)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "APP_ENV must be one of")
}

func TestConfig_Load_InvalidAppEnv(t *testing.T) {
	env := baseEnv()
	env["APP_ENV"] = "foobar"
	_, err := LoadWithEnvForTest(env)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "APP_ENV must be one of")
}

func TestConfig_Load_MissingRequired(t *testing.T) {
	env := baseEnv()
	delete(env, "DATABASE_URL")
	_, err := LoadWithEnvForTest(env)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "DATABASE_URL")
}

func TestConfig_Load_SecretTooShort(t *testing.T) {
	env := baseEnv()
	env["EMAIL_HMAC_KEY"] = "short"
	_, err := LoadWithEnvForTest(env)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "EMAIL_HMAC_KEY")
	assert.Contains(t, err.Error(), "32 characters")
}

func TestConfig_Load_NegativeLimit(t *testing.T) {
	env := baseEnv()
	env["RATE_LIMIT_OTP_REQUEST_EMAIL"] = "-1"
	_, err := LoadWithEnvForTest(env)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "RATE_LIMIT_OTP_REQUEST_EMAIL")
	assert.Contains(t, err.Error(), "must not be negative")
}

func TestConfig_Load_PercentageOutOfRange(t *testing.T) {
	env := baseEnv()
	env["RATE_LIMIT_OTP_RESERVED_RETURNING_PCT"] = "150"
	_, err := LoadWithEnvForTest(env)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "RATE_LIMIT_OTP_RESERVED_RETURNING_PCT")
	assert.Contains(t, err.Error(), "0-100")
}

func TestConfig_Load_RiskThresholdOrdering(t *testing.T) {
	env := baseEnv()
	env["BOT_RISK_STEPUP_THRESHOLD"] = "90"
	env["BOT_RISK_BLOCK_THRESHOLD"] = "85"
	env["BOT_RISK_CRITICAL_THRESHOLD"] = "95"
	_, err := LoadWithEnvForTest(env)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "STEPUP < BLOCK < CRITICAL")
}

func TestConfig_Load_InvalidMode(t *testing.T) {
	env := baseEnv()
	env["RATE_LIMIT_MODE"] = "invalid"
	_, err := LoadWithEnvForTest(env)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Invalid rate limit mode")
}

func TestConfig_Load_InvalidPort(t *testing.T) {
	env := baseEnv()
	env["PORT"] = "not-a-port"
	_, err := LoadWithEnvForTest(env)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "PORT")
}

func TestConfig_Load_MissingResourceControls(t *testing.T) {
	for _, key := range []string{
		"BODY_LIMIT_MB",
		"READ_TIMEOUT_SECONDS",
		"WRITE_TIMEOUT_SECONDS",
		"IDLE_TIMEOUT_SECONDS",
		"DEFAULT_PAGE_SIZE",
		"MAX_PAGE_SIZE",
		"MAX_BATCH_SIZE",
	} {
		t.Run(key, func(t *testing.T) {
			env := baseEnv()
			delete(env, key)
			_, err := LoadWithEnvForTest(env)
			require.Error(t, err)
			assert.Contains(t, err.Error(), key)
		})
	}
}

func TestConfig_Load_InvalidResourceControls(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value string
	}{
		{name: "body limit too large", key: "BODY_LIMIT_MB", value: "101"},
		{name: "negative read timeout", key: "READ_TIMEOUT_SECONDS", value: "-1"},
		{name: "write timeout too large", key: "WRITE_TIMEOUT_SECONDS", value: "301"},
		{name: "idle timeout too large", key: "IDLE_TIMEOUT_SECONDS", value: "601"},
		{name: "page size too large", key: "MAX_PAGE_SIZE", value: "1001"},
		{name: "batch size too large", key: "MAX_BATCH_SIZE", value: "1001"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := baseEnv()
			env[tt.key] = tt.value
			_, err := LoadWithEnvForTest(env)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.key)
		})
	}
}

func TestConfig_Load_MaxPageSizeBelowDefault(t *testing.T) {
	env := baseEnv()
	env["DEFAULT_PAGE_SIZE"] = "50"
	env["MAX_PAGE_SIZE"] = "20"
	_, err := LoadWithEnvForTest(env)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "MAX_PAGE_SIZE must be >= DEFAULT_PAGE_SIZE")
}

func TestConfig_Production_CorsWildcardRejected(t *testing.T) {
	env := baseEnv()
	env["APP_ENV"] = "production"
	env["CORS_ORIGINS"] = "*"
	env["SESSION_COOKIE_NAME"] = "__Host-session"
	_, err := LoadWithEnvForTest(env)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "CORS_ORIGINS")
	assert.Contains(t, err.Error(), "wildcard")
}

func TestConfig_Production_SessionCookieRequiresHostPrefix(t *testing.T) {
	env := baseEnv()
	env["APP_ENV"] = "production"
	env["CORS_ORIGINS"] = "https://example.com"
	env["SESSION_COOKIE_NAME"] = "session"
	_, err := LoadWithEnvForTest(env)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "__Host-")
}

func TestConfig_Production_RequiresTrustedBFfCIDRs(t *testing.T) {
	env := baseEnv()
	env["APP_ENV"] = "production"
	env["SESSION_COOKIE_NAME"] = "__Host-session"
	env["CORS_ORIGINS"] = "https://example.com"
	delete(env, "TRUSTED_BFF_CIDRS")
	_, err := LoadWithEnvForTest(env)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "TRUSTED_BFF_CIDRS")
	assert.Contains(t, err.Error(), "production")
}

func TestConfig_Production_AcceptsTrustedBFfCIDRs(t *testing.T) {
	env := baseEnv()
	env["APP_ENV"] = "production"
	env["SESSION_COOKIE_NAME"] = "__Host-session"
	env["CORS_ORIGINS"] = "https://example.com"
	env["TRUSTED_BFF_CIDRS"] = "10.0.0.0/8,172.16.0.0/12"
	cfg, err := LoadWithEnvForTest(env)
	require.NoError(t, err)
	require.NotNil(t, cfg)
	assert.Equal(t, "10.0.0.0/8,172.16.0.0/12", cfg.TrustedBFFCIDRs)
}

func TestConfig_Development_AcceptsMissingTrustedBFfCIDRs(t *testing.T) {
	env := baseEnv()
	env["APP_ENV"] = "development"
	delete(env, "TRUSTED_BFF_CIDRS")
	cfg, err := LoadWithEnvForTest(env)
	require.NoError(t, err)
	require.NotNil(t, cfg)
	assert.Empty(t, cfg.TrustedBFFCIDRs)
}

// LoadWithEnvForTest loads config with the given environment variables, clearing all others first.
func LoadWithEnvForTest(env map[string]string) (*Config, error) {
	// Clear all known env vars first
	allKeys := []string{
		"APP_ENV", "PORT", "DATABASE_URL", "REDIS_URL", "BREVO_API_KEY",
		"EMAIL_HMAC_KEY", "SESSION_COOKIE_NAME", "TURNSTILE_SECRET_KEY",
		"CORS_ORIGINS", "BFF_SERVICE_SECRET", "POW_SECRET",
		"RATE_LIMIT_KEY_HMAC_SECRET", "TURNSTILE_SITE_KEY", "TURNSTILE_EXPECTED_HOST",
		"TRUSTED_BFF_CIDRS",
		"RATE_LIMIT_REDIS_TIMEOUT_MS", "RATE_LIMIT_OTP_REQUEST_EMAIL",
		"RATE_LIMIT_OTP_REQUEST_IP", "RATE_LIMIT_OTP_SEND_BUDGET_PER_DAY",
		"RATE_LIMIT_OTP_RESERVED_RETURNING_PCT",
		"RATE_LIMIT_OTP_DOMAIN_VELOCITY_PER_HOUR", "RATE_LIMIT_RETURNING_USER_TTL_DAYS",
		"OTP_VERIFY_MAX_ATTEMPTS_PER_CHALLENGE", "RATE_LIMIT_OTP_VERIFY_EMAIL_PER_DAY",
		"RATE_LIMIT_OTP_VERIFY_IP_PER_MIN", "POW_BASE_DIFFICULTY",
		"POW_CHALLENGE_TTL_SECONDS", "BOT_RISK_STEPUP_THRESHOLD",
		"BOT_RISK_BLOCK_THRESHOLD", "BOT_RISK_CRITICAL_THRESHOLD",
		"BFF_DWELL_COOKIE_NAME", "BFF_DWELL_SUB_HUMAN_MS", "BFF_DWELL_STALE_MS",
		"BOT_HONEYPOT_FIELD_PREFIX", "RATE_LIMIT_CRITICAL_BUDGET_PCT",
		"RATE_LIMIT_ONBOARD_USER_PER_MIN", "RATE_LIMIT_ONBOARD_USER_PER_DAY",
		"RATE_LIMIT_ONBOARD_IP_PER_MIN", "RATE_LIMIT_RECOVERY_ADMIN_PER_MIN",
		"RATE_LIMIT_SESSION_USER_PER_MIN",
		"RATE_LIMIT_SESSION_IP_PER_MIN", "RATE_LIMIT_GLOBAL_USER_PER_MIN",
		"RATE_LIMIT_GLOBAL_IP_PER_MIN",
		"RATE_LIMIT_MODE",
		"RATE_LIMIT_MODE_OTP_REQUEST",
		"RATE_LIMIT_MODE_OTP_VERIFY",
		"RATE_LIMIT_MODE_ONBOARD",
		"RATE_LIMIT_MODE_SESSION",
		"RATE_LIMIT_MODE_GLOBAL",
		"BODY_LIMIT_MB",
		"READ_TIMEOUT_SECONDS",
		"WRITE_TIMEOUT_SECONDS",
		"IDLE_TIMEOUT_SECONDS",
		"DEFAULT_PAGE_SIZE",
		"MAX_PAGE_SIZE",
		"MAX_BATCH_SIZE",
	}
	for _, k := range allKeys {
		_ = os.Unsetenv(k)
	}
	for k, v := range env {
		_ = os.Setenv(k, v)
	}
	return Load()
}
