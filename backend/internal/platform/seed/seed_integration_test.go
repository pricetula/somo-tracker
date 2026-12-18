//go:build integration

package seed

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

	"somotracker/internal/platform/db"
	"somotracker/internal/platform/logger"
)

// TestSeedRun_CreatesAllGlobalTables verifies seed.Run() populates all 8
// global/reference tables against a real PostgreSQL 18 database and is
// idempotent (safe to re-run).
func TestSeedRun_CreatesAllGlobalTables(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping seed integration test in short mode")
	}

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
	require.NoError(t, err, "failed to get PostgreSQL connection string")

	pool, err := db.New(ctx, pgDSN)
	require.NoError(t, err, "failed to connect to test database")
	defer pool.Close()

	// Apply all migrations first (needed for FK constraints).
	require.NoError(t, applyAllMigrations(ctx, pool.StdlibDB))

	// First seed run should succeed and populate tables.
	require.NoError(t, Run(ctx, pool.StdlibDB, testLogger(t)))

	// Verify all 8 global tables have data.
	verifyTableCount(t, ctx, pool.StdlibDB, "countries", 1)
	verifyTableCount(t, ctx, pool.StdlibDB, "education_systems", 1)
	verifyTableCount(t, ctx, pool.StdlibDB, "education_levels", 5)
	verifyTableCount(t, ctx, pool.StdlibDB, "grading_scales", 1)
	verifyTableCount(t, ctx, pool.StdlibDB, "grading_bands", 5)
	verifyTableCount(t, ctx, pool.StdlibDB, "subjects", 143)
	verifyTableCount(t, ctx, pool.StdlibDB, "topics", 320)
	verifyTableCount(t, ctx, pool.StdlibDB, "sub_topics", 371)

	// Second seed run should be idempotent (no duplicates).
	require.NoError(t, Run(ctx, pool.StdlibDB, testLogger(t)))

	verifyTableCount(t, ctx, pool.StdlibDB, "countries", 1)
	verifyTableCount(t, ctx, pool.StdlibDB, "education_systems", 1)
	verifyTableCount(t, ctx, pool.StdlibDB, "education_levels", 5)
	verifyTableCount(t, ctx, pool.StdlibDB, "grading_scales", 1)
	verifyTableCount(t, ctx, pool.StdlibDB, "grading_bands", 5)
	verifyTableCount(t, ctx, pool.StdlibDB, "subjects", 143)
	verifyTableCount(t, ctx, pool.StdlibDB, "topics", 320)
	verifyTableCount(t, ctx, pool.StdlibDB, "sub_topics", 371)
}

// TestSeedRun_ForeignKeyIntegrity verifies FK constraints are satisfied
// after seeding (e.g. subjects reference valid education levels).
func TestSeedRun_ForeignKeyIntegrity(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping seed integration test in short mode")
	}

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
	require.NoError(t, err, "failed to get PostgreSQL connection string")

	pool, err := db.New(ctx, pgDSN)
	require.NoError(t, err, "failed to connect to test database")
	defer pool.Close()

	require.NoError(t, applyAllMigrations(ctx, pool.StdlibDB))
	require.NoError(t, Run(ctx, pool.StdlibDB, testLogger(t)))

	// Every subject must reference a valid education_system and education_level.
	var orphanSubjects int
	require.NoError(t, pool.StdlibDB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM subjects s
		LEFT JOIN education_systems es ON es.id = s.education_system_id
		LEFT JOIN education_levels el ON el.id = s.education_level_id
		WHERE es.id IS NULL OR el.id IS NULL`).Scan(&orphanSubjects))
	require.Equal(t, 0, orphanSubjects, "found subjects with dangling FK references")

	// Every topic must reference a valid subject.
	var orphanTopics int
	require.NoError(t, pool.StdlibDB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM topics t
		LEFT JOIN subjects s ON s.id = t.subject_id
		WHERE s.id IS NULL`).Scan(&orphanTopics))
	require.Equal(t, 0, orphanTopics, "found topics with dangling FK references")

	// Every sub_topic must reference a valid topic.
	var orphanSubTopics int
	require.NoError(t, pool.StdlibDB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM sub_topics st
		LEFT JOIN topics t ON t.id = st.topic_id
		WHERE t.id IS NULL`).Scan(&orphanSubTopics))
	require.Equal(t, 0, orphanSubTopics, "found sub-topics with dangling FK references")

	// Every grading_band must reference a valid grading_scale.
	var orphanBands int
	require.NoError(t, pool.StdlibDB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM grading_bands gb
		LEFT JOIN grading_scales gs ON gs.id = gb.grading_scale_id
		WHERE gs.id IS NULL`).Scan(&orphanBands))
	require.Equal(t, 0, orphanBands, "found grading bands with dangling FK references")
}

// applyAllMigrations runs all "Up" portions of migration files in order.
func applyAllMigrations(ctx context.Context, stdlibDB *sql.DB) error {
	migrationsDir := migrationsDir()
	entries, err := os.ReadDir(migrationsDir)
	if err != nil {
		return err
	}

	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)

	for _, name := range files {
		path := filepath.Join(migrationsDir, name)
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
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
		if _, err := stdlibDB.ExecContext(ctx, sqlContent); err != nil {
			return err
		}
	}
	return nil
}

// migrationsDir resolves the backend/migrations directory from the test file's
// location, falling back to "./migrations" only if resolution fails.
func migrationsDir() string {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		return "./migrations"
	}
	dir := filepath.Dir(filename)
	// backend/internal/platform/seed -> backend/migrations
	candidate := filepath.Join(dir, "..", "..", "..", "migrations")
	if info, err := os.Stat(candidate); err == nil && info.IsDir() {
		return candidate
	}
	return "./migrations"
}

func verifyTableCount(t *testing.T, ctx context.Context, stdlibDB *sql.DB, table string, expected int) {
	t.Helper()
	var count int
	require.NoError(t, stdlibDB.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM "+table).Scan(&count))
	require.Equal(t, expected, count, "expected table %s to have %d rows, got %d", table, expected, count)
}

// testLogger returns a logger.Logger suitable for integration tests.
func testLogger(t *testing.T) *logger.Logger {
	t.Helper()
	return logger.New("info")
}
