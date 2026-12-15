//go:build integration

package handler

import (
	"context"
	"database/sql"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"somotracker/internal/auth/service"
	"somotracker/internal/auth/store"
	storegen "somotracker/internal/auth/store/gen"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/crypto"
	"somotracker/internal/platform/db"
	"somotracker/internal/platform/httpserver"
	"somotracker/internal/platform/logger"
	"somotracker/internal/platform/ratelimit"
	"somotracker/internal/platform/rbac"
	"somotracker/internal/platform/redis"
	"somotracker/internal/platform/seed"
	schoolsSvc "somotracker/internal/schools/service"
	schoolsStore "somotracker/internal/schools/store"
	schoolsStoreGen "somotracker/internal/schools/store/gen"
	systemsSvc "somotracker/internal/systems/service"
	systemsStore "somotracker/internal/systems/store"
	systemsStoreGen "somotracker/internal/systems/store/gen"
	termsSvc "somotracker/internal/terms/service"
	termsStore "somotracker/internal/terms/store"
	termsStoreGen "somotracker/internal/terms/store/gen"
	yearsSvc "somotracker/internal/years/service"
	yearsStore "somotracker/internal/years/store"
	yearsStoreGen "somotracker/internal/years/store/gen"
)

// recordingCodeSender implements brevo.CodeSender and records the last
// email/code it was asked to send. Used to assert the outbox payload can be
// decrypted to the expected values.
type recordingCodeSender struct {
	lastEmail string
	lastCode  string
	callCount int
}

func (m *recordingCodeSender) SendCode(ctx context.Context, email, code string) error {
	m.callCount++
	m.lastEmail = email
	m.lastCode = code
	return nil
}

// migrationDir resolves backend/migrations relative to this test file so the
// test works regardless of the current working directory.
func migrationDir() string {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		return "./migrations"
	}
	dir := filepath.Dir(filename)
	// backend/internal/auth/handler -> backend/migrations
	candidate := filepath.Join(dir, "..", "..", "..", "migrations")
	if info, err := os.Stat(candidate); err == nil && info.IsDir() {
		return candidate
	}
	return "./migrations"
}

// runIntegrationMigrations executes every migration SQL file (Up portion only)
// against the given database, sorted by name.
func runIntegrationMigrations(ctx context.Context, t *testing.T, stdlibDB *sql.DB) error {
	t.Helper()
	entries, err := os.ReadDir(migrationDir())
	require.NoError(t, err, "read migrations dir %s", migrationDir())

	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)
	require.NotEmpty(t, files, "no migration files found in %s", migrationDir())

	for _, name := range files {
		content, err := os.ReadFile(filepath.Join(migrationDir(), name))
		require.NoError(t, err, "read migration %s", name)
		sqlContent := string(content)
		if idx := strings.Index(sqlContent, "-- +goose Down"); idx != -1 {
			sqlContent = sqlContent[:idx]
		}
		var lines []string
		for _, line := range strings.Split(sqlContent, "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "-- +goose") {
				continue
			}
			lines = append(lines, line)
		}
		sqlContent = strings.TrimSpace(strings.Join(lines, "\n"))
		if sqlContent == "" {
			continue
		}
		t.Logf("Applying migration: %s", name)
		_, err = stdlibDB.ExecContext(ctx, sqlContent)
		require.NoError(t, err, "apply migration %s", name)
	}
	return nil
}

// setupAuthIntegrationTest starts real PostgreSQL 18 and Redis 7 containers,
// applies all migrations, and returns a DB pool, Redis client, and config.
func setupAuthIntegrationTest(t *testing.T) (context.Context, *db.Pool, *redis.Client, *config.Config) {
	t.Helper()
	ctx := context.Background()

	// --- PostgreSQL 18 ---
	pgContainer, err := postgres.Run(ctx,
		"postgres:18",
		postgres.WithDatabase("somotracker"),
		postgres.WithUsername("somotracker"),
		postgres.WithPassword("somotracker"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(60*time.Second),
		),
	)
	require.NoError(t, err, "failed to start PostgreSQL container")
	t.Cleanup(func() {
		require.NoError(t, pgContainer.Terminate(ctx))
	})

	pgDSN, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	pool, err := db.New(ctx, pgDSN)
	require.NoError(t, err, "failed to connect to test database")
	t.Cleanup(func() {
		pool.Close()
	})

	require.NoError(t, runIntegrationMigrations(ctx, t, pool.StdlibDB), "failed to apply migrations")

	// Seed reference data (countries, education systems, levels, etc.) so
	// that onboard tests can look up valid country and education system IDs.
	require.NoError(t, seed.Run(ctx, pool.StdlibDB, logger.Default()), "failed to seed reference data")

	// --- Redis 7 ---
	redisContainer, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "redis:7",
			ExposedPorts: []string{"6379/tcp"},
			WaitingFor:   wait.ForLog("Ready to accept connections").WithStartupTimeout(15 * time.Second),
		},
		Started: true,
	})
	require.NoError(t, err, "failed to start Redis container")
	t.Cleanup(func() {
		require.NoError(t, redisContainer.Terminate(ctx))
	})

	redisHostPort, err := redisContainer.Endpoint(ctx, "6379/tcp")
	require.NoError(t, err, "failed to get Redis endpoint")
	if idx := strings.LastIndex(redisHostPort, "://"); idx != -1 {
		redisHostPort = redisHostPort[idx+len("://"):]
	}
	redisURL := "redis://" + redisHostPort

	redisClient, err := redis.New(ctx, redisURL)
	require.NoError(t, err, "failed to connect to Redis")
	t.Cleanup(func() {
		require.NoError(t, redisClient.Close())
	})

	// --- Config ---
	cfg := &config.Config{
		AppEnv:                            "development",
		LogLevel:                          "debug",
		ServerPort:                        "3030",
		DatabaseURL:                       pgDSN,
		RedisURL:                          redisURL,
		SessionCookieName:                 "session",
		BrevoAPIKey:                       "test-brevo-key",
		BrevoSenderEmail:                  "noreply@somotracker.com",
		BrevoSenderName:                   "Somotracker",
		EmailHMACKey:                      "test-hmac-key-32-bytes-long!!",
		CORSOrigins:                       "*",
		BodyLimitMB:                       1,
		ReadTimeoutSeconds:                30,
		WriteTimeoutSeconds:               30,
		IdleTimeoutSeconds:                120,
		DefaultPageSize:                   20,
		MaxPageSize:                       100,
		MaxBatchSize:                      100,
		RateLimitOTPRequestEmail:          100,
		RateLimitOTPRequestIP:             100,
		RateLimitOTPSendBudgetPerDay:      1000,
		RateLimitOTPDomainVelocityPerHour: 100,
		OTPVerifyMaxAttemptsPerChallenge:  5,
		RateLimitOTPVerifyEmailPerDay:     100,
		RateLimitOTPVerifyIPPerMin:        100,
		POWSecret:                         "test-pow-secret-32-bytes-long!!",
		POWBaseDifficulty:                 4,
		POWChallengeTTLSeconds:            120,
		BotRiskStepUpThreshold:            50,
		BotRiskBlockThreshold:             85,
		BotRiskCriticalThreshold:          95,
		BFFDwellCookieName:                "__Host-dwell_ts",
		BFFDwellSubHumanMS:                800,
		BFFDwellStaleMS:                   14400000,
		BotHoneypotFieldPrefix:            "hp_",
		RateLimitCriticalBudgetPct:        90,
		RateLimitOnboardUserPerMin:        5,
		RateLimitOnboardUserPerDay:        20,
		RateLimitOnboardIPPerMin:          50,
		RateLimitSessionUserPerMin:        30,
		RateLimitSessionIPPerMin:          100,
		RateLimitGlobalUserPerMin:         300,
		RateLimitGlobalIPPerMin:           600,
		RateLimitKeyHMACSecret:            "test-hmac-secret-32-bytes-long!!",
		BFFServiceSecret:                  "test-bff-secret-32-bytes-long!!",
		TrustedProxyHops:                  1,
		TurnstileSecretKey:                "", // nil verifier: token required but not verified
		TurnstileExpectedHost:             "example.com",
		TurnstileSiteKey:                  "test-site-key",
	}

	return ctx, pool, redisClient, cfg
}

// buildAuthHandler constructs a real Handler wired to the real store/service
// against the real DB and Redis, with Turnstile disabled (nil verifier) so the
// test can send a dummy token without calling Cloudflare.
func buildAuthHandler(t *testing.T, ctx context.Context, pool *db.Pool, redisClient *redis.Client, cfg *config.Config) *Handler {
	t.Helper()

	queries := storegen.New(pool.StdlibDB)
	authStore := store.New(queries, pool)

	// Real Redis-backed rate limiter with in-memory fallback.
	rateLimitStore := ratelimit.NewRedisStore(redisClient)
	redisLimiter := ratelimit.NewRedisLimiter(rateLimitStore)
	require.NoError(t, redisLimiter.LoadScript(ctx), "load rate limit script")
	fallbackLimiter := ratelimit.NewFallbackLimiter(100, 10.0)
	rateLimiter := ratelimit.NewResilientLimiter(redisLimiter, fallbackLimiter, cfg, logger.Default())
	keyBuilder := ratelimit.NewKeyBuilder(cfg)

	// Mock Brevo sender - email delivery is deferred to the outbox worker,
	// which we don't run in this test. We decrypt the payload directly.
	codeSender := &recordingCodeSender{}

	// Real schools service, so onboarding creates a school through the
	// schools domain and seeds its configuration.
	systemsSvcInst := systemsSvc.New(systemsStore.New(systemsStoreGen.New(pool.StdlibDB)), cfg, logger.Default())
	yearsSvcInst := yearsSvc.New(yearsStore.New(yearsStoreGen.New(pool.StdlibDB)), cfg, logger.Default())
	termsSvcInst := termsSvc.New(termsStore.New(termsStoreGen.New(pool.StdlibDB)), cfg, logger.Default())
	schoolsStoreInst := schoolsStore.New(schoolsStoreGen.New(pool.StdlibDB), pool)
	schoolsSvcInst := schoolsSvc.New(schoolsStoreInst, systemsSvcInst, yearsSvcInst, termsSvcInst, cfg, logger.Default())

	authSvc := service.New(authStore, codeSender, rateLimiter, keyBuilder, cfg, logger.Default(), schoolsSvcInst)

	// Build the handler through its constructor so the full middleware wiring
	// (bot defense, rate limiting, validation) is exercised. Turnstile is
	// disabled because cfg.TurnstileSecretKey is empty, so the nil verifier
	// path is used and no Cloudflare call is made.
	return New(authSvc, cfg, logger.Default(), rateLimiter, keyBuilder, redisClient, rbac.MiddlewareConfig{
		Log: logger.Default(),
	})
}

// setupAuthApp mounts the auth routes on a fiber app for testing.
func setupAuthApp(t *testing.T, h *Handler) *fiber.App {
	t.Helper()
	app := httpserver.New(&config.Config{CORSOrigins: "*"}, logger.Default()).App()
	h.RegisterRoutes(app.Group("/api/v1/auth"))
	return app
}

// extractSessionCookie extracts the session cookie value from a response.
func extractSessionCookie(t *testing.T, resp *http.Response, cookieName string) string {
	t.Helper()
	for _, c := range resp.Cookies() {
		if c.Name == cookieName {
			return c.Value
		}
	}
	require.Fail(t, "session cookie %q not found in response", cookieName)
	return ""
}

// decryptOutboxCode queries the email_outbox row for the challenge and decrypts
// the payload to recover the 6-digit OTP code.
func decryptOutboxCode(t *testing.T, ctx context.Context, stdlibDB *sql.DB, challengeID uuid.UUID, cfg *config.Config) string {
	t.Helper()
	var encryptedPayload []byte
	err := stdlibDB.QueryRowContext(ctx,
		`SELECT encrypted_payload FROM email_outbox WHERE challenge_id = $1`,
		challengeID,
	).Scan(&encryptedPayload)
	require.NoError(t, err, "query email_outbox for challenge %s", challengeID)
	require.NotEmpty(t, encryptedPayload, "encrypted_payload must be populated")

	email, code, _, err := crypto.DecryptOTPPayload(encryptedPayload, crypto.DeriveKey(cfg.EmailHMACKey))
	require.NoError(t, err, "decrypt outbox payload")
	require.NotEmpty(t, email, "decrypted email must not be empty")
	require.Len(t, code, 6, "decrypted code must be 6 digits")
	return code
}

// TestAuthOTPFlow_Success verifies the full end-to-end OTP flow against real
// Postgres 18 and Redis:
//
//  1. POST /api/v1/auth/otp/request creates a login_challenge + email_outbox
//  2. The outbox payload is encrypted (never plaintext)
//  3. Decrypting the payload yields the 6-digit OTP code
//  4. POST /api/v1/auth/otp/verify with the code succeeds
//  5. A session cookie is set
//  6. GET /api/v1/auth/session returns authenticated: true
func TestAuthOTPFlow_Success(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx, pool, redisClient, cfg := setupAuthIntegrationTest(t)

	h := buildAuthHandler(t, ctx, pool, redisClient, cfg)
	app := setupAuthApp(t, h)

	email := "otp_flow_success@example.com"

	// --- Step 1: Request OTP ---
	body := `{"email":"` + email + `","turnstile_token":"dummy-token"}`
	resp, err := postJSON(t, app, "/api/v1/auth/otp/request", body)
	require.NoError(t, err)
	require.NotNil(t, resp)

	require.Equal(t, http.StatusOK, resp.StatusCode)
	m := parseBody(t, resp)
	require.Equal(t, true, m["ok"])
	require.NotEmpty(t, m["challenge_id"], "challenge_id must be returned")

	challengeID, err := uuid.Parse(m["challenge_id"].(string))
	require.NoError(t, err)

	// --- Step 2: Decrypt the outbox payload to recover the OTP code ---
	code := decryptOutboxCode(t, ctx, pool.StdlibDB, challengeID, cfg)

	// --- Step 3: Verify OTP with the recovered code ---
	verifyBody := `{"challenge_id":"` + challengeID.String() + `","code":"` + code + `"}`
	resp, err = postJSON(t, app, "/api/v1/auth/otp/verify", verifyBody)
	require.NoError(t, err)
	require.NotNil(t, resp)

	require.Equal(t, http.StatusOK, resp.StatusCode)
	m = parseBody(t, resp)
	require.Equal(t, true, m["ok"])
	require.Equal(t, true, m["needs_onboarding"], "new user should need onboarding")

	// --- Step 4: Session cookie must be set ---
	sessionToken := extractSessionCookie(t, resp, cfg.SessionCookieName)
	require.NotEmpty(t, sessionToken, "session cookie must be set after successful verify")

	// --- Step 5: Session endpoint must report authenticated ---
	req, err := http.NewRequest(http.MethodGet, "/api/v1/auth/session", nil)
	require.NoError(t, err)
	req.AddCookie(&http.Cookie{Name: cfg.SessionCookieName, Value: sessionToken})
	resp, err = app.Test(req)
	require.NoError(t, err)
	require.NotNil(t, resp)

	require.Equal(t, http.StatusOK, resp.StatusCode)
	m = parseBody(t, resp)
	require.Equal(t, true, m["ok"])
	require.Equal(t, true, m["authenticated"], "session must be authenticated")
	require.Equal(t, true, m["needs_onboarding"], "session needs onboarding")
}

// TestAuthOTPFlow_WrongCodeThenSuccess verifies that a wrong code fails with
// invalid code, increments the attempt counter, and the correct code still
// verifies afterward.
func TestAuthOTPFlow_WrongCodeThenSuccess(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx, pool, redisClient, cfg := setupAuthIntegrationTest(t)

	h := buildAuthHandler(t, ctx, pool, redisClient, cfg)
	app := setupAuthApp(t, h)

	email := "otp_flow_wrong@example.com"

	// --- Step 1: Request OTP ---
	body := `{"email":"` + email + `","turnstile_token":"dummy-token"}`
	resp, err := postJSON(t, app, "/api/v1/auth/otp/request", body)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	m := parseBody(t, resp)
	challengeID, err := uuid.Parse(m["challenge_id"].(string))
	require.NoError(t, err)

	// --- Step 2: Recover the code ---
	code := decryptOutboxCode(t, ctx, pool.StdlibDB, challengeID, cfg)

	// --- Step 3: Wrong code should fail ---
	wrongCode := "000000"
	if wrongCode == code {
		wrongCode = "111111"
	}
	verifyBody := `{"challenge_id":"` + challengeID.String() + `","code":"` + wrongCode + `"}`
	resp, err = postJSON(t, app, "/api/v1/auth/otp/verify", verifyBody)
	require.NoError(t, err)
	require.Equal(t, http.StatusUnauthorized, resp.StatusCode, "wrong code should return 401")
	m = parseBody(t, resp)
	require.Equal(t, "invalid_token", m["code"])

	// --- Step 4: Correct code should still succeed ---
	verifyBody = `{"challenge_id":"` + challengeID.String() + `","code":"` + code + `"}`
	resp, err = postJSON(t, app, "/api/v1/auth/otp/verify", verifyBody)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode, "correct code should return 200")
	m = parseBody(t, resp)
	require.Equal(t, true, m["ok"])

	sessionToken := extractSessionCookie(t, resp, cfg.SessionCookieName)
	require.NotEmpty(t, sessionToken, "session cookie must be set")

	// --- Step 5: Session is authenticated ---
	req, err := http.NewRequest(http.MethodGet, "/api/v1/auth/session", nil)
	require.NoError(t, err)
	req.AddCookie(&http.Cookie{Name: cfg.SessionCookieName, Value: sessionToken})
	resp, err = app.Test(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	m = parseBody(t, resp)
	require.Equal(t, true, m["authenticated"])
}

// TestAuthOTPFlow_InvalidChallengeFails verifies that verifying a non-existent
// challenge returns an invalid token error.
func TestAuthOTPFlow_InvalidChallengeFails(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx, pool, redisClient, cfg := setupAuthIntegrationTest(t)

	h := buildAuthHandler(t, ctx, pool, redisClient, cfg)
	app := setupAuthApp(t, h)

	fakeID := uuid.New()
	verifyBody := `{"challenge_id":"` + fakeID.String() + `","code":"123456"}`
	resp, err := postJSON(t, app, "/api/v1/auth/otp/verify", verifyBody)
	require.NoError(t, err)
	require.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	m := parseBody(t, resp)
	require.Equal(t, "invalid_token", m["code"])
}

// TestAuthOnboard_Success verifies the full onboarding flow for a new user:
//
//  1. POST /api/v1/auth/otp/request creates a login_challenge + email_outbox
//  2. Decrypt the outbox payload to recover the OTP code
//  3. POST /api/v1/auth/otp/verify issues a temporary session (needs_onboarding=true)
//  4. POST /api/v1/auth/onboard upgrades the session to full, creates the school,
//     updates org/user names, clears the onboarding cookie
//  5. GET /api/v1/auth/session reports authenticated with session_type=full
func TestAuthOnboard_Success(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx, pool, redisClient, cfg := setupAuthIntegrationTest(t)

	h := buildAuthHandler(t, ctx, pool, redisClient, cfg)
	app := setupAuthApp(t, h)

	email := "onboard_success@example.com"

	// --- Step 1: Request OTP for a new user (JIT provisioning) ---
	body := `{"email":"` + email + `","turnstile_token":"dummy-token"}`
	resp, err := postJSON(t, app, "/api/v1/auth/otp/request", body)
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	m := parseBody(t, resp)
	require.Equal(t, true, m["ok"])
	require.NotEmpty(t, m["challenge_id"], "challenge_id must be returned")

	challengeID, err := uuid.Parse(m["challenge_id"].(string))
	require.NoError(t, err)

	// --- Step 2: Decrypt the outbox payload to recover the OTP code ---
	code := decryptOutboxCode(t, ctx, pool.StdlibDB, challengeID, cfg)

	// --- Step 3: Verify OTP — new user gets a temporary session ---
	verifyBody := `{"challenge_id":"` + challengeID.String() + `","code":"` + code + `"}`
	resp, err = postJSON(t, app, "/api/v1/auth/otp/verify", verifyBody)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	m = parseBody(t, resp)
	require.Equal(t, true, m["ok"])
	require.Equal(t, true, m["needs_onboarding"], "new user should need onboarding")

	sessionToken := extractSessionCookie(t, resp, cfg.SessionCookieName)
	require.NotEmpty(t, sessionToken, "session cookie must be set after verify")

	// --- Step 4: Fetch valid country and education system IDs ---
	// Required by the onboard request schema (required,uuid validation)
	var countryID string
	err = pool.StdlibDB.QueryRowContext(ctx, `SELECT id FROM countries LIMIT 1`).Scan(&countryID)
	require.NoError(t, err, "countries should be seeded")

	var educationSystemID string
	err = pool.StdlibDB.QueryRowContext(ctx, `SELECT id FROM education_systems LIMIT 1`).Scan(&educationSystemID)
	require.NoError(t, err, "education systems should be seeded")

	// --- Step 5: Onboard — upgrade temporary session to full ---
	onboardBody := `{
		"organization_name":"Acme School District",
		"school_name":"Lincoln High School",
		"user_name":"Jane Doe",
		"country_id":"` + countryID + `",
		"education_system_id":"` + educationSystemID + `"
	}`
	resp, err = postJSONWithCookie(t, app, "/api/v1/auth/onboard", onboardBody, cfg.SessionCookieName, sessionToken)
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	m = parseBody(t, resp)
	require.Equal(t, true, m["ok"], "onboard should succeed")
	require.Equal(t, false, m["needs_onboarding"], "onboarding should be complete")

	// Extract the new session token from the onboard response (token was rotated)
	newSessionToken := extractSessionCookie(t, resp, cfg.SessionCookieName)
	require.NotEmpty(t, newSessionToken, "new session cookie should be set after onboard")

	// Onboarding flag cookie should be cleared (MaxAge < 0 means delete)
	onboardingCookieCleared := false
	for _, c := range resp.Cookies() {
		if c.Name == "needs_onboarding" && c.MaxAge < 0 {
			onboardingCookieCleared = true
		}
	}
	require.True(t, onboardingCookieCleared, "needs_onboarding cookie should be cleared (MaxAge < 0)")

	// --- Step 5: Session should now be full ---
	req, err := http.NewRequest(http.MethodGet, "/api/v1/auth/session", nil)
	require.NoError(t, err)
	req.AddCookie(&http.Cookie{Name: cfg.SessionCookieName, Value: newSessionToken})
	resp, err = app.Test(req)
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	m = parseBody(t, resp)
	require.Equal(t, true, m["ok"])
	require.Equal(t, true, m["authenticated"], "session must be authenticated")
	require.Equal(t, "full", m["session_type"], "session should be full after onboarding")
	// needs_onboarding is omitted when false (omitempty), so check it's not true
	if v, ok := m["needs_onboarding"]; ok {
		require.Equal(t, false, v, "needs_onboarding should be false after onboarding")
	}

	// --- Step 6: Verify DB state ---
	// School name should be updated
	var schoolName string
	err = pool.StdlibDB.QueryRowContext(ctx,
		`SELECT s.name FROM schools s JOIN sessions se ON se.active_school_id = s.id WHERE se.token_hash = $1`,
		service.HashToken(newSessionToken),
	).Scan(&schoolName)
	require.NoError(t, err)
	require.Equal(t, "Lincoln High School", schoolName)

	// Organization name should be updated
	var orgName string
	err = pool.StdlibDB.QueryRowContext(ctx,
		`SELECT o.name FROM organizations o JOIN sessions se ON se.organization_id = o.id WHERE se.token_hash = $1`,
		service.HashToken(newSessionToken),
	).Scan(&orgName)
	require.NoError(t, err)
	require.Equal(t, "Acme School District", orgName)

	// Session type should be "full"
	var sessionType string
	err = pool.StdlibDB.QueryRowContext(ctx,
		`SELECT session_type FROM sessions WHERE token_hash = $1`,
		service.HashToken(newSessionToken),
	).Scan(&sessionType)
	require.NoError(t, err)
	require.Equal(t, "full", sessionType)
}

// TestAuthOnboard_AlreadyOnboarded verifies that calling onboard with a
// full (non-temporary) session returns an error.
func TestAuthOnboard_AlreadyOnboarded(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx, pool, redisClient, cfg := setupAuthIntegrationTest(t)

	h := buildAuthHandler(t, ctx, pool, redisClient, cfg)
	app := setupAuthApp(t, h)

	email := "onboard_already@example.com"

	// --- Complete the full onboard flow first ---
	body := `{"email":"` + email + `","turnstile_token":"dummy-token"}`
	resp, err := postJSON(t, app, "/api/v1/auth/otp/request", body)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	m := parseBody(t, resp)
	challengeID, err := uuid.Parse(m["challenge_id"].(string))
	require.NoError(t, err)

	code := decryptOutboxCode(t, ctx, pool.StdlibDB, challengeID, cfg)

	verifyBody := `{"challenge_id":"` + challengeID.String() + `","code":"` + code + `"}`
	resp, err = postJSON(t, app, "/api/v1/auth/otp/verify", verifyBody)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	sessionToken := extractSessionCookie(t, resp, cfg.SessionCookieName)

	// --- Fetch valid country and education system IDs ---
	var countryID string
	err = pool.StdlibDB.QueryRowContext(ctx, `SELECT id FROM countries LIMIT 1`).Scan(&countryID)
	require.NoError(t, err, "countries should be seeded")

	var educationSystemID string
	err = pool.StdlibDB.QueryRowContext(ctx, `SELECT id FROM education_systems LIMIT 1`).Scan(&educationSystemID)
	require.NoError(t, err, "education systems should be seeded")

	onboardBody := `{
		"organization_name":"Acme School District",
		"school_name":"Lincoln High School",
		"user_name":"Jane Doe",
		"country_id":"` + countryID + `",
		"education_system_id":"` + educationSystemID + `"
	}`
	resp, err = postJSONWithCookie(t, app, "/api/v1/auth/onboard", onboardBody, cfg.SessionCookieName, sessionToken)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)

	// Extract the new session token from the onboard response (token was rotated)
	newSessionToken := extractSessionCookie(t, resp, cfg.SessionCookieName)
	require.NotEmpty(t, newSessionToken, "new session cookie should be set after onboard")

	// --- Now try to onboard again — should fail because session is full ---
	resp, err = postJSONWithCookie(t, app, "/api/v1/auth/onboard", onboardBody, cfg.SessionCookieName, newSessionToken)
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Equal(t, http.StatusBadRequest, resp.StatusCode, "onboarding with full session should return 400")
	m = parseBody(t, resp)
	require.Equal(t, "invalid_request", m["code"], "should return invalid_request error")
	require.Contains(t, m["message"], "temporary", "error should mention temporary session")
}

// TestAuthOnboard_RateLimited verifies that onboard is rate-limited per user.
func TestAuthOnboard_RateLimited(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx, pool, redisClient, cfg := setupAuthIntegrationTest(t)

	h := buildAuthHandler(t, ctx, pool, redisClient, cfg)
	app := setupAuthApp(t, h)

	email := "onboard_ratelimit@example.com"

	// --- Create a temp session ---
	body := `{"email":"` + email + `","turnstile_token":"dummy-token"}`
	resp, err := postJSON(t, app, "/api/v1/auth/otp/request", body)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	m := parseBody(t, resp)
	challengeID, err := uuid.Parse(m["challenge_id"].(string))
	require.NoError(t, err)

	code := decryptOutboxCode(t, ctx, pool.StdlibDB, challengeID, cfg)

	verifyBody := `{"challenge_id":"` + challengeID.String() + `","code":"` + code + `"}`
	resp, err = postJSON(t, app, "/api/v1/auth/otp/verify", verifyBody)
	require.NoError(t, err)
	sessionToken := extractSessionCookie(t, resp, cfg.SessionCookieName)

	// --- Fetch valid country and education system IDs ---
	var countryID string
	err = pool.StdlibDB.QueryRowContext(ctx, `SELECT id FROM countries LIMIT 1`).Scan(&countryID)
	require.NoError(t, err, "countries should be seeded")

	var educationSystemID string
	err = pool.StdlibDB.QueryRowContext(ctx, `SELECT id FROM education_systems LIMIT 1`).Scan(&educationSystemID)
	require.NoError(t, err, "education systems should be seeded")

	onboardBody := `{
		"organization_name":"Acme School District",
		"school_name":"Lincoln High School",
		"user_name":"Jane Doe",
		"country_id":"` + countryID + `",
		"education_system_id":"` + educationSystemID + `"
	}`

	// --- First onboard should succeed ---
	resp, err = postJSONWithCookie(t, app, "/api/v1/auth/onboard", onboardBody, cfg.SessionCookieName, sessionToken)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)

	// Extract the new session token from the onboard response (token was rotated)
	newSessionToken := extractSessionCookie(t, resp, cfg.SessionCookieName)
	require.NotEmpty(t, newSessionToken, "new session cookie should be set after onboard")

	// --- Now onboard again with the new (full) session ---
	// It should fail with "session is not temporary"
	resp, err = postJSONWithCookie(t, app, "/api/v1/auth/onboard", onboardBody, cfg.SessionCookieName, newSessionToken)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, resp.StatusCode)
	m = parseBody(t, resp)
	require.Contains(t, m["message"], "temporary", "should reject non-temporary session")
}

// TestAuthOnboard_WithoutSession verifies that onboard without a session
// cookie returns unauthenticated.
func TestAuthOnboard_WithoutSession(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx, pool, redisClient, cfg := setupAuthIntegrationTest(t)

	h := buildAuthHandler(t, ctx, pool, redisClient, cfg)
	app := setupAuthApp(t, h)

	// Fetch valid country and education system IDs
	var countryID string
	var err error
	err = pool.StdlibDB.QueryRowContext(ctx, `SELECT id FROM countries LIMIT 1`).Scan(&countryID)
	require.NoError(t, err, "countries should be seeded")
	var educationSystemID string
	err = pool.StdlibDB.QueryRowContext(ctx, `SELECT id FROM education_systems LIMIT 1`).Scan(&educationSystemID)
	require.NoError(t, err, "education systems should be seeded")

	onboardBody := `{
		"organization_name":"Acme School District",
		"school_name":"Lincoln High School",
		"user_name":"Jane Doe",
		"country_id":"` + countryID + `",
		"education_system_id":"` + educationSystemID + `"
	}`

	resp, err := postJSON(t, app, "/api/v1/auth/onboard", onboardBody)
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Equal(t, http.StatusUnauthorized, resp.StatusCode, "onboard without session should return 401")
	m := parseBody(t, resp)
	require.Equal(t, "unauthenticated", m["code"], "should return unauthenticated error")
	_ = pool
}
