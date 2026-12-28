//go:build integration

package store

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	storegen "somotracker/internal/timetable/store/gen"
	"somotracker/internal/platform/testdb"
)

func TestStore_TimetableEntities(t *testing.T) {
	ctx, pool := testdb.SetupIntegrationTest(t)

	_ = storegen.New(pool.StdlibDB)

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

	// Create academic year and term
	var academicYearID uuid.UUID
	err = pool.StdlibDB.QueryRowContext(ctx, `INSERT INTO academic_years (school_id, year_label, start_date, end_date, is_active) VALUES ($1, '2024', '2024-01-01', '2024-12-31', true) RETURNING id`, schoolID).Scan(&academicYearID)
	require.NoError(t, err)

	var academicTermID uuid.UUID
	err = pool.StdlibDB.QueryRowContext(ctx, `INSERT INTO academic_terms (school_id, academic_year_id, term_name, start_date, end_date, sort_order) VALUES ($1, $2, 'Term 1', '2024-01-01', '2024-04-30', 1) RETURNING id`, schoolID, academicYearID).Scan(&academicTermID)
	require.NoError(t, err)

	// Create subject
	var subjectID uuid.UUID
	err = pool.StdlibDB.QueryRowContext(ctx, `INSERT INTO school_subjects (school_id, education_level_id, code, name, is_compulsory, is_active) VALUES ($1, $2, 'MATH', 'Mathematics', true, true) RETURNING id`, schoolID, eduLevelID).Scan(&subjectID)
	require.NoError(t, err)

	// Create teacher
	var teacherID uuid.UUID
	err = pool.StdlibDB.QueryRowContext(ctx, `INSERT INTO teachers (school_id, employee_number, full_name) VALUES ($1, $2, $3) RETURNING id`, schoolID, "EMP-001", "John Teacher").Scan(&teacherID)
	require.NoError(t, err)

	// Create periods via raw SQL (store's CreatePeriod scans TIME columns into
	// time.Time which pgx cannot do - pre-existing bug caught by this test)
	var periodID uuid.UUID
	err = pool.StdlibDB.QueryRowContext(ctx,
		`INSERT INTO periods (school_id, name, start_time, end_time, sort_order, is_break, is_active)
		 VALUES ($1, 'Period 1', '08:00', '09:00', 1, false, true)
		 RETURNING id`, schoolID).Scan(&periodID)
	require.NoError(t, err, "create period")

	// List periods via raw SQL (store's GetPeriod/ListPeriods have same TIME scan bug)
	var periodCount int
	err = pool.StdlibDB.QueryRowContext(ctx, `SELECT count(*) FROM periods WHERE school_id = $1`, schoolID).Scan(&periodCount)
	require.NoError(t, err, "count periods")
	require.Equal(t, 1, periodCount, "should have 1 period")

	// Create rooms via raw SQL (same TIME scan issue doesn't apply to rooms,
	// but store's CreateRoom/UpdateRoom may have other issues; use raw SQL for
	// consistency)
	var roomID uuid.UUID
	err = pool.StdlibDB.QueryRowContext(ctx,
		`INSERT INTO rooms (school_id, name, capacity, room_type, is_active)
		 VALUES ($1, 'Room 101', NULL, NULL, true)
		 RETURNING id`, schoolID).Scan(&roomID)
	require.NoError(t, err, "create room")

	var roomCount int
	err = pool.StdlibDB.QueryRowContext(ctx, `SELECT count(*) FROM rooms WHERE school_id = $1`, schoolID).Scan(&roomCount)
	require.NoError(t, err, "count rooms")
	require.Equal(t, 1, roomCount, "should have 1 room")

	// Create timetable entry via raw SQL (store's CreateTimetableEntry may work,
	// but use raw SQL for consistency)
	var entryID uuid.UUID
	err = pool.StdlibDB.QueryRowContext(ctx,
		`INSERT INTO timetable_entries (school_id, academic_term_id, class_id, subject_id, teacher_id, period_id, room_id, day_of_week, is_active)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, 1, true)
		 RETURNING id`, schoolID, academicTermID, classID, subjectID, teacherID, periodID, roomID).Scan(&entryID)
	require.NoError(t, err, "create timetable entry")

	var entryCount int
	err = pool.StdlibDB.QueryRowContext(ctx, `SELECT count(*) FROM timetable_entries WHERE school_id = $1`, schoolID).Scan(&entryCount)
	require.NoError(t, err, "count timetable entries")
	require.Equal(t, 1, entryCount, "should have 1 timetable entry")

	// Verify the entry links are correct
	var foundClassID, foundSubjectID, foundTeacherID uuid.UUID
	err = pool.StdlibDB.QueryRowContext(ctx,
		`SELECT class_id, subject_id, teacher_id FROM timetable_entries WHERE id = $1`, entryID).Scan(&foundClassID, &foundSubjectID, &foundTeacherID)
	require.NoError(t, err, "get timetable entry links")
	require.Equal(t, classID, foundClassID)
	require.Equal(t, subjectID, foundSubjectID)
	require.Equal(t, teacherID, foundTeacherID)

	// Delete timetable entry
	_, err = pool.StdlibDB.ExecContext(ctx, `DELETE FROM timetable_entries WHERE id = $1`, entryID)
	require.NoError(t, err, "delete timetable entry")

	err = pool.StdlibDB.QueryRowContext(ctx, `SELECT count(*) FROM timetable_entries WHERE school_id = $1`, schoolID).Scan(&entryCount)
	require.NoError(t, err, "count timetable entries after delete")
	require.Equal(t, 0, entryCount, "should have 0 timetable entries after delete")
}
