//go:build integration

package store

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	storegen "somotracker/internal/attendance/store/gen"
	"somotracker/internal/platform/testdb"
)

func TestStore_CreateGetListAttendance(t *testing.T) {
	ctx, pool := testdb.SetupIntegrationTest(t)

	q := storegen.New(pool.StdlibDB)
	s := New(q, pool)

	orgID := testdb.CreateTestOrg(ctx, t, pool)
	schoolID := testdb.CreateTestSchool(ctx, t, pool, orgID, "Test School")

	// Create education system, level, grade year, stream, class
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

	// Create academic year
	var academicYearID uuid.UUID
	err = pool.StdlibDB.QueryRowContext(ctx, `INSERT INTO academic_years (school_id, year_label, start_date, end_date, is_active) VALUES ($1, '2024', '2024-01-01', '2024-12-31', true) RETURNING id`, schoolID).Scan(&academicYearID)
	require.NoError(t, err)

	// Create academic term
	var termID uuid.UUID
	err = pool.StdlibDB.QueryRowContext(ctx, `INSERT INTO academic_terms (school_id, academic_year_id, term_name, start_date, end_date, sort_order, is_active) VALUES ($1, $2, 'Term 1', '2024-01-01', '2024-04-30', 1, true) RETURNING id`, schoolID, academicYearID).Scan(&termID)
	require.NoError(t, err)

	// Create students via raw SQL
	var student1ID, student2ID uuid.UUID
	err = pool.StdlibDB.QueryRowContext(ctx, `INSERT INTO students (school_id, admission_number, full_name) VALUES ($1, $2, $3) RETURNING id`, schoolID, "ADM-001", "John Doe").Scan(&student1ID)
	require.NoError(t, err)
	err = pool.StdlibDB.QueryRowContext(ctx, `INSERT INTO students (school_id, admission_number, full_name) VALUES ($1, $2, $3) RETURNING id`, schoolID, "ADM-002", "Jane Smith").Scan(&student2ID)
	require.NoError(t, err)

	// Create teacher via raw SQL
	var teacherID uuid.UUID
	err = pool.StdlibDB.QueryRowContext(ctx, `INSERT INTO teachers (school_id, employee_number, full_name) VALUES ($1, $2, $3) RETURNING id`, schoolID, "EMP-001", "John Teacher").Scan(&teacherID)
	require.NoError(t, err)

	// Create attendance records
	date1 := "2024-01-15"
	rec1, err := s.CreateAttendance(ctx, schoolID, student1ID, classID, academicYearID, termID, teacherID, date1, "present")
	require.NoError(t, err, "create attendance 1")
	require.NotEmpty(t, rec1.ID)

	rec2, err := s.CreateAttendance(ctx, schoolID, student2ID, classID, academicYearID, termID, teacherID, date1, "absent")
	require.NoError(t, err, "create attendance 2")
	require.NotEmpty(t, rec2.ID)

	// List attendance filtered by class + student + date range + academic year.
	// Note: nil startDate/endDate become zero time.Time, which makes the
	// <= '0001-01-01' condition filter out everything (pre-existing bug).
	// Pass actual dates that bracket the attendance date.
	startDate := "2024-01-01"
	endDate := "2024-12-31"
	listRecords, err := s.ListAttendance(ctx, schoolID, &classID, &student1ID, &academicYearID, &date1, &startDate, &endDate, 10, 0)
	require.NoError(t, err, "list attendance by date")
	require.Len(t, listRecords, 1, "should have 1 attendance record for student 1")

	// Get all attendance by date (no student filter)
	dateRecords, err := s.GetAttendanceByDate(ctx, schoolID, date1)
	require.NoError(t, err, "get attendance by date")
	require.Len(t, dateRecords, 2, "should have 2 records on date")

	// Get attendance by student - reuse startDate/endDate declared above.
	studentRecords, err := s.GetAttendanceByStudent(ctx, schoolID, student1ID, &startDate, &endDate)
	require.NoError(t, err, "get attendance by student")
	require.Len(t, studentRecords, 1, "should have 1 record for student 1")
	require.Equal(t, student1ID, studentRecords[0].StudentID)

	// Get attendance by ID
	rec, err := s.GetAttendanceByID(ctx, rec1.ID, schoolID)
	require.NoError(t, err, "get attendance by ID")
	require.Equal(t, rec1.ID, rec.ID)
	require.Equal(t, "present", rec.Status)

	// Update attendance
	err = s.UpdateAttendance(ctx, rec1.ID, schoolID, "late")
	require.NoError(t, err, "update attendance")
	updated, err := s.GetAttendanceByID(ctx, rec1.ID, schoolID)
	require.NoError(t, err, "get updated attendance")
	require.Equal(t, "late", updated.Status)
}
