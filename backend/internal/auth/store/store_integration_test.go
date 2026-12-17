//go:build integration

package store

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
	"somotracker/internal/platform/db"
	"somotracker/internal/platform/logger"
	"somotracker/internal/platform/seed"
)

func migrationDir() string {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		return "./migrations"
	}
	dir := filepath.Dir(filename)
	// backend/internal/auth/store -> backend/migrations
	candidate := filepath.Join(dir, "..", "..", "..", "migrations")
	if info, err := os.Stat(candidate); err == nil && info.IsDir() {
		return candidate
	}
	return "./migrations"
}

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

func setupAuthStoreIntegrationTest(t *testing.T) (context.Context, *db.Pool) {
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

func createTestOrg(ctx context.Context, t *testing.T, pool *db.Pool) uuid.UUID {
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

func TestStore_GetUserByID_NormalizedEmailColumn(t *testing.T) {
	ctx, pool := setupAuthStoreIntegrationTest(t)

	q := storegen.New(pool.StdlibDB)
	s := New(q, pool)

	orgID := createTestOrg(ctx, t, pool)

	// Create a user
	user, err := s.CreateUser(ctx, orgID, "test@example.com", "test@example.com", "Test User")
	require.NoError(t, err, "create user")

	// Get user by ID - this previously failed with
	// "column email_normalized does not exist" because the query
	// referenced email_normalized instead of normalized_email on users table
	fetched, err := s.GetUserByID(ctx, user.ID)
	require.NoError(t, err, "get user by ID")
	require.Equal(t, user.ID, fetched.ID)
	require.Equal(t, orgID, fetched.OrganizationID)
	require.Equal(t, "test@example.com", fetched.Email)
}

func TestStore_CreateGetUpdateOrganization(t *testing.T) {
	ctx, pool := setupAuthStoreIntegrationTest(t)

	q := storegen.New(pool.StdlibDB)
	s := New(q, pool)

	// Create organization
	org, err := s.CreateOrganization(ctx, "Test Org")
	require.NoError(t, err, "create organization")
	require.NotEmpty(t, org.ID)
	require.Equal(t, "Test Org", org.Name)

	// Get organization by ID
	fetched, err := s.GetOrganizationByID(ctx, org.ID)
	require.NoError(t, err, "get organization by ID")
	require.Equal(t, org.ID, fetched.ID)
	require.Equal(t, "Test Org", fetched.Name)

	// Update organization
	err = s.UpdateOrganization(ctx, org.ID, "Updated Org")
	require.NoError(t, err, "update organization")

	updated, err := s.GetOrganizationByID(ctx, org.ID)
	require.NoError(t, err, "get updated organization")
	require.Equal(t, "Updated Org", updated.Name)
}

func TestStore_CreateUserAndSchoolsByUser(t *testing.T) {
	ctx, pool := setupAuthStoreIntegrationTest(t)

	q := storegen.New(pool.StdlibDB)
	s := New(q, pool)

	orgID := createTestOrg(ctx, t, pool)

	// Create a user
	user, err := s.CreateUser(ctx, orgID, "user@example.com", "user@example.com", "Test User")
	require.NoError(t, err, "create user")

	// Get schools by user (should be empty since no school memberships yet)
	schools, err := s.GetSchoolsByUser(ctx, user.ID)
	require.NoError(t, err, "get schools by user")
	require.Empty(t, schools, "no school memberships yet")
}
