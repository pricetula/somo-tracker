//go:build integration

package session_cleanup

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	storegen "somotracker/internal/auth/store/gen"
	"somotracker/internal/auth/store"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/db"
	"somotracker/internal/platform/logger"
)

// migrationDir resolves backend/migrations relative to this test file.
func migrationDir() string {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		return "./migrations"
	}
	dir := filepath.Dir(filename)
	// backend/internal/platform/session_cleanup -> backend/migrations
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

// setupSessionCleanupIntegrationTest starts PostgreSQL 18, applies migrations,
// and returns a DB pool and store.
func setupSessionCleanupIntegrationTest(t *testing.T) (context.Context, *db.Pool, store.StoreInterface) {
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

	queries := storegen.New(pool.StdlibDB)
	s := store.New(queries, pool)

	return ctx, pool, s
}

// insertTestSession inserts a session row directly for testing cleanup.
func insertTestSession(ctx context.Context, t *testing.T, pool *db.Pool, tokenHash []byte, userID uuid.UUID, orgID uuid.UUID, sessionType string, expiresAt time.Time, revokedAt *time.Time) {
	t.Helper()
	query := `INSERT INTO sessions (token_hash, user_id, organization_id, active_school_id, session_type, created_at, expires_at, revoked_at, revocation_reason)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
	_, err := pool.StdlibDB.ExecContext(ctx, query,
		tokenHash, userID, orgID, nil, sessionType, time.Now(), expiresAt,
		revokedAt, nil,
	)
	require.NoError(t, err, "insert test session")
}

// TestSessionCleanup_DeletesExpiredSessions verifies that expired sessions
// (expires_at < NOW()) are deleted by CleanupExpiredSessions.
func TestSessionCleanup_DeletesExpiredSessions(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx, pool, s := setupSessionCleanupIntegrationTest(t)

	// Create an org and user for the sessions
	org, err := s.CreateOrganization(ctx, "Cleanup Test Org")
	require.NoError(t, err)
	user, err := s.CreateUser(ctx, org.ID, "cleanup@example.com", "cleanup@example.com", "")
	require.NoError(t, err)

	// Insert an expired session (expires 1 hour ago)
	expiredAt := time.Now().Add(-time.Hour)
	insertTestSession(ctx, t, pool, []byte("expired-token-1"), user.ID, org.ID, "full", expiredAt, nil)

	// Insert a revoked session (not expired but revoked)
	revokedAt := time.Now()
	insertTestSession(ctx, t, pool, []byte("revoked-token-1"), user.ID, org.ID, "full", time.Now().Add(time.Hour), &revokedAt)

	// Insert an active session (should NOT be deleted)
	activeAt := time.Now().Add(time.Hour)
	insertTestSession(ctx, t, pool, []byte("active-token-1"), user.ID, org.ID, "full", activeAt, nil)

	// Insert another expired session
	insertTestSession(ctx, t, pool, []byte("expired-token-2"), user.ID, org.ID, "temporary", time.Now().Add(-time.Minute), nil)

	// Run cleanup
	deleted, err := s.CleanupExpiredSessions(ctx)
	require.NoError(t, err)
	require.Equal(t, int64(3), deleted, "should delete 3 sessions (2 expired + 1 revoked)")

	// Verify the active session still exists
	var count int
	err = pool.StdlibDB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM sessions WHERE token_hash = $1`,
		[]byte("active-token-1"),
	).Scan(&count)
	require.NoError(t, err)
	require.Equal(t, 1, count, "active session should not be deleted")

	// Verify expired sessions are deleted
	err = pool.StdlibDB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM sessions WHERE token_hash = $1`,
		[]byte("expired-token-1"),
	).Scan(&count)
	require.NoError(t, err)
	require.Equal(t, 0, count, "expired session should be deleted")

	err = pool.StdlibDB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM sessions WHERE token_hash = $1`,
		[]byte("expired-token-2"),
	).Scan(&count)
	require.NoError(t, err)
	require.Equal(t, 0, count, "expired session should be deleted")

	// Verify revoked session is deleted
	err = pool.StdlibDB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM sessions WHERE token_hash = $1`,
		[]byte("revoked-token-1"),
	).Scan(&count)
	require.NoError(t, err)
	require.Equal(t, 0, count, "revoked session should be deleted")
}

// TestSessionCleanup_DeletesNothingWhenAllActive verifies that no sessions
// are deleted when all sessions are active (not expired, not revoked).
func TestSessionCleanup_DeletesNothingWhenAllActive(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx, pool, s := setupSessionCleanupIntegrationTest(t)

	// Create an org and user
	org, err := s.CreateOrganization(ctx, "Cleanup Active Org")
	require.NoError(t, err)
	user, err := s.CreateUser(ctx, org.ID, "active@example.com", "active@example.com", "")
	require.NoError(t, err)

	// Insert two active sessions
	activeAt1 := time.Now().Add(time.Hour)
	activeAt2 := time.Now().Add(2 * time.Hour)
	insertTestSession(ctx, t, pool, []byte("active-token-1"), user.ID, org.ID, "full", activeAt1, nil)
	insertTestSession(ctx, t, pool, []byte("active-token-2"), user.ID, org.ID, "temporary", activeAt2, nil)

	// Run cleanup
	deleted, err := s.CleanupExpiredSessions(ctx)
	require.NoError(t, err)
	require.Equal(t, int64(0), deleted, "should delete 0 sessions when all are active")

	// Verify both sessions still exist
	var count int
	err = pool.StdlibDB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM sessions WHERE token_hash IN ($1, $2)`,
		[]byte("active-token-1"), []byte("active-token-2"),
	).Scan(&count)
	require.NoError(t, err)
	require.Equal(t, 2, count, "both active sessions should remain")
}

// TestSessionCleanup_Worker verifies the session cleanup worker processes
// expired sessions end-to-end.
func TestSessionCleanup_Worker(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx, pool, s := setupSessionCleanupIntegrationTest(t)

	// Create an org and user with an expired session
	org, err := s.CreateOrganization(ctx, "Worker Test Org")
	require.NoError(t, err)
	user, err := s.CreateUser(ctx, org.ID, "worker@example.com", "worker@example.com", "")
	require.NoError(t, err)

	expiredAt := time.Now().Add(-time.Hour)
	insertTestSession(ctx, t, pool, []byte("worker-expired-token"), user.ID, org.ID, "full", expiredAt, nil)

	// Create the worker and run one iteration
	cfg := &config.Config{
		AppEnv:   "development",
		LogLevel: "debug",
	}
	w := New(s, cfg, logger.Default())

	w.processOnce(ctx)

	// Verify the session is cleaned up
	var count int
	err = pool.StdlibDB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM sessions WHERE token_hash = $1`,
		[]byte("worker-expired-token"),
	).Scan(&count)
	require.NoError(t, err)
	require.Equal(t, 0, count, "expired session should be cleaned up by worker")
}
