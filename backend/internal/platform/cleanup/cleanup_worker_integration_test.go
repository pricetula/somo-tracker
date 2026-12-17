//go:build integration

package cleanup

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

	"somotracker/internal/auth/store"
	storegen "somotracker/internal/auth/store/gen"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/db"
	"somotracker/internal/platform/logger"
	schoolsStore "somotracker/internal/schools/store"
	schoolsStoreGen "somotracker/internal/schools/store/gen"
)

// migrationDir resolves backend/migrations relative to this test file.
func migrationDir() string {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		return "./migrations"
	}
	dir := filepath.Dir(filename)
	// backend/internal/platform/cleanup -> backend/migrations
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

// setupCleanupIntegrationTest starts PostgreSQL 18, applies migrations, and
// returns a DB pool and store.
func setupCleanupIntegrationTest(t *testing.T) (context.Context, *db.Pool, store.StoreInterface, schoolsStore.StoreInterface) {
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

	schoolsQueries := schoolsStoreGen.New(pool.StdlibDB)
	schools := schoolsStore.New(schoolsQueries, pool)

	return ctx, pool, s, schools
}

// TestCleanup_FindExpiredTempSessions verifies that FindExpiredTempSessions
// returns JIT-provisioned orgs with expired temp sessions and no user_school
// membership.
func TestCleanup_FindExpiredTempSessions(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx, _, s, schools := setupCleanupIntegrationTest(t)

	// Create an org with JIT-style name
	org, err := s.CreateOrganization(ctx, "org-abandoned1234")
	require.NoError(t, err)

	// Create a user
	user, err := s.CreateUser(ctx, org.ID, "abandoned@example.com", "abandoned@example.com", "")
	require.NoError(t, err)

	// Create a school (no user_school membership - this is the abandoned state)
	school, err := schools.CreateSchool(ctx, org.ID, "School", uuid.NullUUID{}, uuid.NullUUID{})
	require.NoError(t, err)

	// Create an expired temporary session
	expiredAt := time.Now().Add(-time.Hour) // expired 1 hour ago
	_, err = s.CreateSession(ctx, []byte("expired-token-hash"), user.ID, org.ID, uuid.NullUUID{UUID: school.ID, Valid: true}, "temporary", expiredAt)
	require.NoError(t, err)

	// Also create a valid (non-expired) temp session that should NOT be returned
	validAt := time.Now().Add(time.Hour) // expires in 1 hour
	_, err = s.CreateSession(ctx, []byte("valid-token-hash"), user.ID, org.ID, uuid.NullUUID{UUID: school.ID, Valid: true}, "temporary", validAt)
	require.NoError(t, err)

	// Find expired temp sessions
	items, err := s.FindExpiredTempSessions(ctx)
	require.NoError(t, err)
	require.Len(t, items, 1, "should find exactly one expired temp session")
	require.Equal(t, org.ID, items[0].OrgID)
	require.Equal(t, user.ID, items[0].UserID)
	require.Equal(t, school.ID, items[0].SchoolID)
	require.Equal(t, "School", items[0].SchoolName)
}

// TestCleanup_CleanupAbandonedOrg verifies that CleanupAbandonedOrg removes
// all data for an abandoned org in the correct order.
func TestCleanup_CleanupAbandonedOrg(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx, pool, s, schools := setupCleanupIntegrationTest(t)

	// Create an org with JIT-style name
	org, err := s.CreateOrganization(ctx, "org-cleanup-test")
	require.NoError(t, err)

	// Create a user
	user, err := s.CreateUser(ctx, org.ID, "cleanup@example.com", "cleanup@example.com", "")
	require.NoError(t, err)

	// Create a school
	school, err := schools.CreateSchool(ctx, org.ID, "School", uuid.NullUUID{}, uuid.NullUUID{})
	require.NoError(t, err)

	// Create a temp session
	expiredAt := time.Now().Add(-time.Hour)
	_, err = s.CreateSession(ctx, []byte("token-hash"), user.ID, org.ID, uuid.NullUUID{UUID: school.ID, Valid: true}, "temporary", expiredAt)
	require.NoError(t, err)

	// Verify data exists before cleanup
	var orgCount int
	err = pool.StdlibDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM organizations WHERE id = $1`, org.ID).Scan(&orgCount)
	require.NoError(t, err)
	require.Equal(t, 1, orgCount)

	var userCount int
	err = pool.StdlibDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE id = $1`, user.ID).Scan(&userCount)
	require.NoError(t, err)
	require.Equal(t, 1, userCount)

	// Clean up the abandoned org
	err = s.CleanupAbandonedOrg(ctx, org.ID)
	require.NoError(t, err)

	// Verify all data is deleted
	err = pool.StdlibDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM organizations WHERE id = $1`, org.ID).Scan(&orgCount)
	require.NoError(t, err)
	require.Equal(t, 0, orgCount, "organization should be deleted")

	err = pool.StdlibDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE id = $1`, user.ID).Scan(&userCount)
	require.NoError(t, err)
	require.Equal(t, 0, userCount, "user should be deleted")

	var schoolCount int
	err = pool.StdlibDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM schools WHERE id = $1`, school.ID).Scan(&schoolCount)
	require.NoError(t, err)
	require.Equal(t, 0, schoolCount, "school should be deleted")

	var sessionCount int
	err = pool.StdlibDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM sessions WHERE organization_id = $1`, org.ID).Scan(&sessionCount)
	require.NoError(t, err)
	require.Equal(t, 0, sessionCount, "sessions should be deleted")

	var membershipCount int
	err = pool.StdlibDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM user_schools WHERE organization_id = $1`, org.ID).Scan(&membershipCount)
	require.NoError(t, err)
	require.Equal(t, 0, membershipCount, "user-school memberships should be deleted")
}

// TestCleanup_WorkerIntegration verifies the cleanup worker processes expired
// temp sessions end-to-end.
func TestCleanup_WorkerIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx, pool, s, schools := setupCleanupIntegrationTest(t)

	// Create an org with JIT-style name and expired temp session
	org, err := s.CreateOrganization(ctx, "org-worker-test")
	require.NoError(t, err)

	user, err := s.CreateUser(ctx, org.ID, "worker@example.com", "worker@example.com", "")
	require.NoError(t, err)

	school, err := schools.CreateSchool(ctx, org.ID, "School", uuid.NullUUID{}, uuid.NullUUID{})
	require.NoError(t, err)

	expiredAt := time.Now().Add(-time.Hour)
	_, err = s.CreateSession(ctx, []byte("worker-token-hash"), user.ID, org.ID, uuid.NullUUID{UUID: school.ID, Valid: true}, "temporary", expiredAt)
	require.NoError(t, err)

	// Create the worker and run one iteration
	cfg := &config.Config{
		AppEnv:   "development",
		LogLevel: "debug",
	}
	w := New(s, cfg, logger.Default())

	// Process once synchronously by calling processOnce directly
	w.processOnce(ctx)

	// Verify the org is cleaned up
	var orgCount int
	err = pool.StdlibDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM organizations WHERE id = $1`, org.ID).Scan(&orgCount)
	require.NoError(t, err)
	require.Equal(t, 0, orgCount, "organization should be cleaned up by worker")

	var userCount int
	err = pool.StdlibDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE id = $1`, user.ID).Scan(&userCount)
	require.NoError(t, err)
	require.Equal(t, 0, userCount, "user should be cleaned up by worker")

	var schoolCount int
	err = pool.StdlibDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM schools WHERE id = $1`, school.ID).Scan(&schoolCount)
	require.NoError(t, err)
	require.Equal(t, 0, schoolCount, "school should be cleaned up by worker")
}
