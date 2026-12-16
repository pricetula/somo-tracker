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

	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	storegen "somotracker/internal/systems/store/gen"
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
	// backend/internal/systems/store -> backend/migrations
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

func setupSystemsStoreIntegrationTest(t *testing.T) (context.Context, *db.Pool) {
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

func TestStore_ListEducationSystems(t *testing.T) {
	ctx, pool := setupSystemsStoreIntegrationTest(t)

	q := storegen.New(pool.StdlibDB)
	s := New(q)

	// List education systems (should have seeded data)
	systems, err := s.ListEducationSystems(ctx, 10, 0)
	require.NoError(t, err, "list education systems")
	require.NotEmpty(t, systems, "should have seeded education systems")

	// Get a system by ID
	first := systems[0]
	fetched, err := s.GetEducationSystem(ctx, first.ID)
	require.NoError(t, err, "get education system by ID")
	require.Equal(t, first.ID, fetched.ID)

	// List levels for the system
	levels, err := s.ListEducationSystemLevels(ctx, first.ID)
	require.NoError(t, err, "list education system levels")

	// List subjects for the system
	subjects, err := s.ListEducationSystemSubjects(ctx, first.ID)
	require.NoError(t, err, "list education system subjects")

	// List grading bands by scale
	if len(systems) > 0 {
		scale, err := s.GetEducationSystemDefaultGradingScale(ctx, first.ID)
		if err == nil {
			bands, err := s.ListGradingBandsByScale(ctx, scale.ID)
			require.NoError(t, err, "list grading bands by scale")
			_ = bands
		}
	}
	_ = levels
	_ = subjects
}
