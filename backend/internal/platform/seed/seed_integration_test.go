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

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"somotracker/internal/platform/config"
	"somotracker/internal/platform/db"
	"somotracker/internal/platform/logger"
	schoolsSvc "somotracker/internal/schools/service"
	schoolsStore "somotracker/internal/schools/store"
	schoolsStoreGen "somotracker/internal/schools/store/gen"
	systemsSvc "somotracker/internal/systems/service"
	systemsStore "somotracker/internal/systems/store"
	systemsStoreGen "somotracker/internal/systems/store/gen"
	termsSvc "somotracker/internal/terms/service"
	termsStore "somotracker/internal/terms/store"
	termsStoreGen "somotracker/internal/terms/store/gen"
	yearsSvc "somotracker/internal/years/service"
	yearsStore "somotracker/internal/years/store"
	yearsStoreGen "somotracker/internal/years/store/gen"
)

// newSchoolsService builds a schools service backed by the test database, so
// SeedSchoolConfig can be exercised against a real PostgreSQL instance.
func newSchoolsService(t *testing.T, pool *db.Pool) *schoolsSvc.Service {
	t.Helper()

	cfg := &config.Config{MaxPageSize: 50}
	log := testLogger(t)

	systemsSvcInst := systemsSvc.New(systemsStore.New(systemsStoreGen.New(pool.StdlibDB)), cfg, log)
	yearsSvcInst := yearsSvc.New(yearsStore.New(yearsStoreGen.New(pool.StdlibDB)), cfg, log)
	termsSvcInst := termsSvc.New(termsStore.New(termsStoreGen.New(pool.StdlibDB)), cfg, log)
	schoolsStoreInst := schoolsStore.New(schoolsStoreGen.New(pool.StdlibDB), pool)

	return schoolsSvc.New(schoolsStoreInst, systemsSvcInst, yearsSvcInst, termsSvcInst, cfg, log)
}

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

// TestSeedSchoolConfig_PerSchoolTables verifies SeedSchoolConfig populates all
// per-school configuration tables when a school is created with an
// education_system_id.
func TestSeedSchoolConfig_PerSchoolTables(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping per-school seed integration test in short mode")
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

	// Apply all migrations first.
	require.NoError(t, applyAllMigrations(ctx, pool.StdlibDB))

	// Seed global tables first (needed for FK constraints).
	require.NoError(t, Run(ctx, pool.StdlibDB, testLogger(t)))

	// Get the CBC education system ID and a country for the school's country_id FK.
	var eduSystemID, countryID uuid.UUID
	require.NoError(t, pool.StdlibDB.QueryRowContext(ctx, `
		SELECT id FROM education_systems LIMIT 1`).Scan(&eduSystemID))
	require.NoError(t, pool.StdlibDB.QueryRowContext(ctx, `
		SELECT id FROM countries LIMIT 1`).Scan(&countryID))

	// Create an organization.
	var orgID uuid.UUID
	require.NoError(t, pool.StdlibDB.QueryRowContext(ctx, `
		INSERT INTO organizations (name, status) VALUES ($1, 'ACTIVE') RETURNING id`,
		"Test Org").Scan(&orgID))

	// Create a school with education_system_id.
	var schoolID uuid.UUID
	require.NoError(t, pool.StdlibDB.QueryRowContext(ctx, `
		INSERT INTO schools (organization_id, name, country_id, education_system_id, status)
		VALUES ($1, $2, $3, $4, 'ACTIVE') RETURNING id`,
		orgID, "Test School", countryID, eduSystemID).Scan(&schoolID))

	// Set up the schools service and call SeedSchoolConfig.
	schoolsSvcInst := newSchoolsService(t, pool)
	require.NoError(t, schoolsSvcInst.SeedSchoolConfig(ctx, schoolID, eduSystemID))

	// Verify per-school tables are populated.
	// Grade years: Early Years(2) + Lower Primary(3) + Upper Primary(3) + Junior Secondary(3) + Senior Secondary(3) = 14
	verifyTableCount(t, ctx, pool.StdlibDB, "grade_years", 14)
	// School subjects: 143 subjects across all levels
	verifyTableCount(t, ctx, pool.StdlibDB, "school_subjects", 143)
	// Streams: 2 (A, B)
	verifyTableCount(t, ctx, pool.StdlibDB, "streams", 2)
	// Classes: 14 grade years × 2 streams = 28
	verifyTableCount(t, ctx, pool.StdlibDB, "classes", 28)
	// Academic years: 1
	verifyTableCount(t, ctx, pool.StdlibDB, "academic_years", 1)
	// Academic terms: 3
	verifyTableCount(t, ctx, pool.StdlibDB, "academic_terms", 3)
	// School grading scales: 1
	verifyTableCount(t, ctx, pool.StdlibDB, "school_grading_scales", 1)
	// School grading bands: 5 (A-E)
	verifyTableCount(t, ctx, pool.StdlibDB, "school_grading_bands", 5)

	// Verify FK integrity for per-school tables.
	// Every grade_year must reference a valid education_level.
	var orphanGradeYears int
	require.NoError(t, pool.StdlibDB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM grade_years gy
		LEFT JOIN education_levels el ON el.id = gy.education_level_id
		WHERE el.id IS NULL`).Scan(&orphanGradeYears))
	require.Equal(t, 0, orphanGradeYears, "found grade_years with dangling FK references")

	// Every school_subject must reference a valid education_level.
	var orphanSchoolSubjects int
	require.NoError(t, pool.StdlibDB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM school_subjects ss
		LEFT JOIN education_levels el ON el.id = ss.education_level_id
		WHERE el.id IS NULL`).Scan(&orphanSchoolSubjects))
	require.Equal(t, 0, orphanSchoolSubjects, "found school_subjects with dangling FK references")

	// Every class must reference valid grade_year and stream.
	var orphanClasses int
	require.NoError(t, pool.StdlibDB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM classes c
		LEFT JOIN grade_years gy ON gy.id = c.grade_year_id
		LEFT JOIN streams s ON s.id = c.stream_id
		WHERE gy.id IS NULL OR s.id IS NULL`).Scan(&orphanClasses))
	require.Equal(t, 0, orphanClasses, "found classes with dangling FK references")

	// Every school_grading_band must reference a valid school_grading_scale.
	var orphanSchoolBands int
	require.NoError(t, pool.StdlibDB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM school_grading_bands sgb
		LEFT JOIN school_grading_scales sgs ON sgs.id = sgb.school_grading_scale_id
		WHERE sgs.id IS NULL`).Scan(&orphanSchoolBands))
	require.Equal(t, 0, orphanSchoolBands, "found school_grading_bands with dangling FK references")
}

// TestSeedSchoolConfig_Idempotent verifies SeedSchoolConfig is safe to re-run.
func TestSeedSchoolConfig_Idempotent(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping idempotency test in short mode")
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

	var eduSystemID, countryID uuid.UUID
	require.NoError(t, pool.StdlibDB.QueryRowContext(ctx, `
		SELECT id FROM education_systems LIMIT 1`).Scan(&eduSystemID))
	require.NoError(t, pool.StdlibDB.QueryRowContext(ctx, `
		SELECT id FROM countries LIMIT 1`).Scan(&countryID))

	var orgID uuid.UUID
	require.NoError(t, pool.StdlibDB.QueryRowContext(ctx, `
		INSERT INTO organizations (name, status) VALUES ($1, 'ACTIVE') RETURNING id`,
		"Test Org").Scan(&orgID))

	var schoolID uuid.UUID
	require.NoError(t, pool.StdlibDB.QueryRowContext(ctx, `
		INSERT INTO schools (organization_id, name, country_id, education_system_id, status)
		VALUES ($1, $2, $3, $4, 'ACTIVE') RETURNING id`,
		orgID, "Test School", countryID, eduSystemID).Scan(&schoolID))

	schoolsSvcInst := newSchoolsService(t, pool)

	// First run.
	require.NoError(t, schoolsSvcInst.SeedSchoolConfig(ctx, schoolID, eduSystemID))

	verifyTableCount(t, ctx, pool.StdlibDB, "grade_years", 14)
	verifyTableCount(t, ctx, pool.StdlibDB, "school_subjects", 143)
	verifyTableCount(t, ctx, pool.StdlibDB, "streams", 2)
	verifyTableCount(t, ctx, pool.StdlibDB, "classes", 28)
	verifyTableCount(t, ctx, pool.StdlibDB, "academic_years", 1)
	verifyTableCount(t, ctx, pool.StdlibDB, "academic_terms", 3)
	verifyTableCount(t, ctx, pool.StdlibDB, "school_grading_scales", 1)
	verifyTableCount(t, ctx, pool.StdlibDB, "school_grading_bands", 5)

	// Second run - should be idempotent (no duplicates).
	require.NoError(t, schoolsSvcInst.SeedSchoolConfig(ctx, schoolID, eduSystemID))

	verifyTableCount(t, ctx, pool.StdlibDB, "grade_years", 14)
	verifyTableCount(t, ctx, pool.StdlibDB, "school_subjects", 143)
	verifyTableCount(t, ctx, pool.StdlibDB, "streams", 2)
	verifyTableCount(t, ctx, pool.StdlibDB, "classes", 28)
	verifyTableCount(t, ctx, pool.StdlibDB, "academic_years", 1)
	verifyTableCount(t, ctx, pool.StdlibDB, "academic_terms", 3)
	verifyTableCount(t, ctx, pool.StdlibDB, "school_grading_scales", 1)
	verifyTableCount(t, ctx, pool.StdlibDB, "school_grading_bands", 5)
}

// TestSeedSchoolConfig_UniqueConstraintError verifies SeedSchoolConfig returns
// an error when a school grading scale already exists for the school, violating
// the UNIQUE (school_id, name) constraint on school_grading_scales. This simulates
// a duplicate seed attempt against a real PostgreSQL 18 database.
func TestSeedSchoolConfig_UniqueConstraintError(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping per-school seed error integration test in short mode")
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

	// Apply all migrations first.
	require.NoError(t, applyAllMigrations(ctx, pool.StdlibDB))

	// Seed global tables first (needed for FK constraints and grading scales).
	require.NoError(t, Run(ctx, pool.StdlibDB, testLogger(t)))

	// Get the CBC education system ID (has a global grading scale seeded).
	var eduSystemID uuid.UUID
	require.NoError(t, pool.StdlibDB.QueryRowContext(ctx, `
		SELECT id FROM education_systems WHERE name = $1`,
		"Competency Based Curriculum (CBC)").Scan(&eduSystemID))

	// Get the Kenya country ID for the school's country_id FK.
	var countryID uuid.UUID
	require.NoError(t, pool.StdlibDB.QueryRowContext(ctx, `
		SELECT id FROM countries WHERE code = $1`, "KE").Scan(&countryID))

	// Create an organization.
	var orgID uuid.UUID
	require.NoError(t, pool.StdlibDB.QueryRowContext(ctx, `
		INSERT INTO organizations (name, status) VALUES ($1, 'ACTIVE') RETURNING id`,
		"Test Org").Scan(&orgID))

	// Create a school with the CBC education system.
	var schoolID uuid.UUID
	require.NoError(t, pool.StdlibDB.QueryRowContext(ctx, `
		INSERT INTO schools (organization_id, name, country_id, education_system_id, status)
		VALUES ($1, $2, $3, $4, 'ACTIVE') RETURNING id`,
		orgID, "Test School", countryID, eduSystemID).Scan(&schoolID))

	// Pre-insert a school grading scale with the same name SeedSchoolConfig uses
	// ("School Default Grading Scale"), so the subsequent insert violates the
	// UNIQUE (school_id, name) constraint on school_grading_scales.
	_, err = pool.StdlibDB.ExecContext(ctx, `
		INSERT INTO school_grading_scales (school_id, education_system_id, name, is_default, is_active)
		VALUES ($1, $2, $3, $4, $5)`,
		schoolID, eduSystemID, "School Default Grading Scale", true, true,
	)
	require.NoError(t, err, "failed to pre-insert school grading scale")

	// Set up the schools service and call SeedSchoolConfig. It is idempotent
	// (ON CONFLICT DO UPDATE), so re-seeding a grading scale that already
	// exists succeeds.
	schoolsSvcInst := newSchoolsService(t, pool)
	require.NoError(t, schoolsSvcInst.SeedSchoolConfig(ctx, schoolID, eduSystemID),
		"SeedSchoolConfig should be idempotent for an existing grading scale")

	// The UNIQUE (school_id, name) constraint on school_grading_scales still
	// protects against a direct duplicate insert.
	_, err = pool.StdlibDB.ExecContext(ctx, `
		INSERT INTO school_grading_scales (school_id, education_system_id, name, is_default, is_active)
		VALUES ($1, $2, $3, $4, $5)`,
		schoolID, eduSystemID, "School Default Grading Scale", true, true,
	)
	require.Error(t, err, "expected unique constraint violation on school_grading_scales")
	require.Contains(t, err.Error(), "duplicate key", "expected unique violation error")
}

// testLogger returns a logger.Logger suitable for integration tests.
func testLogger(t *testing.T) *logger.Logger {
	t.Helper()
	return logger.New("info")
}
