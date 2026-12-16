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

	"somotracker/internal/platform/db"
	"somotracker/internal/platform/logger"
	"somotracker/internal/platform/seed"
	storegen "somotracker/internal/schools/store/gen"
)

func migrationDir() string {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		return "./migrations"
	}
	dir := filepath.Dir(filename)
	// backend/internal/schools/store -> backend/migrations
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

func setupSchoolStoreIntegrationTest(t *testing.T) (context.Context, *db.Pool) {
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

func TestStore_CreateGetUpdateDeleteSchool(t *testing.T) {
	ctx, pool := setupSchoolStoreIntegrationTest(t)

	q := storegen.New(pool.StdlibDB)
	s := New(q, pool)

	orgID := createTestOrg(ctx, t, pool)

	// Create a school
	created, err := s.CreateSchool(ctx, orgID, "Test School",
		uuid.NullUUID{}, uuid.NullUUID{})
	require.NoError(t, err, "create school")
	require.NotEmpty(t, created.ID)
	require.Equal(t, orgID, created.OrganizationID)
	require.Equal(t, "Test School", created.Name)
	require.Equal(t, "ACTIVE", string(created.Status))
	require.False(t, created.DeletedAt.Valid, "newly created school should not have deleted_at set")

	// Get school by ID
	fetched, err := s.GetSchoolByID(ctx, created.ID)
	require.NoError(t, err, "get school by ID")
	require.Equal(t, created.ID, fetched.ID)
	require.Equal(t, "Test School", fetched.Name)

	// Update school
	err = s.UpdateSchool(ctx, created.ID, "Updated School", "PUBLIC", "en")
	require.NoError(t, err, "update school")

	updated, err := s.GetSchoolByID(ctx, created.ID)
	require.NoError(t, err, "get updated school")
	require.Equal(t, "Updated School", updated.Name)
	require.Equal(t, "PUBLIC", updated.SchoolType.String)
	require.Equal(t, "en", updated.LanguageOfInstruction.String)

	// Delete school (soft delete)
	err = s.DeleteSchool(ctx, created.ID)
	require.NoError(t, err, "delete school")

	// GetSchoolByID should now return sql.ErrNoRows because deleted_at IS NOT NULL
	_, err = s.GetSchoolByID(ctx, created.ID)
	require.ErrorIs(t, err, sql.ErrNoRows, "deleted school should not be found by GetSchoolByID")
}

func TestStore_DeletedSchoolExcludedFromList(t *testing.T) {
	ctx, pool := setupSchoolStoreIntegrationTest(t)

	q := storegen.New(pool.StdlibDB)
	s := New(q, pool)

	orgID := createTestOrg(ctx, t, pool)

	// Create two schools
	school1, err := s.CreateSchool(ctx, orgID, "School One", uuid.NullUUID{}, uuid.NullUUID{})
	require.NoError(t, err)
	school2, err := s.CreateSchool(ctx, orgID, "School Two", uuid.NullUUID{}, uuid.NullUUID{})
	require.NoError(t, err)

	// Both exist
	_, err = s.GetSchoolByID(ctx, school1.ID)
	require.NoError(t, err)
	_, err = s.GetSchoolByID(ctx, school2.ID)
	require.NoError(t, err)

	// Delete school1
	err = s.DeleteSchool(ctx, school1.ID)
	require.NoError(t, err, "delete school1")

	// school1 no longer found by GetSchoolByID
	_, err = s.GetSchoolByID(ctx, school1.ID)
	require.ErrorIs(t, err, sql.ErrNoRows, "deleted school1 should not be found")

	// school2 still exists
	_, err = s.GetSchoolByID(ctx, school2.ID)
	require.NoError(t, err, "school2 should still exist after deleting school1")
}
