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

	storegen "somotracker/internal/years/store/gen"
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
	// backend/internal/years/store -> backend/migrations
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

func setupYearsStoreIntegrationTest(t *testing.T) (context.Context, *db.Pool, uuid.UUID) {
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

	// Create an organization and school for years testing
	var orgID uuid.UUID
	err = pool.StdlibDB.QueryRowContext(ctx,
		`INSERT INTO organizations (name, status)
		 VALUES ($1, 'ACTIVE')
		 RETURNING id`, "test-org",
	).Scan(&orgID)
	require.NoError(t, err, "create test organization")

	var schoolID uuid.UUID
	err = pool.StdlibDB.QueryRowContext(ctx,
		`INSERT INTO schools (organization_id, name, status)
		 VALUES ($1, 'Test School', 'ACTIVE')
		 RETURNING id`, orgID,
	).Scan(&schoolID)
	require.NoError(t, err, "create test school")

	return ctx, pool, schoolID
}

func TestStore_CreateListUpdateAcademicYear(t *testing.T) {
	ctx, pool, schoolID := setupYearsStoreIntegrationTest(t)

	q := storegen.New(pool.StdlibDB)
	s := New(q)

	now := time.Now()

	// Create an academic year
	year, err := s.CreateAcademicYear(ctx, schoolID, "2024-2025", now, now.AddDate(1, 0, 0), true, false)
	require.NoError(t, err, "create academic year")
	require.NotEmpty(t, year.ID)
	require.Equal(t, "2024-2025", year.YearLabel)

	// List academic years for the school
	years, err := s.ListAcademicYearsPage(ctx, schoolID, 10, 0)
	require.NoError(t, err, "list academic years")
	require.Len(t, years, 1, "should have one year")
	require.Equal(t, year.ID, years[0].ID)

	// Get academic year by ID
	fetched, err := s.GetAcademicYearByID(ctx, year.ID)
	require.NoError(t, err, "get academic year by ID")
	require.Equal(t, year.ID, fetched.ID)

	// Update the academic year
	err = s.UpdateAcademicYear(ctx, year.ID, schoolID, "2024-2025 Updated", now, now.AddDate(1, 0, 0), true, false)
	require.NoError(t, err, "update academic year")

	updated, err := s.GetAcademicYearByID(ctx, year.ID)
	require.NoError(t, err, "get updated academic year")
	require.Equal(t, "2024-2025 Updated", updated.YearLabel)

	// Upsert an academic year
	upserted, err := s.UpsertAcademicYear(ctx, schoolID, "2025-2026", now.AddDate(1, 0, 0), now.AddDate(2, 0, 0), false, false)
	require.NoError(t, err, "upsert academic year")
	require.NotEmpty(t, upserted.ID)
	require.Equal(t, "2025-2026", upserted.YearLabel)
}
