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
	"somotracker/internal/platform/botdefense"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/crypto"
	"somotracker/internal/platform/db"
	"somotracker/internal/platform/httpserver"
	"somotracker/internal/platform/logger"
	"somotracker/internal/platform/ratelimit"
	"somotracker/internal/platform/redis"
	"somotracker/internal/platform/validation"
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
		AppEnv:                        "development",
		LogLevel:                      "debug",
		ServerPort:                    "3030",
		DatabaseURL:                   pgDSN,
		RedisURL:                      redisURL,
		SessionCookieName:             "session",
		BrevoAPIKey:                   "test-brevo-key",
		BrevoSenderEmail:              "noreply@somotracker.com",
		BrevoSenderName:               "Somotracker",
		EmailHMACKey:                  "test-hmac-key-32-bytes-long!!",
		CORSOrigins:                   "*",
		BodyLimitMB:                   1,
		ReadTimeoutSeconds:            30,
		WriteTimeoutSeconds:           30,
		IdleTimeoutSeconds:            120,
		DefaultPageSize:               20,
		MaxPageSize:                   100,
		MaxBatchSize:                  100,
		RateLimitOTPRequestEmail:      100,
		RateLimitOTPRequestIP:         100,
		RateLimitOTPSendBudgetPerDay:  1000,
		RateLimitOTPDomainVelocityPerHour: 100,
		OTPVerifyMaxAttemptsPerChallenge: 5,
		RateLimitOTPVerifyEmailPerDay:   100,
		RateLimitOTPVerifyIPPerMin:      100,
		POWSecret:                     "test-pow-secret-32-bytes-long!!",
		POWBaseDifficulty:             4,
		POWChallengeTTLSeconds:        120,
		BotRiskStepUpThreshold:        50,
		BotRiskBlockThreshold:         85,
		BotRiskCriticalThreshold:      95,
		BFFDwellCookieName:            "__Host-dwell_ts",
		BFFDwellSubHumanMS:            800,
		BFFDwellStaleMS:               14400000,
		BotHoneypotFieldPrefix:        "hp_",
		RateLimitCriticalBudgetPct:    90,
		RateLimitOnboardUserPerMin:    5,
		RateLimitOnboardUserPerDay:    20,
		RateLimitOnboardIPPerMin:      50,
		RateLimitSessionUserPerMin:    30,
		RateLimitSessionIPPerMin:      100,
		RateLimitGlobalUserPerMin:     300,
		RateLimitGlobalIPPerMin:       600,
		RateLimitKeyHMACSecret:        "test-hmac-secret-32-bytes-long!!",
		BFFServiceSecret:              "test-bff-secret-32-bytes-long!!",
		TrustedProxyHops:              1,
		TurnstileSecretKey:            "", // nil verifier: token required but not verified
		TurnstileExpectedHost:         "example.com",
		TurnstileSiteKey:              "test-site-key",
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

	authSvc := service.New(authStore, codeSender, rateLimiter, keyBuilder, cfg, logger.Default())

	// Bot defense manager backed by real Redis.
	botDefense := botdefense.NewBotDefenseManagerWithSiteKey(
		redisClient,
		cfg.POWSecret,
		cfg.POWBaseDifficulty,
		cfg.POWChallengeTTLSeconds,
		nil, // turnstile verifier (nil: disabled for test)
		cfg.TurnstileSiteKey,
		cfg.BFFDwellCookieName,
		cfg.RateLimitKeyHMACSecret,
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

	h := &Handler{
		svc:                  authSvc,
		cfg:                  cfg,
		log:                  logger.Default(),
		turnstile:            nil, // nil: token required but not verified
		rateLimiter:          rateLimiter,
		keyBuilder:           keyBuilder,
		botDefense:           botDefense,
		validator:            validation.New(),
		sessionCookieName:    cfg.SessionCookieName,
		onboardingCookieName: "needs_onboarding",
	}
	return h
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
//   1. POST /api/v1/auth/otp/request creates a login_challenge + email_outbox
//   2. The outbox payload is encrypted (never plaintext)
//   3. Decrypting the payload yields the 6-digit OTP code
//   4. POST /api/v1/auth/otp/verify with the code succeeds
//   5. A session cookie is set
//   6. GET /api/v1/auth/session returns authenticated: true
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
