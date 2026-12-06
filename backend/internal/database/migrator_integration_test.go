//go:build integration

package database

import (
	"context"
	"database/sql"
	"fmt"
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
)

// TestMigrations_ApplyAllAgainstRealDB applies every SQL migration in order
// against a real PostgreSQL database (testcontainers, postgres:18) and verifies
// the resulting schema via catalog/information_schema queries.
//
// postgres:18 is the latest major release and matches the project standard
// (docker-compose.yml + AGENTS.md). No mocks are used.
func TestMigrations_ApplyAllAgainstRealDB(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping migration integration test in short mode")
	}

	ctx := context.Background()

	// --- PostgreSQL (latest = postgres:18, matches docker-compose.yml) ---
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

	// --- Apply all migrations in order ---
	require.NoError(t, runMigrations(ctx, t, pool.StdlibDB), "failed to apply migrations")

	// --- Verify schema integrity via catalog queries ---
	verifySchemaIntegrity(t, ctx, pool.StdlibDB)

	// --- Functional end-to-end: foreign key relationships work ---
	testForeignKeyIntegrity(t, ctx, pool.StdlibDB)
}

// runMigrations reads every *.sql file in the migrations directory (sorted by
// name) and executes only the "-- +goose Up" portion against the database.
func runMigrations(ctx context.Context, t *testing.T, stdlibDB *sql.DB) error {
	t.Helper()

	migrationsDir := migrationsDir()
	entries, err := os.ReadDir(migrationsDir)
	if err != nil {
		return fmt.Errorf("read migrations dir %s: %w", migrationsDir, err)
	}

	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)

	require.NotEmpty(t, files, "no migration files found in %s", migrationsDir)

	for _, name := range files {
		path := filepath.Join(migrationsDir, name)
		content, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", name, err)
		}

		sqlContent := string(content)
		// Keep only the "Up" portion (everything before "-- +goose Down").
		if idx := strings.Index(sqlContent, "-- +goose Down"); idx != -1 {
			sqlContent = sqlContent[:idx]
		}
		// Strip goose directive lines.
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
		if _, err := stdlibDB.ExecContext(ctx, sqlContent); err != nil {
			return fmt.Errorf("apply migration %s: %w", name, err)
		}
	}
	return nil
}

// migrationsDir resolves the backend/migrations directory relative to this test
// file so the test works regardless of the current working directory.
func migrationsDir() string {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		return "./migrations"
	}
	dir := filepath.Dir(filename)
	// backend/internal/database -> backend/migrations
	candidate := filepath.Join(dir, "..", "..", "migrations")
	if info, err := os.Stat(candidate); err == nil && info.IsDir() {
		return candidate
	}
	return "./migrations"
}

// intScalar runs a query returning a single integer.
func intScalar(ctx context.Context, stdlibDB *sql.DB, query string, args ...interface{}) (int, error) {
	var n int
	err := stdlibDB.QueryRowContext(ctx, query, args...).Scan(&n)
	return n, err
}

func verifySchemaIntegrity(t *testing.T, ctx context.Context, stdlibDB *sql.DB) {
	t.Helper()

	// --- Tables ---
	expectedTables := []string{
		// core domain
		"organizations", "users", "schools", "user_schools",
		// auth domain
		"login_challenges", "email_outbox", "sessions",
		// countries / education system
		"countries", "education_systems", "education_levels",
		"grading_scales", "grading_bands",
		// subjects / terms
		"subjects", "topics", "sub_topics",
		// school config
		"school_subjects", "academic_years", "academic_terms", "grade_years", "streams", "classes",
		"school_grading_scales", "school_grading_bands",
		// domain (10)
		"teachers", "students", "enrollments", "assessment_types", "assessments", "assessment_results",
		"guardians", "student_guardians", "attendance_records", "teacher_qualifications", "consent_records",
	}
	for _, table := range expectedTables {
		n, err := intScalar(ctx, stdlibDB, `
			SELECT COUNT(*) FROM information_schema.tables
			WHERE table_schema = 'public' AND table_name = $1`, table)
		require.NoError(t, err, "query table %s", table)
		require.Equal(t, 1, n, "expected table %s to exist", table)
	}

	// --- Enums ---
	expectedEnums := []string{"organization_status", "user_status", "school_status", "grading_scale_type"}
	for _, enum := range expectedEnums {
		n, err := intScalar(ctx, stdlibDB, `
			SELECT COUNT(*) FROM pg_type
			WHERE typtype = 'e' AND typname = $1`, enum)
		require.NoError(t, err, "query enum %s", enum)
		require.Equal(t, 1, n, "expected enum %s to exist", enum)
	}

	// --- Indexes ---
	expectedIndexes := []string{
		"idx_organizations_deleted_at",
		"idx_users_normalized_email",
		"idx_countries_code",
		"idx_grading_bands_scale",
		"idx_students_school",
		"idx_enrollments_school",
		"idx_consent_records_student",
		"idx_student_guardians_school",
		"idx_consent_records_school",
		"idx_teacher_qualifications_school",
	}
	for _, index := range expectedIndexes {
		n, err := intScalar(ctx, stdlibDB, `
			SELECT COUNT(*) FROM pg_indexes
			WHERE schemaname = 'public' AND indexname = $1`, index)
		require.NoError(t, err, "query index %s", index)
		require.Equal(t, 1, n, "expected index %s to exist", index)
	}

	// --- Constraints ---
	expectedConstraints := []string{
		"fk_user_schools_user_org",
		"fk_user_schools_school_org",
		"fk_schools_country",
		"fk_schools_education_system",
		"chk_rubric_level_check",
		"chk_score_range",
		"fk_sessions_user_org",
		"fk_sessions_school_org",
		"uq_guardians_id_school",
		"uq_teachers_id_school",
		"fk_student_guardians_student_school",
		"fk_student_guardians_guardian_school",
		"uq_student_guardians_student_guardian_school",
		"fk_consent_records_student_school",
		"fk_consent_records_guardian_school",
		"fk_teacher_qualifications_teacher_school",
		"fk_teacher_qualifications_subject_school",
		"fk_assessments_subject_school",
	}
	for _, constraint := range expectedConstraints {
		n, err := intScalar(ctx, stdlibDB, `
			SELECT COUNT(*) FROM information_schema.table_constraints
			WHERE constraint_name = $1`, constraint)
		require.NoError(t, err, "query constraint %s", constraint)
		require.Equal(t, 1, n, "expected constraint %s to exist", constraint)
	}
}

func testForeignKeyIntegrity(t *testing.T, ctx context.Context, stdlibDB *sql.DB) {
	t.Helper()

	// Insert an organization.
	var orgID string
	require.NoError(t, stdlibDB.QueryRowContext(ctx, `
		INSERT INTO organizations (name, status) VALUES ($1, 'ACTIVE') RETURNING id`,
		"FK Test Org").Scan(&orgID))

	// Insert a user referencing the organization.
	var userID string
	require.NoError(t, stdlibDB.QueryRowContext(ctx, `
		INSERT INTO users (organization_id, email, normalized_email, status)
		VALUES ($1, $2, $2, 'ACTIVE') RETURNING id`,
		orgID, "fk-test@example.com").Scan(&userID))

	// Insert a school referencing the organization.
	var schoolID string
	require.NoError(t, stdlibDB.QueryRowContext(ctx, `
		INSERT INTO schools (organization_id, name, status)
		VALUES ($1, $2, 'ACTIVE') RETURNING id`,
		orgID, "FK Test School").Scan(&schoolID))

	// Insert a user_schools link satisfying the composite FKs.
	_, err := stdlibDB.ExecContext(ctx, `
		INSERT INTO user_schools (organization_id, user_id, school_id, role, status)
		VALUES ($1, $2, $3, 'admin', 'ACTIVE')`,
		orgID, userID, schoolID)
	require.NoError(t, err, "user_schools insert should satisfy FKs")

	// Verify the link can be read back.
	var count int
	require.NoError(t, stdlibDB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM user_schools
		WHERE organization_id = $1 AND user_id = $2 AND school_id = $3`,
		orgID, userID, schoolID).Scan(&count))
	require.Equal(t, 1, count)

	// FK violation: referencing a non-existent organization must fail.
	_, err = stdlibDB.ExecContext(ctx, `
		INSERT INTO user_schools (organization_id, user_id, school_id, role, status)
		VALUES ($1, $2, $3, 'admin', 'ACTIVE')`,
		"00000000-0000-0000-0000-000000000000", userID, schoolID)
	require.Error(t, err, "expected foreign key violation for unknown organization_id")

	// --- Tenant isolation: sessions ---

	// Insert a second organization and school for cross-org violation tests.
	var orgBID string
	require.NoError(t, stdlibDB.QueryRowContext(ctx, `
		INSERT INTO organizations (name, status) VALUES ($1, 'ACTIVE') RETURNING id`,
		"FK Test Org B").Scan(&orgBID))

	var schoolBID string
	require.NoError(t, stdlibDB.QueryRowContext(ctx, `
		INSERT INTO schools (organization_id, name, status)
		VALUES ($1, $2, 'ACTIVE') RETURNING id`,
		orgBID, "FK Test School B").Scan(&schoolBID))

	// Session with school from different org must fail (fk_sessions_school_org).
	_, err = stdlibDB.ExecContext(ctx, `
		INSERT INTO sessions (token_hash, user_id, organization_id, active_school_id, expires_at)
		VALUES ($1, $2, $3, $4, NOW() + INTERVAL '1 hour')`,
		[]byte("hash"), userID, orgID, schoolBID)
	require.Error(t, err, "expected FK violation: session school not in session org")

	// Session with user from different org must fail (fk_sessions_user_org).
	var userBID string
	require.NoError(t, stdlibDB.QueryRowContext(ctx, `
		INSERT INTO users (organization_id, email, normalized_email, status)
		VALUES ($1, $2, $2, 'ACTIVE') RETURNING id`,
		orgBID, "fk-test-b@example.com").Scan(&userBID))

	_, err = stdlibDB.ExecContext(ctx, `
		INSERT INTO sessions (token_hash, user_id, organization_id, active_school_id, expires_at)
		VALUES ($1, $2, $3, $4, NOW() + INTERVAL '1 hour')`,
		[]byte("hash2"), userBID, orgID, schoolID)
	require.Error(t, err, "expected FK violation: session user not in session org")

	// Valid session: user and school both in same org.
	_, err = stdlibDB.ExecContext(ctx, `
		INSERT INTO sessions (token_hash, user_id, organization_id, active_school_id, expires_at)
		VALUES ($1, $2, $3, $4, NOW() + INTERVAL '1 hour')`,
		[]byte("hash3"), userID, orgID, schoolID)
	require.NoError(t, err, "valid session should satisfy composite FKs")

	// --- Tenant isolation: student_guardians ---

	// Insert guardians at school A and school B.
	var guardianAID, guardianBID string
	require.NoError(t, stdlibDB.QueryRowContext(ctx, `
		INSERT INTO guardians (school_id, full_name, phone, relationship)
		VALUES ($1, $2, $3, $4) RETURNING id`,
		schoolID, "Guardian A", "+1234567890", "parent").Scan(&guardianAID))

	require.NoError(t, stdlibDB.QueryRowContext(ctx, `
		INSERT INTO guardians (school_id, full_name, phone, relationship)
		VALUES ($1, $2, $3, $4) RETURNING id`,
		schoolBID, "Guardian B", "+1234567891", "parent").Scan(&guardianBID))

	// Insert students at school A and school B.
	var studentAID, studentBID string
	require.NoError(t, stdlibDB.QueryRowContext(ctx, `
		INSERT INTO students (school_id, admission_number, full_name)
		VALUES ($1, $2, $3) RETURNING id`,
		schoolID, "S001", "Student A").Scan(&studentAID))

	require.NoError(t, stdlibDB.QueryRowContext(ctx, `
		INSERT INTO students (school_id, admission_number, full_name)
		VALUES ($1, $2, $3) RETURNING id`,
		schoolBID, "S002", "Student B").Scan(&studentBID))

	// Valid: student and guardian both at school A.
	_, err = stdlibDB.ExecContext(ctx, `
		INSERT INTO student_guardians (student_id, guardian_id, school_id, is_primary)
		VALUES ($1, $2, $3, TRUE)`,
		studentAID, guardianAID, schoolID)
	require.NoError(t, err, "valid student-guardian link at same school should work")

	// Violation: student at school A, guardian at school B.
	_, err = stdlibDB.ExecContext(ctx, `
		INSERT INTO student_guardians (student_id, guardian_id, school_id, is_primary)
		VALUES ($1, $2, $3, TRUE)`,
		studentAID, guardianBID, schoolID)
	require.Error(t, err, "expected FK violation: student and guardian not at same school")

	// Violation: student at school B, guardian at school A (wrong school_id).
	_, err = stdlibDB.ExecContext(ctx, `
		INSERT INTO student_guardians (student_id, guardian_id, school_id, is_primary)
		VALUES ($1, $2, $3, TRUE)`,
		studentBID, guardianAID, schoolBID)
	require.Error(t, err, "expected FK violation: student and guardian not at same school")

	// --- Tenant isolation: teacher_qualifications ---

	// Insert a teacher at school A.
	var teacherID string
	require.NoError(t, stdlibDB.QueryRowContext(ctx, `
		INSERT INTO teachers (school_id, employee_number, full_name)
		VALUES ($1, $2, $3) RETURNING id`,
		schoolID, "T001", "Teacher A").Scan(&teacherID))

	// Insert a subject at school A (needs a valid education level first).
	var countryID, systemID, levelID string
	require.NoError(t, stdlibDB.QueryRowContext(ctx, `
		INSERT INTO countries (name, code) VALUES ($1, $2) RETURNING id`,
		"FK Test Country", "FKTC").Scan(&countryID))
	require.NoError(t, stdlibDB.QueryRowContext(ctx, `
		INSERT INTO education_systems (country_id, name) VALUES ($1, $2) RETURNING id`,
		countryID, "FK Test System").Scan(&systemID))
	require.NoError(t, stdlibDB.QueryRowContext(ctx, `
		INSERT INTO education_levels (education_system_id, name, sort_order, year_count)
		VALUES ($1, $2, 1, 1) RETURNING id`,
		systemID, "FK Test Level").Scan(&levelID))

	var subjectID string
	require.NoError(t, stdlibDB.QueryRowContext(ctx, `
		INSERT INTO school_subjects (school_id, education_level_id, code, name)
		VALUES ($1, $2, $3, $4) RETURNING id`,
		schoolID, levelID, "MATH", "Mathematics").Scan(&subjectID))

	// Valid: teacher and subject both at school A.
	_, err = stdlibDB.ExecContext(ctx, `
		INSERT INTO teacher_qualifications (teacher_id, subject_id, education_level_id, school_id, qualification)
		VALUES ($1, $2, (SELECT id FROM education_levels LIMIT 1), $3, 'Certified')`,
		teacherID, subjectID, schoolID)
	require.NoError(t, err, "valid teacher qualification at same school should work")

	// Violation: teacher at school A, subject at school B.
	var subjectBID string
	require.NoError(t, stdlibDB.QueryRowContext(ctx, `
		INSERT INTO school_subjects (school_id, education_level_id, code, name)
		VALUES ($1, $2, $3, $4) RETURNING id`,
		schoolBID, levelID, "MATHB", "Mathematics B").Scan(&subjectBID))

	_, err = stdlibDB.ExecContext(ctx, `
		INSERT INTO teacher_qualifications (teacher_id, subject_id, education_level_id, school_id, qualification)
		VALUES ($1, $2, (SELECT id FROM education_levels LIMIT 1), $3, 'Certified')`,
		teacherID, subjectBID, schoolID)
	require.Error(t, err, "expected FK violation: teacher qualification subject not in same school")
}
