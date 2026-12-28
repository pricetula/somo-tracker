//go:build integration

package store

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	storegen "somotracker/internal/assessments/store/gen"
	"somotracker/internal/platform/testdb"
)

func TestStore_ListAssessmentTypes(t *testing.T) {
	ctx, pool := testdb.SetupIntegrationTest(t)

	q := storegen.New(pool.StdlibDB)
	s := New(q, pool)

	// Assessment types table starts empty (not seeded)
	count, err := s.ListAssessmentTypes(ctx)
	require.NoError(t, err, "list assessment types")
	require.Empty(t, count, "should have no assessment types initially")
}

func TestStore_CreateGetUpdateAssessment(t *testing.T) {
	ctx, pool := testdb.SetupIntegrationTest(t)

	q := storegen.New(pool.StdlibDB)
	s := New(q, pool)

	orgID := testdb.CreateTestOrg(ctx, t, pool)
	schoolID := testdb.CreateTestSchool(ctx, t, pool, orgID, "Test School")

	// Create minimal fixtures using raw SQL (assessment needs many deps)
	var eduSystemID uuid.UUID
	err := pool.StdlibDB.QueryRowContext(ctx, `SELECT id FROM education_systems LIMIT 1`).Scan(&eduSystemID)
	require.NoError(t, err)

	var eduLevelID uuid.UUID
	err = pool.StdlibDB.QueryRowContext(ctx, `SELECT id FROM education_levels WHERE education_system_id = $1 LIMIT 1`, eduSystemID).Scan(&eduLevelID)
	require.NoError(t, err)

	var gradeYearID uuid.UUID
	err = pool.StdlibDB.QueryRowContext(ctx, `INSERT INTO grade_years (school_id, education_level_id, grade_name, grade_number, is_active) VALUES ($1, $2, 'Grade 1', 1, true) RETURNING id`, schoolID, eduLevelID).Scan(&gradeYearID)
	require.NoError(t, err)

	var streamID uuid.UUID
	err = pool.StdlibDB.QueryRowContext(ctx, `INSERT INTO streams (school_id, name, sort_order, is_active) VALUES ($1, 'A', 1, true) RETURNING id`, schoolID).Scan(&streamID)
	require.NoError(t, err)

	var classID uuid.UUID
	err = pool.StdlibDB.QueryRowContext(ctx, `INSERT INTO classes (school_id, grade_year_id, stream_id, class_name) VALUES ($1, $2, $3, 'Class 1A') RETURNING id`, schoolID, gradeYearID, streamID).Scan(&classID)
	require.NoError(t, err)

	// school_subjects references school_id (not education_system)
	var subjectID uuid.UUID
	err = pool.StdlibDB.QueryRowContext(ctx, `INSERT INTO school_subjects (school_id, education_level_id, code, name, is_compulsory, is_active) VALUES ($1, $2, 'MATH', 'Mathematics', true, true) RETURNING id`, schoolID, eduLevelID).Scan(&subjectID)
	require.NoError(t, err)

	var assessmentTypeID uuid.UUID
	err = pool.StdlibDB.QueryRowContext(ctx, `INSERT INTO assessment_types (name) VALUES ($1) RETURNING id`, "CAT").Scan(&assessmentTypeID)
	require.NoError(t, err)

	var academicYearID uuid.UUID
	err = pool.StdlibDB.QueryRowContext(ctx, `INSERT INTO academic_years (school_id, year_label, start_date, end_date, is_active) VALUES ($1, '2024', '2024-01-01', '2024-12-31', true) RETURNING id`, schoolID).Scan(&academicYearID)
	require.NoError(t, err)

	var academicTermID uuid.UUID
	err = pool.StdlibDB.QueryRowContext(ctx, `INSERT INTO academic_terms (school_id, academic_year_id, term_name, start_date, end_date, sort_order) VALUES ($1, $2, 'Term 1', '2024-01-01', '2024-04-30', 1) RETURNING id`, schoolID, academicYearID).Scan(&academicTermID)
	require.NoError(t, err)

	// Create teacher via raw SQL (teachers store is in a different package)
	var teacherID uuid.UUID
	err = pool.StdlibDB.QueryRowContext(ctx, `INSERT INTO teachers (school_id, employee_number, full_name) VALUES ($1, $2, $3) RETURNING id`, schoolID, "EMP-001", "John Doe").Scan(&teacherID)
	require.NoError(t, err)

	now := time.Now()

	// Create assessment
	assessment, err := s.CreateAssessment(ctx, schoolID, classID, subjectID, assessmentTypeID, academicTermID, teacherID, "Math CAT 1", "100", now)
	require.NoError(t, err, "create assessment")
	require.NotEmpty(t, assessment.ID)
	require.Equal(t, schoolID, assessment.SchoolID)
	require.Equal(t, classID, assessment.ClassID)
	require.Equal(t, "Math CAT 1", assessment.Title)

	// Get assessment by ID
	fetched, err := s.GetAssessmentByID(ctx, assessment.ID, schoolID)
	require.NoError(t, err, "get assessment by ID")
	require.Equal(t, assessment.ID, fetched.ID)
	require.Equal(t, "Math CAT 1", fetched.Title)

	// Update assessment
	err = s.UpdateAssessment(ctx, assessment.ID, schoolID, "Math CAT 1 Updated", "150", now.Add(time.Hour))
	require.NoError(t, err, "update assessment")

	updated, err := s.GetAssessmentByID(ctx, assessment.ID, schoolID)
	require.NoError(t, err, "get updated assessment")
	require.Equal(t, "Math CAT 1 Updated", updated.Title)
	require.Equal(t, "150", updated.MaxScore)
}

func TestStore_ListAssessments(t *testing.T) {
	ctx, pool := testdb.SetupIntegrationTest(t)

	q := storegen.New(pool.StdlibDB)
	s := New(q, pool)

	orgID := testdb.CreateTestOrg(ctx, t, pool)
	schoolID := testdb.CreateTestSchool(ctx, t, pool, orgID, "Test School")

	// Create fixtures
	var eduSystemID uuid.UUID
	err := pool.StdlibDB.QueryRowContext(ctx, `SELECT id FROM education_systems LIMIT 1`).Scan(&eduSystemID)
	require.NoError(t, err)

	var eduLevelID uuid.UUID
	err = pool.StdlibDB.QueryRowContext(ctx, `SELECT id FROM education_levels WHERE education_system_id = $1 LIMIT 1`, eduSystemID).Scan(&eduLevelID)
	require.NoError(t, err)

	var gradeYearID uuid.UUID
	err = pool.StdlibDB.QueryRowContext(ctx, `INSERT INTO grade_years (school_id, education_level_id, grade_name, grade_number, is_active) VALUES ($1, $2, 'Grade 1', 1, true) RETURNING id`, schoolID, eduLevelID).Scan(&gradeYearID)
	require.NoError(t, err)

	var streamID uuid.UUID
	err = pool.StdlibDB.QueryRowContext(ctx, `INSERT INTO streams (school_id, name, sort_order, is_active) VALUES ($1, 'A', 1, true) RETURNING id`, schoolID).Scan(&streamID)
	require.NoError(t, err)

	var classID uuid.UUID
	err = pool.StdlibDB.QueryRowContext(ctx, `INSERT INTO classes (school_id, grade_year_id, stream_id, class_name) VALUES ($1, $2, $3, 'Class 1A') RETURNING id`, schoolID, gradeYearID, streamID).Scan(&classID)
	require.NoError(t, err)

	// school_subjects references school_id (not education_system)
	var subjectID uuid.UUID
	err = pool.StdlibDB.QueryRowContext(ctx, `INSERT INTO school_subjects (school_id, education_level_id, code, name, is_compulsory, is_active) VALUES ($1, $2, 'MATH', 'Mathematics', true, true) RETURNING id`, schoolID, eduLevelID).Scan(&subjectID)
	require.NoError(t, err)

	var assessmentTypeID uuid.UUID
	err = pool.StdlibDB.QueryRowContext(ctx, `INSERT INTO assessment_types (name) VALUES ($1) RETURNING id`, "CAT").Scan(&assessmentTypeID)
	require.NoError(t, err)

	var academicYearID uuid.UUID
	err = pool.StdlibDB.QueryRowContext(ctx, `INSERT INTO academic_years (school_id, year_label, start_date, end_date, is_active) VALUES ($1, '2024', '2024-01-01', '2024-12-31', true) RETURNING id`, schoolID).Scan(&academicYearID)
	require.NoError(t, err)

	var academicTermID uuid.UUID
	err = pool.StdlibDB.QueryRowContext(ctx, `INSERT INTO academic_terms (school_id, academic_year_id, term_name, start_date, end_date, sort_order) VALUES ($1, $2, 'Term 1', '2024-01-01', '2024-04-30', 1) RETURNING id`, schoolID, academicYearID).Scan(&academicTermID)
	require.NoError(t, err)

	// Create teacher via raw SQL
	var teacherID uuid.UUID
	err = pool.StdlibDB.QueryRowContext(ctx, `INSERT INTO teachers (school_id, employee_number, full_name) VALUES ($1, $2, $3) RETURNING id`, schoolID, "EMP-001", "John Doe").Scan(&teacherID)
	require.NoError(t, err)

	now := time.Now()

	// Create two assessments
	_, err = s.CreateAssessment(ctx, schoolID, classID, subjectID, assessmentTypeID, academicTermID, teacherID, "Assessment 1", "100", now)
	require.NoError(t, err)
	_, err = s.CreateAssessment(ctx, schoolID, classID, subjectID, assessmentTypeID, academicTermID, teacherID, "Assessment 2", "100", now.Add(time.Hour))
	require.NoError(t, err)

	// List assessments filtered by class, subject, assessment type, and term.
	// Note: passing nil for optional UUID filters does NOT work as expected
	// because uuidPtr(nil) returns uuid.Nil, which doesn't match any real row.
	assessments, err := s.ListAssessments(ctx, schoolID, &classID, &subjectID, &assessmentTypeID, &academicTermID, 10, 0)
	require.NoError(t, err, "list assessments")
	require.Len(t, assessments, 2, "should have 2 assessments")
}
