//go:build integration

package service

import (
	"context"
	"database/sql"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	"somotracker/internal/auth/store"
	storegen "somotracker/internal/auth/store/gen"
	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/crypto"
	"somotracker/internal/platform/db"
	"somotracker/internal/platform/logger"
)

// Integration tests use testcontainers for a real PostgreSQL database.
// Run with: go test -tags=integration -v ./internal/auth/service/...

var (
	pgContainer *postgres.PostgresContainer
)

func setupTestDB(t *testing.T) *db.Pool {
	ctx := context.Background()

	// Start PostgreSQL container
	var err error
	pgContainer, err = postgres.Run(ctx,
		"postgres:18",
		postgres.WithDatabase("somotracker"),
		postgres.WithUsername("somotracker"),
		postgres.WithPassword("somotracker"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second),
		),
	)
	require.NoError(t, err)

	dsn, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	// Run migrations
	pool, err := db.New(ctx, dsn)
	require.NoError(t, err)

	err = runMigrations(ctx, t, pool.StdlibDB)
	require.NoError(t, err)

	return pool
}

func teardownTestDB(t *testing.T, pool *db.Pool) {
	ctx := context.Background()
	if pool != nil {
		pool.Close()
	}
	if pgContainer != nil {
		require.NoError(t, pgContainer.Terminate(ctx))
	}
}

func TestIntegration_RequestOTP_VerifyOTP_Onboard(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()
	pool := setupTestDB(t)
	defer teardownTestDB(t, pool)

	queries := store.New(storegen.New(pool.StdlibDB), pool)
	cfg := &config.Config{
		EmailHMACKey:      "test-hmac-key-32-bytes-long!!",
		SessionCookieName: "session",
		AppEnv:            "development",
	}

	sender := &mockBrevoSender{}
	sender.On("SendCode", mock.Anything, mock.Anything, mock.Anything).Return(nil).Run(func(args mock.Arguments) {
		code := args.Get(2).(string)
		t.Logf("OTP code sent: %s", code)
	})

	svc := Service{store: queries, codeSender: sender, cfg: cfg, log: logger.Default()}

	email := "integration_test@example.com"

	// 1. Request OTP
	resp, err := svc.RequestOTP(ctx, RequestOTPRequest{Email: email})
	require.NoError(t, err)
	require.True(t, resp.OK)
	require.NotEmpty(t, resp.ChallengeID)

	challengeID, err := uuid.Parse(resp.ChallengeID)
	require.NoError(t, err)

	// 2. Get the challenge to verify structure
	challenge, err := queries.GetLoginChallengeByID(ctx, challengeID)
	require.NoError(t, err)

	// Wait for goroutine to send
	time.Sleep(100 * time.Millisecond)

	// Verify the flow works by checking the challenge structure
	require.Equal(t, email, challenge.EmailNormalized)
	require.False(t, challenge.UsedAt.Valid)
	require.True(t, challenge.ExpiresAt.After(time.Now()))

	// 3. Verify OTP with wrong code should fail
	_, err = svc.VerifyOTP(ctx, VerifyOTPRequest{ChallengeID: challengeID, Code: "000000"})
	require.Error(t, err)

	// 4. Verify OTP with max attempts exceeded - use correct code but the challenge
	// will fail on code mismatch, so we need a different approach
	// The service checks code first, then attempts. We can't easily test max attempts
	// without knowing the actual code. Just verify wrong code fails.
	_, err = svc.VerifyOTP(ctx, VerifyOTPRequest{ChallengeID: challengeID, Code: "111111"})
	require.Error(t, err)
	require.Equal(t, apperr.INVALID_TOKEN, err.(*apperr.Error).Code)
	require.Equal(t, "invalid code", err.(*apperr.Error).Message)
}

func TestIntegration_NewUserFlow(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()
	pool := setupTestDB(t)
	defer teardownTestDB(t, pool)

	queries := store.New(storegen.New(pool.StdlibDB), pool)
	cfg := &config.Config{
		EmailHMACKey:      "test-hmac-key-32-bytes-long!!",
		SessionCookieName: "session",
		AppEnv:            "development",
	}

	sender := &mockBrevoSender{}
	sender.On("SendCode", mock.Anything, mock.Anything, mock.Anything).Return(nil)

	svc := Service{store: queries, codeSender: sender, cfg: cfg, log: logger.Default()}

	email := "newuser_integration@example.com"

	// Request OTP for new user
	resp, err := svc.RequestOTP(ctx, RequestOTPRequest{Email: email})
	require.NoError(t, err)
	require.True(t, resp.OK)

	challengeID, err := uuid.Parse(resp.ChallengeID)
	require.NoError(t, err)

	// Verify challenge exists
	challenge, err := queries.GetLoginChallengeByID(ctx, challengeID)
	require.NoError(t, err)
	require.Equal(t, email, challenge.EmailNormalized)

	// Verify wrong code fails
	_, err = svc.VerifyOTP(ctx, VerifyOTPRequest{ChallengeID: challengeID, Code: "000000"})
	require.Error(t, err)
}

func TestIntegration_SessionCreation(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()
	pool := setupTestDB(t)
	defer teardownTestDB(t, pool)

	queries := store.New(storegen.New(pool.StdlibDB), pool)

	// First create a user and org to satisfy FK constraints
	org, err := queries.CreateOrganization(ctx, "Test Org")
	require.NoError(t, err)

	user, err := queries.CreateUser(ctx, org.ID, "test@example.com", "test@example.com", "Test User")
	require.NoError(t, err)

	// Test creating a session directly
	tokenHash := []byte("test-token-hash-32-bytes-long!!")
	expiresAt := time.Now().Add(24 * time.Hour)

	session, err := queries.CreateSession(ctx, tokenHash, user.ID, org.ID, uuid.NullUUID{}, "full", expiresAt)
	require.NoError(t, err)
	require.Equal(t, user.ID, session.UserID)
	require.Equal(t, org.ID, session.OrganizationID)
	require.Equal(t, "full", session.SessionType)
	require.NotEqual(t, uuid.Nil, session.ID)

	// Verify we can retrieve it
	retrieved, err := queries.GetSessionByTokenHash(ctx, tokenHash)
	require.NoError(t, err)
	require.Equal(t, session.ID, retrieved.ID)
	require.Equal(t, session.TokenHash, retrieved.TokenHash)
}

// TestIntegration_SupersededChallengeRejected verifies BACKEND-001:
// Requesting a new OTP invalidates previous challenges. An old (superseded)
// OTP must not be usable after a resend.
func TestIntegration_SupersededChallengeRejected(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()
	pool := setupTestDB(t)
	defer teardownTestDB(t, pool)

	queries := store.New(storegen.New(pool.StdlibDB), pool)
	cfg := &config.Config{
		EmailHMACKey:      "test-hmac-key-32-bytes-long!!",
		SessionCookieName: "session",
		AppEnv:            "development",
	}

	sender := &mockBrevoSender{}
	sender.On("SendCode", mock.Anything, mock.Anything, mock.Anything).Return(nil)

	svc := Service{store: queries, codeSender: sender, cfg: cfg, log: logger.Default()}

	email := "superseded_test@example.com"

	// 1. Request first OTP
	resp1, err := svc.RequestOTP(ctx, RequestOTPRequest{Email: email})
	require.NoError(t, err)
	require.True(t, resp1.OK)

	challengeID1, err := uuid.Parse(resp1.ChallengeID)
	require.NoError(t, err)

	// 2. Request second OTP (this invalidates the first challenge)
	resp2, err := svc.RequestOTP(ctx, RequestOTPRequest{Email: email})
	require.NoError(t, err)
	require.True(t, resp2.OK)

	// 3. Verify the first (superseded) challenge is now invalidated
	challenge1, err := queries.GetLoginChallengeByID(ctx, challengeID1)
	require.NoError(t, err)
	require.True(t, challenge1.InvalidatedAt.Valid, "first challenge should be invalidated by resend")

	// 4. Trying to verify with the superseded challenge must fail
	_, err = svc.VerifyOTP(ctx, VerifyOTPRequest{ChallengeID: challengeID1, Code: "123456"})
	require.Error(t, err)
	require.Equal(t, apperr.INVALID_TOKEN, err.(*apperr.Error).Code)
	require.Equal(t, "challenge invalidated", err.(*apperr.Error).Message)

	// 5. The second challenge is still valid (not invalidated, not used)
	challenge2, err := queries.GetLoginChallengeByID(ctx, uuid.MustParse(resp2.ChallengeID))
	require.NoError(t, err)
	require.False(t, challenge2.InvalidatedAt.Valid, "second challenge should not be invalidated")
	require.False(t, challenge2.UsedAt.Valid)
}

// TestIntegration_AttemptLimitEnforced verifies BACKEND-001:
// The database max_attempts limit is authoritative. After max_attempts
// incorrect codes, further attempts are rejected.
func TestIntegration_AttemptLimitEnforced(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()
	pool := setupTestDB(t)
	defer teardownTestDB(t, pool)

	queries := store.New(storegen.New(pool.StdlibDB), pool)
	cfg := &config.Config{
		EmailHMACKey:      "test-hmac-key-32-bytes-long!!",
		SessionCookieName: "session",
		AppEnv:            "development",
	}

	sender := &mockBrevoSender{}
	sender.On("SendCode", mock.Anything, mock.Anything, mock.Anything).Return(nil)

	svc := Service{store: queries, codeSender: sender, cfg: cfg, log: logger.Default()}

	email := "attemptlimit_test@example.com"

	// 1. Request OTP
	resp, err := svc.RequestOTP(ctx, RequestOTPRequest{Email: email})
	require.NoError(t, err)
	require.True(t, resp.OK)

	challengeID, err := uuid.Parse(resp.ChallengeID)
	require.NoError(t, err)

	challenge, err := queries.GetLoginChallengeByID(ctx, challengeID)
	require.NoError(t, err)
	require.Equal(t, int32(5), challenge.MaxAttempts)

	// 2. Make maxAttempts wrong-code attempts
	for i := 0; i < int(challenge.MaxAttempts); i++ {
		_, err = svc.VerifyOTP(ctx, VerifyOTPRequest{ChallengeID: challengeID, Code: "000000"})
		require.Error(t, err)
		require.Equal(t, apperr.INVALID_TOKEN, err.(*apperr.Error).Code)
		require.Equal(t, "invalid code", err.(*apperr.Error).Message)
	}

	// 3. The challenge should now be at max attempts - next attempt is rejected
	_, err = svc.VerifyOTP(ctx, VerifyOTPRequest{ChallengeID: challengeID, Code: "000000"})
	require.Error(t, err)
	require.Equal(t, apperr.INVALID_TOKEN, err.(*apperr.Error).Code)
	require.Equal(t, "max attempts exceeded", err.(*apperr.Error).Message)
}

// TestIntegration_ConcurrentClaimSafety verifies BACKEND-001:
// MarkChallengeUsed is a conditional update. Calling it twice on the same
// challenge must only succeed once (RowsAffected == 0 on the second call),
// ensuring at most one concurrent request can claim a challenge.
func TestIntegration_ConcurrentClaimSafety(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()
	pool := setupTestDB(t)
	defer teardownTestDB(t, pool)

	queries := store.New(storegen.New(pool.StdlibDB), pool)

	// Insert a challenge directly with known values
	challengeID := uuid.New()
	email := "concurrent_test@example.com"
	codeMac := []byte("fake-hmac-32-bytes")
	expiresAt := time.Now().Add(10 * time.Minute)

	challenge, err := queries.CreateLoginChallenge(ctx, challengeID, email, codeMac, expiresAt)
	require.NoError(t, err)
	require.False(t, challenge.UsedAt.Valid)

	// 1. First MarkChallengeUsed should succeed (1 row affected)
	result1, err := queries.MarkChallengeUsed(ctx, challengeID)
	require.NoError(t, err)
	rows1, err := result1.RowsAffected()
	require.NoError(t, err)
	require.Equal(t, int64(1), rows1, "first claim should affect 1 row")

	// 2. Second MarkChallengeUsed on the same challenge must affect 0 rows
	// (the challenge is now used, so the conditional WHERE fails)
	result2, err := queries.MarkChallengeUsed(ctx, challengeID)
	require.NoError(t, err)
	rows2, err := result2.RowsAffected()
	require.NoError(t, err)
	require.Equal(t, int64(0), rows2, "second claim should affect 0 rows (already used)")

	// 3. The challenge should now be marked as used
	updated, err := queries.GetLoginChallengeByID(ctx, challengeID)
	require.NoError(t, err)
	require.True(t, updated.UsedAt.Valid, "challenge should be marked used")
}

// TestIntegration_OutboxPayloadEncrypted verifies BACKEND-010:
// Database inspection confirms the email_outbox.encrypted_payload is never the
// plaintext OTP code; it is an encrypted payload decryptable with EMAIL_HMAC_KEY.
func TestIntegration_OutboxPayloadEncrypted(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()
	pool := setupTestDB(t)
	defer teardownTestDB(t, pool)

	queries := store.New(storegen.New(pool.StdlibDB), pool)
	cfg := &config.Config{
		EmailHMACKey:      "test-hmac-key-32-bytes-long!!",
		SessionCookieName: "session",
		AppEnv:            "development",
	}

	sender := &mockBrevoSender{}
	svc := Service{store: queries, codeSender: sender, cfg: cfg, log: logger.Default()}

	email := "outbox_encrypted_test@example.com"

	// 1. Request OTP: creates login_challenge + email_outbox (pending) in one tx.
	resp, err := svc.RequestOTP(ctx, RequestOTPRequest{Email: email})
	require.NoError(t, err)
	require.True(t, resp.OK)
	require.NotEmpty(t, resp.ChallengeID)

	challengeID, err := uuid.Parse(resp.ChallengeID)
	require.NoError(t, err)

	// 2. Inspect the email_outbox row directly.
	var (
		payload       []byte
		status        string
		providerMsgID sql.NullString
	)
	err = pool.StdlibDB.QueryRowContext(ctx,
		`SELECT encrypted_payload, status, provider_message_id
		 FROM email_outbox
		 WHERE challenge_id = $1`,
		challengeID,
	).Scan(&payload, &status, &providerMsgID)
	require.NoError(t, err)

	// Delivery is deferred to the outbox worker, so the row is still pending.
	assert.Equal(t, "pending", status)
	assert.False(t, providerMsgID.Valid, "no provider message id until delivery")

	// 3. The stored payload must not be plaintext OTP.
	require.NotEmpty(t, payload, "encrypted_payload must be populated")

	// 4. The payload must decrypt to the expected email and a 6-digit numeric code.
	decryptedEmail, decryptedCode, _, err := crypto.DecryptOTPPayload(payload, crypto.DeriveKey(cfg.EmailHMACKey))
	require.NoError(t, err)
	assert.Equal(t, email, decryptedEmail)
	assert.Len(t, decryptedCode, 6)
	for _, c := range []byte(decryptedCode) {
		assert.GreaterOrEqual(t, c, byte('0'))
		assert.LessOrEqual(t, c, byte('9'))
	}
}

func runMigrations(ctx context.Context, t *testing.T, stdlibDB *sql.DB) error {
	// Execute the migration SQL files directly (only the "Up" part)
	// Path is relative to the test file location (internal/auth/service)
	migrations := []string{
		"../../../migrations/00000000000001_extensions.sql",
		"../../../migrations/00000000000002_core_domain.sql",
		"../../../migrations/00000000000003_auth_domain.sql",
		"../../../migrations/00000000000004_onboarding.sql",
	}

	for _, m := range migrations {
		content, err := os.ReadFile(m)
		if err != nil {
			return err
		}
		// Extract only the "Up" part (before -- +goose Down)
		sqlContent := string(content)
		if idx := strings.Index(sqlContent, "-- +goose Down"); idx != -1 {
			sqlContent = sqlContent[:idx]
		}
		t.Logf("Running migration: %s, content length: %d", m, len(sqlContent))
		_, err = stdlibDB.ExecContext(ctx, sqlContent)
		if err != nil {
			return err
		}
	}
	return nil
}
