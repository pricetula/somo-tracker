package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds all configuration loaded from environment variables.
// Secrets are injected by Doppler at runtime; none are read from the repo.
type Config struct {
	AppEnv      string
	LogLevel    string
	ServerPort  string
	DatabaseURL string
	RedisURL    string

	// Brevo email provider
	BrevoAPIKey      string
	BrevoSenderEmail string
	BrevoSenderName  string

	// App base URL (used for email links, e.g. invite accept links)
	AppURL string

	// OTP security
	EmailHMACKey string

	// CORS
	CORSOrigins string

	// Turnstile
	TurnstileSecretKey    string
	TurnstileSiteKey      string
	TurnstileExpectedHost string

	// ============ PHASE 0: Trust Boundary & BFF Auth ============
	// BFF Service Secret (REQUIRED in production)
	BFFServiceSecret string
	// Trusted proxy hops for X-Forwarded-For parsing
	TrustedProxyHops int
	// Optional CIDR allowlist for BFF IPs
	TrustedBFFCIDRs string
	// HMAC secret for email keys in rate limiting
	RateLimitKeyHMACSecret string

	// ============ PHASE 1: Core Limiter ============
	RateLimitMode           string // shadow | enforce
	RateLimitRedisTimeoutMS int    // Lua script timeout
	RateLimitModeOTPRequest string // override per tier
	RateLimitModeOTPVerify  string
	RateLimitModeOnboard    string
	RateLimitModeSession    string
	RateLimitModeGlobal     string

	// ============ PHASE 2: OTP Hardening & Brevo Budget ============
	RateLimitOTPRequestEmail          int    // per 15m
	RateLimitOTPRequestIP             int    // per 15m
	RateLimitOTPSendBudgetPerDay      int    // hard ceiling (250)
	RateLimitOTPReservedReturningPct  int    // % reserved for returning users (40)
	RateLimitOTPDomainVelocityPerHour int    // per domain per hour (20)
	RateLimitReturningUserTTLDays     int    // returning user marker TTL (30)
	RateLimitDisposableDomains        string // comma-separated

	OTPVerifyMaxAttemptsPerChallenge int // 5
	RateLimitOTPVerifyEmailPerDay    int // 20
	RateLimitOTPVerifyIPPerMin       int // 50

	// ============ PHASE 3: Bot Defense ============
	POWSecret                  string
	POWBaseDifficulty          int
	POWChallengeTTLSeconds     int
	BotRiskStepUpThreshold     int
	BotRiskBlockThreshold      int
	BotRiskCriticalThreshold   int
	BFFDwellCookieName         string
	BFFDwellSubHumanMS         int
	BFFDwellStaleMS            int
	BotHoneypotFieldPrefix     string
	RateLimitCriticalBudgetPct int

	// ============ PHASE 4: Global Middleware & Observability ============
	RateLimitOnboardUserPerMin   int
	RateLimitOnboardUserPerDay   int
	RateLimitOnboardIPPerMin     int
	RateLimitRecoveryAdminPerMin int
	RateLimitSessionUserPerMin   int
	RateLimitSessionIPPerMin     int
	RateLimitGlobalUserPerMin    int
	RateLimitGlobalIPPerMin      int
	RateLimitMetricsEnabled      bool
	RateLimitAlertsEnabled       bool

	// ============ PHASE 5: Request Resource Controls ============
	// BodyLimitMB is the maximum request body size in megabytes.
	BodyLimitMB int
	// ReadTimeoutSeconds is the maximum duration for reading the entire request.
	ReadTimeoutSeconds int
	// WriteTimeoutSeconds is the maximum duration before timing out writes of the response.
	WriteTimeoutSeconds int
	// IdleTimeoutSeconds is the maximum duration for keeping an idle keep-alive connection open.
	IdleTimeoutSeconds int
	// DefaultPageSize is the default number of items per page for list endpoints.
	DefaultPageSize int
	// MaxPageSize is the maximum number of items per page allowed for list endpoints.
	MaxPageSize int
	// MaxBatchSize is the maximum number of items accepted in a bulk request.
	MaxBatchSize int

	// Session cookie name (REQUIRED, no default). Must be "session" in dev, "__Host-session" in prod.
	SessionCookieName string
}

// firstNonEmpty returns the first non-empty environment variable value.
func firstNonEmpty(keys ...string) string {
	for _, k := range keys {
		if v := os.Getenv(k); v != "" {
			return v
		}
	}
	return ""
}

// firstNonEmptyInt returns the first non-empty environment variable parsed as int,
// or the default value if none are set or parsing fails.
func firstNonEmptyInt(key string, defaultVal int) int {
	if v := os.Getenv(key); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil {
			return parsed
		}
	}
	return defaultVal
}

// firstNonEmptyBool returns the first non-empty environment variable parsed as bool,
// or the default value if none are set or parsing fails.
func firstNonEmptyBool(key string, defaultVal bool) bool {
	if v := os.Getenv(key); v != "" {
		return v == "1" || v == "true" || v == "TRUE"
	}
	return defaultVal
}

// Load reads configuration from environment variables.
// All values must be provided via Doppler at runtime — no fallbacks.
// Missing required values are caught by validate().
func Load() (*Config, error) {
	cfg := &Config{
		AppEnv:      firstNonEmpty("APP_ENV"),
		LogLevel:    firstNonEmpty("LOG_LEVEL"),
		ServerPort:  firstNonEmpty("PORT"),
		DatabaseURL: firstNonEmpty("DATABASE_URL"),
		RedisURL:    firstNonEmpty("REDIS_URL"),

		BrevoAPIKey:      firstNonEmpty("BREVO_API_KEY"),
		BrevoSenderEmail: firstNonEmpty("BREVO_SENDER_EMAIL"),
		BrevoSenderName:  firstNonEmpty("BREVO_SENDER_NAME"),

		AppURL: firstNonEmpty("APP_URL"),

		EmailHMACKey: firstNonEmpty("EMAIL_HMAC_KEY"),

		CORSOrigins: firstNonEmpty("CORS_ORIGINS"),

		TurnstileSecretKey:    firstNonEmpty("TURNSTILE_SECRET_KEY"),
		TurnstileSiteKey:      firstNonEmpty("TURNSTILE_SITE_KEY"),
		TurnstileExpectedHost: firstNonEmpty("TURNSTILE_EXPECTED_HOST"),

		// Phase 0
		BFFServiceSecret:       firstNonEmpty("BFF_SERVICE_SECRET"),
		TrustedProxyHops:       firstNonEmptyInt("TRUSTED_PROXY_HOPS", 0),
		TrustedBFFCIDRs:        firstNonEmpty("TRUSTED_BFF_CIDRS"),
		RateLimitKeyHMACSecret: firstNonEmpty("RATE_LIMIT_KEY_HMAC_SECRET"),

		// Phase 1
		RateLimitMode:           firstNonEmpty("RATE_LIMIT_MODE", "shadow"), // shadow | enforce
		RateLimitRedisTimeoutMS: firstNonEmptyInt("RATE_LIMIT_REDIS_TIMEOUT_MS", 0),
		RateLimitModeOTPRequest: firstNonEmpty("RATE_LIMIT_MODE_OTP_REQUEST", "shadow"),
		RateLimitModeOTPVerify:  firstNonEmpty("RATE_LIMIT_MODE_OTP_VERIFY", "shadow"),
		RateLimitModeOnboard:    firstNonEmpty("RATE_LIMIT_MODE_ONBOARD", "shadow"),
		RateLimitModeSession:    firstNonEmpty("RATE_LIMIT_MODE_SESSION", "shadow"),
		RateLimitModeGlobal:     firstNonEmpty("RATE_LIMIT_MODE_GLOBAL", "shadow"),

		// Phase 2
		RateLimitOTPRequestEmail:          firstNonEmptyInt("RATE_LIMIT_OTP_REQUEST_EMAIL", 0),
		RateLimitOTPRequestIP:             firstNonEmptyInt("RATE_LIMIT_OTP_REQUEST_IP", 0),
		RateLimitOTPSendBudgetPerDay:      firstNonEmptyInt("RATE_LIMIT_OTP_SEND_BUDGET_PER_DAY", 0),
		RateLimitOTPReservedReturningPct:  firstNonEmptyInt("RATE_LIMIT_OTP_RESERVED_RETURNING_PCT", 0),
		RateLimitOTPDomainVelocityPerHour: firstNonEmptyInt("RATE_LIMIT_OTP_DOMAIN_VELOCITY_PER_HOUR", 0),
		RateLimitReturningUserTTLDays:     firstNonEmptyInt("RATE_LIMIT_RETURNING_USER_TTL_DAYS", 0),
		RateLimitDisposableDomains:        firstNonEmpty("RATE_LIMIT_DISPOSABLE_DOMAINS"),

		OTPVerifyMaxAttemptsPerChallenge: firstNonEmptyInt("OTP_VERIFY_MAX_ATTEMPTS_PER_CHALLENGE", 0),
		RateLimitOTPVerifyEmailPerDay:    firstNonEmptyInt("RATE_LIMIT_OTP_VERIFY_EMAIL_PER_DAY", 0),
		RateLimitOTPVerifyIPPerMin:       firstNonEmptyInt("RATE_LIMIT_OTP_VERIFY_IP_PER_MIN", 0),

		// Phase 3
		POWSecret:                  firstNonEmpty("POW_SECRET"),
		POWBaseDifficulty:          firstNonEmptyInt("POW_BASE_DIFFICULTY", 0),
		POWChallengeTTLSeconds:     firstNonEmptyInt("POW_CHALLENGE_TTL_SECONDS", 0),
		BotRiskStepUpThreshold:     firstNonEmptyInt("BOT_RISK_STEPUP_THRESHOLD", 0),
		BotRiskBlockThreshold:      firstNonEmptyInt("BOT_RISK_BLOCK_THRESHOLD", 0),
		BotRiskCriticalThreshold:   firstNonEmptyInt("BOT_RISK_CRITICAL_THRESHOLD", 0),
		BFFDwellCookieName:         firstNonEmpty("BFF_DWELL_COOKIE_NAME"),
		BFFDwellSubHumanMS:         firstNonEmptyInt("BFF_DWELL_SUB_HUMAN_MS", 0),
		BFFDwellStaleMS:            firstNonEmptyInt("BFF_DWELL_STALE_MS", 0),
		BotHoneypotFieldPrefix:     firstNonEmpty("BOT_HONEYPOT_FIELD_PREFIX"),
		RateLimitCriticalBudgetPct: firstNonEmptyInt("RATE_LIMIT_CRITICAL_BUDGET_PCT", 0),

		// Phase 4
		RateLimitOnboardUserPerMin:   firstNonEmptyInt("RATE_LIMIT_ONBOARD_USER_PER_MIN", 0),
		RateLimitOnboardUserPerDay:   firstNonEmptyInt("RATE_LIMIT_ONBOARD_USER_PER_DAY", 0),
		RateLimitOnboardIPPerMin:     firstNonEmptyInt("RATE_LIMIT_ONBOARD_IP_PER_MIN", 0),
		RateLimitRecoveryAdminPerMin: firstNonEmptyInt("RATE_LIMIT_RECOVERY_ADMIN_PER_MIN", 0),
		RateLimitSessionUserPerMin:   firstNonEmptyInt("RATE_LIMIT_SESSION_USER_PER_MIN", 0),
		RateLimitSessionIPPerMin:     firstNonEmptyInt("RATE_LIMIT_SESSION_IP_PER_MIN", 0),
		RateLimitGlobalUserPerMin:    firstNonEmptyInt("RATE_LIMIT_GLOBAL_USER_PER_MIN", 0),
		RateLimitGlobalIPPerMin:      firstNonEmptyInt("RATE_LIMIT_GLOBAL_IP_PER_MIN", 0),
		RateLimitMetricsEnabled:      firstNonEmptyBool("RATE_LIMIT_METRICS_ENABLED", true),
		RateLimitAlertsEnabled:       firstNonEmptyBool("RATE_LIMIT_ALERTS_ENABLED", true),

		// Phase 5
		BodyLimitMB:         firstNonEmptyInt("BODY_LIMIT_MB", 0),
		ReadTimeoutSeconds:  firstNonEmptyInt("READ_TIMEOUT_SECONDS", 0),
		WriteTimeoutSeconds: firstNonEmptyInt("WRITE_TIMEOUT_SECONDS", 0),
		IdleTimeoutSeconds:  firstNonEmptyInt("IDLE_TIMEOUT_SECONDS", 0),
		DefaultPageSize:     firstNonEmptyInt("DEFAULT_PAGE_SIZE", 0),
		MaxPageSize:         firstNonEmptyInt("MAX_PAGE_SIZE", 0),
		MaxBatchSize:        firstNonEmptyInt("MAX_BATCH_SIZE", 0),

		// REQUIRED - no default. Must be set via Doppler.
		SessionCookieName: firstNonEmpty("SESSION_COOKIE_NAME"),
	}

	// Validate required configuration at startup so missing secrets surface
	// immediately (e.g. an empty BREVO_API_KEY) instead of as confusing
	// per-request failures such as a 401 from the email provider.
	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return cfg, nil
}

// validate ensures all required configuration is present and valid.
// All values must be provided via Doppler at runtime — no fallbacks.
func (c *Config) validate() error {
	// Known environment values.
	validEnvs := map[string]bool{"development": true, "staging": true, "production": true}
	if !validEnvs[c.AppEnv] {
		return fmt.Errorf("invalid configuration: APP_ENV must be one of: development, staging, production (got %q)", c.AppEnv)
	}

	required := map[string]string{
		"APP_ENV":              c.AppEnv,
		"PORT":                 c.ServerPort,
		"DATABASE_URL":         c.DatabaseURL,
		"REDIS_URL":            c.RedisURL,
		"BREVO_API_KEY":        c.BrevoAPIKey,
		"EMAIL_HMAC_KEY":       c.EmailHMACKey,
		"SESSION_COOKIE_NAME":  c.SessionCookieName,
		"TURNSTILE_SECRET_KEY": c.TurnstileSecretKey,
		"CORS_ORIGINS":         c.CORSOrigins,
	}
	var missing []string
	for k, v := range required {
		if v == "" {
			missing = append(missing, k)
		}
	}

	// Phase 0: Required in all environments
	if c.BFFServiceSecret == "" {
		missing = append(missing, "BFF_SERVICE_SECRET")
	}
	if c.POWSecret == "" {
		missing = append(missing, "POW_SECRET")
	}
	if c.RateLimitKeyHMACSecret == "" {
		missing = append(missing, "RATE_LIMIT_KEY_HMAC_SECRET")
	}
	if c.TurnstileSiteKey == "" {
		missing = append(missing, "TURNSTILE_SITE_KEY")
	}
	if c.TurnstileExpectedHost == "" {
		missing = append(missing, "TURNSTILE_EXPECTED_HOST")
	}

	// Phase 1: Required in all environments
	if c.RateLimitRedisTimeoutMS == 0 {
		missing = append(missing, "RATE_LIMIT_REDIS_TIMEOUT_MS")
	}

	// Phase 2: Required in all environments
	if c.RateLimitOTPRequestEmail == 0 {
		missing = append(missing, "RATE_LIMIT_OTP_REQUEST_EMAIL")
	}
	if c.RateLimitOTPRequestIP == 0 {
		missing = append(missing, "RATE_LIMIT_OTP_REQUEST_IP")
	}
	if c.RateLimitOTPSendBudgetPerDay == 0 {
		missing = append(missing, "RATE_LIMIT_OTP_SEND_BUDGET_PER_DAY")
	}
	if c.RateLimitOTPReservedReturningPct == 0 {
		missing = append(missing, "RATE_LIMIT_OTP_RESERVED_RETURNING_PCT")
	}
	if c.RateLimitOTPDomainVelocityPerHour == 0 {
		missing = append(missing, "RATE_LIMIT_OTP_DOMAIN_VELOCITY_PER_HOUR")
	}
	if c.RateLimitReturningUserTTLDays == 0 {
		missing = append(missing, "RATE_LIMIT_RETURNING_USER_TTL_DAYS")
	}
	if c.OTPVerifyMaxAttemptsPerChallenge == 0 {
		missing = append(missing, "OTP_VERIFY_MAX_ATTEMPTS_PER_CHALLENGE")
	}
	if c.RateLimitOTPVerifyEmailPerDay == 0 {
		missing = append(missing, "RATE_LIMIT_OTP_VERIFY_EMAIL_PER_DAY")
	}
	if c.RateLimitOTPVerifyIPPerMin == 0 {
		missing = append(missing, "RATE_LIMIT_OTP_VERIFY_IP_PER_MIN")
	}

	// Phase 3: Required in all environments
	if c.POWBaseDifficulty == 0 {
		missing = append(missing, "POW_BASE_DIFFICULTY")
	}
	if c.POWChallengeTTLSeconds == 0 {
		missing = append(missing, "POW_CHALLENGE_TTL_SECONDS")
	}
	if c.BotRiskStepUpThreshold == 0 {
		missing = append(missing, "BOT_RISK_STEPUP_THRESHOLD")
	}
	if c.BotRiskBlockThreshold == 0 {
		missing = append(missing, "BOT_RISK_BLOCK_THRESHOLD")
	}
	if c.BotRiskCriticalThreshold == 0 {
		missing = append(missing, "BOT_RISK_CRITICAL_THRESHOLD")
	}
	if c.BFFDwellCookieName == "" {
		missing = append(missing, "BFF_DWELL_COOKIE_NAME")
	}
	if c.BFFDwellSubHumanMS == 0 {
		missing = append(missing, "BFF_DWELL_SUB_HUMAN_MS")
	}
	if c.BFFDwellStaleMS == 0 {
		missing = append(missing, "BFF_DWELL_STALE_MS")
	}
	if c.BotHoneypotFieldPrefix == "" {
		missing = append(missing, "BOT_HONEYPOT_FIELD_PREFIX")
	}
	if c.RateLimitCriticalBudgetPct == 0 {
		missing = append(missing, "RATE_LIMIT_CRITICAL_BUDGET_PCT")
	}

	// Phase 4: Required in all environments
	if c.RateLimitOnboardUserPerMin == 0 {
		missing = append(missing, "RATE_LIMIT_ONBOARD_USER_PER_MIN")
	}
	if c.RateLimitOnboardUserPerDay == 0 {
		missing = append(missing, "RATE_LIMIT_ONBOARD_USER_PER_DAY")
	}
	if c.RateLimitOnboardIPPerMin == 0 {
		missing = append(missing, "RATE_LIMIT_ONBOARD_IP_PER_MIN")
	}
	if c.RateLimitRecoveryAdminPerMin == 0 {
		missing = append(missing, "RATE_LIMIT_RECOVERY_ADMIN_PER_MIN")
	}
	if c.RateLimitSessionUserPerMin == 0 {
		missing = append(missing, "RATE_LIMIT_SESSION_USER_PER_MIN")
	}
	if c.RateLimitSessionIPPerMin == 0 {
		missing = append(missing, "RATE_LIMIT_SESSION_IP_PER_MIN")
	}
	if c.RateLimitGlobalUserPerMin == 0 {
		missing = append(missing, "RATE_LIMIT_GLOBAL_USER_PER_MIN")
	}
	if c.RateLimitGlobalIPPerMin == 0 {
		missing = append(missing, "RATE_LIMIT_GLOBAL_IP_PER_MIN")
	}

	// In production, session cookie MUST use __Host- prefix
	if c.AppEnv == "production" && !strings.HasPrefix(c.SessionCookieName, "__Host-") {
		missing = append(missing, "SESSION_COOKIE_NAME (must start with __Host- in production)")
	}

	// In production, CORS_ORIGINS must not be wildcard
	if c.AppEnv == "production" && c.CORSOrigins == "*" {
		missing = append(missing, "CORS_ORIGINS (must not be wildcard '*' in production)")
	}

	// In production, TrustedBFFCIDRs is required to restrict API access to known BFF IPs.
	if c.AppEnv == "production" && c.TrustedBFFCIDRs == "" {
		missing = append(missing, "TRUSTED_BFF_CIDRS (required in production to restrict API access to trusted BFF IPs)")
	}

	// Validate secret minimum lengths
	if len(c.EmailHMACKey) < 32 {
		missing = append(missing, "EMAIL_HMAC_KEY (must be at least 32 characters)")
	}
	if len(c.BFFServiceSecret) < 32 {
		missing = append(missing, "BFF_SERVICE_SECRET (must be at least 32 characters)")
	}
	if len(c.POWSecret) < 32 {
		missing = append(missing, "POW_SECRET (must be at least 32 characters)")
	}
	if len(c.TurnstileSecretKey) < 32 {
		missing = append(missing, "TURNSTILE_SECRET_KEY (must be at least 32 characters)")
	}
	if len(c.RateLimitKeyHMACSecret) < 32 {
		missing = append(missing, "RATE_LIMIT_KEY_HMAC_SECRET (must be at least 32 characters)")
	}

	// Validate numeric bounds — no negative values
	if c.RateLimitRedisTimeoutMS < 10 || c.RateLimitRedisTimeoutMS > 5000 {
		missing = append(missing, "RATE_LIMIT_REDIS_TIMEOUT_MS must be 10-5000")
	}
	if c.RateLimitOTPSendBudgetPerDay < 0 {
		missing = append(missing, "RATE_LIMIT_OTP_SEND_BUDGET_PER_DAY must not be negative")
	}
	if c.RateLimitOTPRequestEmail < 0 {
		missing = append(missing, "RATE_LIMIT_OTP_REQUEST_EMAIL must not be negative")
	}
	if c.RateLimitOTPRequestIP < 0 {
		missing = append(missing, "RATE_LIMIT_OTP_REQUEST_IP must not be negative")
	}
	if c.RateLimitOTPVerifyEmailPerDay < 0 {
		missing = append(missing, "RATE_LIMIT_OTP_VERIFY_EMAIL_PER_DAY must not be negative")
	}
	if c.RateLimitOTPVerifyIPPerMin < 0 {
		missing = append(missing, "RATE_LIMIT_OTP_VERIFY_IP_PER_MIN must not be negative")
	}
	if c.POWBaseDifficulty < 1 || c.POWBaseDifficulty > 32 {
		missing = append(missing, "POW_BASE_DIFFICULTY must be 1-32")
	}

	// Validate percentages (0-100)
	if c.RateLimitOTPReservedReturningPct < 0 || c.RateLimitOTPReservedReturningPct > 100 {
		missing = append(missing, "RATE_LIMIT_OTP_RESERVED_RETURNING_PCT must be 0-100")
	}
	if c.RateLimitCriticalBudgetPct < 0 || c.RateLimitCriticalBudgetPct > 100 {
		missing = append(missing, "RATE_LIMIT_CRITICAL_BUDGET_PCT must be 0-100")
	}

	// Validate risk threshold ordering
	if c.BotRiskStepUpThreshold >= c.BotRiskBlockThreshold || c.BotRiskBlockThreshold >= c.BotRiskCriticalThreshold {
		missing = append(missing, "Risk thresholds must be: STEPUP < BLOCK < CRITICAL")
	}

	// Default rate limit modes to "shadow" when not explicitly set
	modes := []*string{&c.RateLimitMode, &c.RateLimitModeOTPRequest, &c.RateLimitModeOTPVerify, &c.RateLimitModeOnboard, &c.RateLimitModeSession, &c.RateLimitModeGlobal}
	for _, m := range modes {
		if *m == "" {
			*m = "shadow"
		}
	}

	// Validate mode values
	validModes := map[string]bool{"shadow": true, "enforce": true}
	for _, m := range []string{c.RateLimitMode, c.RateLimitModeOTPRequest, c.RateLimitModeOTPVerify, c.RateLimitModeOnboard, c.RateLimitModeSession, c.RateLimitModeGlobal} {
		if !validModes[m] {
			missing = append(missing, fmt.Sprintf("Invalid rate limit mode: %s (must be shadow|enforce)", m))
		}
	}

	// Request resource controls. These values are required and bounded so a
	// malformed deployment configuration cannot disable the safeguards.
	if c.BodyLimitMB < 1 || c.BodyLimitMB > 100 {
		missing = append(missing, "BODY_LIMIT_MB must be 1-100")
	}
	if c.ReadTimeoutSeconds < 1 || c.ReadTimeoutSeconds > 300 {
		missing = append(missing, "READ_TIMEOUT_SECONDS must be 1-300")
	}
	if c.WriteTimeoutSeconds < 1 || c.WriteTimeoutSeconds > 300 {
		missing = append(missing, "WRITE_TIMEOUT_SECONDS must be 1-300")
	}
	if c.IdleTimeoutSeconds < 1 || c.IdleTimeoutSeconds > 600 {
		missing = append(missing, "IDLE_TIMEOUT_SECONDS must be 1-600")
	}
	if c.DefaultPageSize < 1 || c.DefaultPageSize > 1000 {
		missing = append(missing, "DEFAULT_PAGE_SIZE must be 1-1000")
	}
	if c.MaxPageSize < 1 || c.MaxPageSize > 1000 {
		missing = append(missing, "MAX_PAGE_SIZE must be 1-1000")
	}
	if c.MaxPageSize < c.DefaultPageSize {
		missing = append(missing, "MAX_PAGE_SIZE must be >= DEFAULT_PAGE_SIZE")
	}
	if c.MaxBatchSize < 1 || c.MaxBatchSize > 1000 {
		missing = append(missing, "MAX_BATCH_SIZE must be 1-1000")
	}

	// Validate port is a valid TCP port
	if _, err := strconv.Atoi(c.ServerPort); err != nil {
		missing = append(missing, "PORT must be a valid TCP port number")
	}

	if len(missing) > 0 {
		return fmt.Errorf("missing or invalid configuration: %s", strings.Join(missing, ", "))
	}
	return nil
}

// MustLoad loads config and panics on error.
func MustLoad() *Config {
	cfg, err := Load()
	if err != nil {
		panic(err)
	}
	return cfg
}

// SessionIdleTimeout returns the idle timeout duration.
func (c *Config) SessionIdleTimeout() time.Duration {
	return 7 * 24 * time.Hour
}

// SessionAbsoluteTimeout returns the absolute session lifetime.
func (c *Config) SessionAbsoluteTimeout() time.Duration {
	return 30 * 24 * time.Hour
}

// OTPValidity returns the OTP validity window.
func (c *Config) OTPValidity() time.Duration {
	return 10 * time.Minute
}

// OTPMaxAttempts returns the maximum OTP verification attempts.
func (c *Config) OTPMaxAttempts() int {
	return 5
}

// IsProduction returns true if running in production environment.
func (c *Config) IsProduction() bool {
	return c.AppEnv == "production"
}
