//go:build integration

package store

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	storegen "somotracker/internal/classes/store/gen"
	"somotracker/internal/platform/testdb"
)

func TestStore_CreateGetListClasses(t *testing.T) {
	ctx, pool := testdb.SetupIntegrationTest(t)

	q := storegen.New(pool.StdlibDB)
	s := New(q, pool)

	orgID := testdb.CreateTestOrg(ctx, t, pool)
	schoolID := testdb.CreateTestSchool(ctx, t, pool, orgID, "Test School")

	// Create education system, level, grade year
	var eduSystemID uuid.UUID
	err := pool.StdlibDB.QueryRowContext(ctx, `SELECT id FROM education_systems LIMIT 1`).Scan(&eduSystemID)
	require.NoError(t, err)

	var eduLevelID uuid.UUID
	err = pool.StdlibDB.QueryRowContext(ctx, `SELECT id FROM education_levels WHERE education_system_id = $1 LIMIT 1`, eduSystemID).Scan(&eduLevelID)
	require.NoError(t, err)

	var gradeYearID uuid.UUID
	err = pool.StdlibDB.QueryRowContext(ctx, `INSERT INTO grade_years (school_id, education_level_id, grade_name, grade_number, is_active) VALUES ($1, $2, 'Grade 1', 1, true) RETURNING id`, schoolID, eduLevelID).Scan(&gradeYearID)
	require.NoError(t, err)

	// Create streams
	var streamAID, streamBID uuid.UUID
	err = pool.StdlibDB.QueryRowContext(ctx, `INSERT INTO streams (school_id, name, sort_order, is_active) VALUES ($1, 'A', 1, true) RETURNING id`, schoolID).Scan(&streamAID)
	require.NoError(t, err)
	err = pool.StdlibDB.QueryRowContext(ctx, `INSERT INTO streams (school_id, name, sort_order, is_active) VALUES ($1, 'B', 2, true) RETURNING id`, schoolID).Scan(&streamBID)
	require.NoError(t, err)

	// Create classes
	c1, err := s.CreateClass(ctx, schoolID, gradeYearID, streamAID, "Class 1A")
	require.NoError(t, err, "create class 1")
	require.NotEmpty(t, c1.ID)

	c2, err := s.CreateClass(ctx, schoolID, gradeYearID, streamBID, "Class 1B")
	require.NoError(t, err, "create class 2")
	require.NotEmpty(t, c2.ID)

	// List classes
	classes, err := s.ListClasses(ctx, schoolID, 10, 0, "", "created_at", "desc", "")
	require.NoError(t, err, "list classes")
	require.Len(t, classes, 2, "should have 2 classes")

	// List classes with search
	classes, err = s.ListClasses(ctx, schoolID, 10, 0, "1A", "created_at", "desc", "")
	require.NoError(t, err, "list classes with search")
	require.Len(t, classes, 1, "should find 1 class by name search")
	require.Equal(t, "Class 1A", classes[0].ClassName)

	// List classes with search - no match
	classes, err = s.ListClasses(ctx, schoolID, 10, 0, "nonexistent", "created_at", "desc", "")
	require.NoError(t, err, "list classes with no-match search")
	require.Empty(t, classes, "should have no classes matching nonexistent")

	// List classes with isActive filter
	classes, err = s.ListClasses(ctx, schoolID, 10, 0, "", "created_at", "desc", "true")
	require.NoError(t, err, "list classes with isActive filter")
	require.Len(t, classes, 2, "should have 2 active classes")

	// Get class by ID
	fetched, err := s.GetClassByID(ctx, c1.ID, schoolID)
	require.NoError(t, err, "get class by ID")
	require.Equal(t, c1.ID, fetched.ID)
	require.Equal(t, "Class 1A", fetched.ClassName)

	// Get class with wrong school ID - should not find
	_, err = s.GetClassByID(ctx, c1.ID, uuid.New())
	require.Error(t, err, "get class with wrong school should error")

	// Update class
	err = s.UpdateClass(ctx, c1.ID, schoolID, gradeYearID, streamAID, "Class 1A Updated", true)
	require.NoError(t, err, "update class")
	updated, err := s.GetClassByID(ctx, c1.ID, schoolID)
	require.NoError(t, err, "get updated class")
	require.Equal(t, "Class 1A Updated", updated.ClassName)

	// List grade years
	gradeYears, err := s.ListGradeYears(ctx, schoolID, 10, 0)
	require.NoError(t, err, "list grade years")
	require.Len(t, gradeYears, 1, "should have 1 grade year")

	// Get grade year by ID
	gYear, err := s.GetGradeYearByID(ctx, gradeYearID, schoolID)
	require.NoError(t, err, "get grade year by ID")
	require.Equal(t, gradeYearID, gYear.ID)

	// List streams
	streams, err := s.ListStreams(ctx, schoolID, 10, 0)
	require.NoError(t, err, "list streams")
	require.Len(t, streams, 2, "should have 2 streams")

	// Get stream by ID
	stream, err := s.GetStreamByID(ctx, streamAID, schoolID)
	require.NoError(t, err, "get stream by ID")
	require.Equal(t, streamAID, stream.ID)

}
