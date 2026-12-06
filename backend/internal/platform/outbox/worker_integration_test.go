//go:build integration

package outbox

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"somotracker/internal/auth/store"
	storegen "somotracker/internal/auth/store/gen"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/crypto"
	"somotracker/internal/platform/db"
	"somotracker/internal/platform/logger"
)

// integrationMockSender records SendCode invocations for assertion.
// Named differently from worker_test.go's mockSender to avoid redeclaration
// in the same package.
type integrationMockSender struct {
	mock.Mock
	lastEmail string
	lastCode  string
	callCount int
}

func (m *integrationMockSender) SendCode(ctx context.Context, email, code string) error {
	m.callCount++
	m.lastEmail = email
	m.lastCode = code
	args := m.Called(ctx, email, code)
	return args.Error(0)
}

// migrationsDir resolves backend/migrations relative to this test file so the
// test works regardless of the current working directory.
func migrationsDir() string {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		return "./migrations"
	}
	dir := filepath.Dir(filename)
	// backend/internal/platform/outbox -> backend/migrations
	candidate := filepath.Join(dir, "..", "..", "..", "migrations")
	if info, err := os.Stat(candidate); err == nil && info.IsDir() {
		return candidate
	}
	return "./migrations"
}

// runMigrations executes every migration SQL file (Up portion only) against the
// given database, sorted by name.
func runMigrations(ctx context.Context, t *testing.T, stdlibDB *sql.DB) error {
	t.Helper()
	entries, err := os.ReadDir(migrationsDir())
	require.NoError(t, err, "read migrations dir %s", migrationsDir())

	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)
	require.NotEmpty(t, files, "no migration files found in %s", migrationsDir())

	for _, name := range files {
		content, err := os.ReadFile(filepath.Join(migrationsDir(), name))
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

// setupOutboxTestDB starts a real PostgreSQL 18 container, applies all
// migrations, and returns a connection pool.
func setupOutboxTestDB(t *testing.T) *db.Pool {
	t.Helper()
	ctx := context.Background()

	pgContainer, err := postgres.Run(ctx,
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
	require.NoError(t, err, "failed to start PostgreSQL container")
	t.Cleanup(func() {
		require.NoError(t, pgContainer.Terminate(ctx))
	})

	dsn, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	pool, err := db.New(ctx, dsn)
	require.NoError(t, err, "failed to connect to test database")

	require.NoError(t, runMigrations(ctx, t, pool.StdlibDB), "failed to apply migrations")

	return pool
}

// hmacKey is the key shared by the test payload encryption and the worker config.
const hmacKey = "test-hmac-key-32-bytes-long!!"

// createOutboxRow inserts a login challenge and a pending email_outbox row with
// an encrypted OTP payload, returning the outbox row id.
func createOutboxRow(t *testing.T, ctx context.Context, st *store.Store, email, code string) uuid.UUID {
	t.Helper()
	expiresAt := time.Now().Add(10 * time.Minute)

	challengeID := uuid.New()
	_, err := st.CreateLoginChallenge(ctx, challengeID, email, []byte("fake-mac"), expiresAt)
	require.NoError(t, err, "create login challenge")

	encryptedPayload, err := crypto.EncryptOTPPayload(email, code, expiresAt, crypto.DeriveKey(hmacKey))
	require.NoError(t, err, "encrypt payload")

	outbox, err := st.CreateEmailOutbox(ctx, challengeID, encryptedPayload)
	require.NoError(t, err, "create email outbox")
	require.Equal(t, "pending", outbox.Status)

	return outbox.ID
}

// getOutboxStatus queries the email_outbox row and returns its status, attempts,
// next_attempt_at, and provider_message_id.
func getOutboxStatus(t *testing.T, ctx context.Context, stdlibDB *sql.DB, id uuid.UUID) (string, int32, sql.NullTime, sql.NullString) {
	t.Helper()
	var (
		status          string
		attempts        int32
		nextAttemptAt   sql.NullTime
		providerMessage sql.NullString
	)
	err := stdlibDB.QueryRowContext(ctx,
		`SELECT status, attempts, next_attempt_at, provider_message_id
		 FROM email_outbox
		 WHERE id = $1`,
		id,
	).Scan(&status, &attempts, &nextAttemptAt, &providerMessage)
	require.NoError(t, err, "query outbox row %s", id)
	return status, attempts, nextAttemptAt, providerMessage
}

// TestWorkerIntegration_SuccessfulSendTransitionsToSent verifies that a pending
// outbox row with a valid encrypted payload is delivered by the sender and
// transitions to 'sent' against a real database.
func TestWorkerIntegration_SuccessfulSendTransitionsToSent(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()
	pool := setupOutboxTestDB(t)
	defer pool.Close()

	queries := storegen.New(pool.StdlibDB)
	st := store.New(queries, pool)
	cfg := &config.Config{EmailHMACKey: hmacKey}

	email := "integration_outbox_success@example.com"
	code := "123456"
	outboxID := createOutboxRow(t, ctx, st, email, code)

	sender := &integrationMockSender{}
	sender.On("SendCode", ctx, email, code).Return(nil).Once()

	w := New(st, sender, cfg, logger.Default())
	w.processOnce(ctx)

	sender.AssertExpectations(t)

	status, attempts, nextAttemptAt, providerMessage := getOutboxStatus(t, ctx, pool.StdlibDB, outboxID)
	require.Equal(t, "sent", status)
	require.Equal(t, int32(0), attempts)
	require.False(t, nextAttemptAt.Valid, "next_attempt_at should remain NULL after successful send")
	require.True(t, providerMessage.Valid)
	require.Equal(t, "", providerMessage.String)
}

// TestWorkerIntegration_TransientFailureRetries verifies that when the sender
// fails, the outbox row stays 'pending' with an incremented attempt count and a
// future next_attempt_at for retry.
func TestWorkerIntegration_TransientFailureRetries(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()
	pool := setupOutboxTestDB(t)
	defer pool.Close()

	queries := storegen.New(pool.StdlibDB)
	st := store.New(queries, pool)
	cfg := &config.Config{EmailHMACKey: hmacKey}

	email := "integration_outbox_retry@example.com"
	code := "654321"
	outboxID := createOutboxRow(t, ctx, st, email, code)

	sender := &integrationMockSender{}
	sender.On("SendCode", ctx, email, code).Return(errors.New("brevo temporarily unavailable")).Once()

	w := New(st, sender, cfg, logger.Default())
	w.processOnce(ctx)

	sender.AssertExpectations(t)

	status, attempts, nextAttemptAt, _ := getOutboxStatus(t, ctx, pool.StdlibDB, outboxID)
	require.Equal(t, "pending", status, "row should remain pending after a transient failure")
	require.Equal(t, int32(1), attempts, "attempts should be incremented")
	require.True(t, nextAttemptAt.Valid, "next_attempt_at should be set for retry")
	require.True(t, nextAttemptAt.Time.After(time.Now()), "next_attempt_at should be in the future")
}

// TestWorkerIntegration_NoPendingRowsIsNoop verifies that calling processOnce
// with no pending outbox rows does not error and does not invoke the sender.
func TestWorkerIntegration_NoPendingRowsIsNoop(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()
	pool := setupOutboxTestDB(t)
	defer pool.Close()

	queries := storegen.New(pool.StdlibDB)
	st := store.New(queries, pool)
	cfg := &config.Config{EmailHMACKey: hmacKey}
	sender := &integrationMockSender{}

	w := New(st, sender, cfg, logger.Default())

	// No rows exist, so processOnce should be a no-op with no sender calls.
	w.processOnce(ctx)

	require.Equal(t, 0, sender.callCount, "sender should not be called when there are no pending rows")
}
