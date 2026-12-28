// Package testdb provides shared helpers for store integration tests.
//
// It spins up a real PostgreSQL 18 container via testcontainers, runs all
// migrations, and seeds reference data. Every store integration test should
// use this helper instead of duplicating the container setup boilerplate.
package testdb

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

	"somotracker/internal/platform/db"
	"somotracker/internal/platform/logger"
	"somotracker/internal/platform/seed"
)

// migrationDir returns the absolute path to the backend migrations directory.
func migrationDir() string {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		return "./migrations"
	}
	dir := filepath.Dir(filename)
	// backend/internal/platform/testdb -> backend/migrations
	candidate := filepath.Join(dir, "..", "..", "..", "migrations")
	if info, err := os.Stat(candidate); err == nil && info.IsDir() {
		return candidate
	}
	return "./migrations"
}

// runMigrations applies all SQL migrations (up portions only) to the given DB.
func runMigrations(ctx context.Context, t *testing.T, stdlibDB *sql.DB) {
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
}

// SetupIntegrationTest starts a PostgreSQL 18 container via testcontainers,
// runs all migrations, seeds reference data, and returns a context + db.Pool.
// The container is terminated and the pool closed when the test cleanup runs.
func SetupIntegrationTest(t *testing.T) (context.Context, *db.Pool) {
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

	runMigrations(ctx, t, pool.StdlibDB)
	require.NoError(t, seed.Run(ctx, pool.StdlibDB, logger.Default()), "failed to seed reference data")

	return ctx, pool
}

// CreateTestOrg inserts a test organization and returns its UUID.
func CreateTestOrg(ctx context.Context, t *testing.T, pool *db.Pool) uuid.UUID {
	t.Helper()
	var orgID uuid.UUID
	err := pool.StdlibDB.QueryRowContext(ctx,
		`INSERT INTO organizations (name, status)
		 VALUES ($1, 'ACTIVE')
		 RETURNING id`, "test-org",
	).Scan(&orgID)
	require.NoError(t, err, "create test organization")
	return orgID
}

// CreateTestUser inserts a test user in the given org and returns its UUID.
func CreateTestUser(ctx context.Context, t *testing.T, pool *db.Pool, orgID uuid.UUID, email, name string) uuid.UUID {
	t.Helper()
	var userID uuid.UUID
	err := pool.StdlibDB.QueryRowContext(ctx,
		`INSERT INTO users (email, normalized_email, name, status, organization_id)
		 VALUES ($1, $1, $2, 'ACTIVE', $3)
		 RETURNING id`, email, name, orgID,
	).Scan(&userID)
	require.NoError(t, err, "create test user")
	return userID
}

// CreateTestSchool inserts a test school in the given org and returns its UUID.
func CreateTestSchool(ctx context.Context, t *testing.T, pool *db.Pool, orgID uuid.UUID, name string) uuid.UUID {
	t.Helper()
	var schoolID uuid.UUID
	err := pool.StdlibDB.QueryRowContext(ctx,
		`INSERT INTO schools (name, organization_id, status, country_id, education_system_id)
		 VALUES ($1, $2, 'ACTIVE', NULL, NULL)
		 RETURNING id`, name, orgID,
	).Scan(&schoolID)
	require.NoError(t, err, "create test school")
	return schoolID
}

// CreateTestUserSchool creates a user-school membership and returns its UUID.
func CreateTestUserSchool(ctx context.Context, t *testing.T, pool *db.Pool, orgID, userID, schoolID, role string) string {
	t.Helper()
	var usID string
	err := pool.StdlibDB.QueryRowContext(ctx,
		`INSERT INTO user_schools (organization_id, user_id, school_id, role, status, revoked_at)
		 VALUES ($1, $2, $3, $4, 'ACTIVE', NULL)
		 RETURNING id`, orgID, userID, schoolID, role,
	).Scan(&usID)
	require.NoError(t, err, "create test user school")
	return usID
}
