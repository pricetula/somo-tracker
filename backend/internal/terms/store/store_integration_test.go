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

	storegen "somotracker/internal/terms/store/gen"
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
	// backend/internal/terms/store -> backend/migrations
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

func setupTermsStoreIntegrationTest(t *testing.T) (context.Context, *db.Pool, uuid.UUID, uuid.UUID) {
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

	// Create an organization and school for terms testing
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

	return ctx, pool, orgID, schoolID
}

func TestStore_CreateListUpdateAcademicTerm(t *testing.T) {
	ctx, pool, _, schoolID := setupTermsStoreIntegrationTest(t)

	q := storegen.New(pool.StdlibDB)
	s := New(q)

	// Insert an academic year directly (terms store doesn't have UpsertAcademicYear)
	now := time.Now()
	var yearID uuid.UUID
	err := pool.StdlibDB.QueryRowContext(ctx,
		`INSERT INTO academic_years (school_id, year_label, start_date, end_date, is_active)
		 VALUES ($1, '2024-2025', $2, $3, $4)
		 RETURNING id`,
		schoolID, now, now.AddDate(1, 0, 0), true,
	).Scan(&yearID)
	require.NoError(t, err, "insert academic year")

	// Create a term
	term, err := s.CreateAcademicTerm(ctx, schoolID, yearID, "Term 1", now, now.AddDate(0, 3, 0), 1, true, false)
	require.NoError(t, err, "create academic term")
	require.NotEmpty(t, term.ID)
	require.Equal(t, "Term 1", term.TermName)

	// List terms for the school and year
	terms, err := s.ListAcademicTerms(ctx, schoolID, yearID, 10, 0)
	require.NoError(t, err, "list academic terms")
	require.Len(t, terms, 1, "should have one term")
	require.Equal(t, term.ID, terms[0].ID)

	// Update the term
	err = s.UpdateAcademicTerm(ctx, term.ID, schoolID, yearID, "Term 1 Updated", now, now.AddDate(0, 3, 0), 1, true, false)
	require.NoError(t, err, "update academic term")

	// Get the academic year by ID
	year, err := s.GetAcademicYearByID(ctx, yearID)
	require.NoError(t, err, "get academic year by ID")
	require.Equal(t, yearID, year.ID)
}
