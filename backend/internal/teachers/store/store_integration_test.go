//go:build integration

package store

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	storegen "somotracker/internal/teachers/store/gen"
	"somotracker/internal/platform/testdb"
)

func TestStore_ListTeachers(t *testing.T) {
	ctx, pool := testdb.SetupIntegrationTest(t)

	q := storegen.New(pool.StdlibDB)
	s := New(q, pool)

	orgID := testdb.CreateTestOrg(ctx, t, pool)
	schoolID := testdb.CreateTestSchool(ctx, t, pool, orgID, "Test School")

	// Create teachers
	t1, err := s.CreateTeacher(ctx, schoolID, "EMP-001", "John Doe")
	require.NoError(t, err, "create teacher 1")
	require.NotEmpty(t, t1.ID)

	t2, err := s.CreateTeacher(ctx, schoolID, "EMP-002", "Jane Smith")
	require.NoError(t, err, "create teacher 2")
	require.NotEmpty(t, t2.ID)

	// List teachers
	teachers, err := s.ListTeachers(ctx, schoolID, 10, 0, "", "created_at", "desc")
	require.NoError(t, err, "list teachers")
	require.Len(t, teachers, 2, "should have 2 teachers")

	// List teachers with search
	teachers, err = s.ListTeachers(ctx, schoolID, 10, 0, "John", "created_at", "desc")
	require.NoError(t, err, "list teachers with search")
	require.Len(t, teachers, 1, "should find 1 teacher by name search")
	require.Equal(t, "EMP-001", teachers[0].EmployeeNumber)

	// List teachers with search - no match
	teachers, err = s.ListTeachers(ctx, schoolID, 10, 0, "nonexistent", "created_at", "desc")
	require.NoError(t, err, "list teachers with no-match search")
	require.Empty(t, teachers, "should have no teachers matching nonexistent")
}

func TestStore_ListTeachersCursor(t *testing.T) {
	ctx, pool := testdb.SetupIntegrationTest(t)

	q := storegen.New(pool.StdlibDB)
	s := New(q, pool)

	orgID := testdb.CreateTestOrg(ctx, t, pool)
	schoolID := testdb.CreateTestSchool(ctx, t, pool, orgID, "Test School")

	t1, err := s.CreateTeacher(ctx, schoolID, "EMP-001", "John Doe")
	require.NoError(t, err, "create teacher")

	// List teachers with cursor pagination
	teachers, err := s.ListTeachersCursor(ctx, schoolID, 10, "", time.Time{}, uuid.Nil)
	require.NoError(t, err, "list teachers cursor")
	require.Len(t, teachers, 1, "should have 1 teacher")
	require.Equal(t, t1.ID.String(), teachers[0].ID.String())
}

func TestStore_GetTeacherByID(t *testing.T) {
	ctx, pool := testdb.SetupIntegrationTest(t)

	q := storegen.New(pool.StdlibDB)
	s := New(q, pool)

	orgID := testdb.CreateTestOrg(ctx, t, pool)
	schoolID := testdb.CreateTestSchool(ctx, t, pool, orgID, "Test School")

	t1, err := s.CreateTeacher(ctx, schoolID, "EMP-001", "John Doe")
	require.NoError(t, err, "create teacher")

	// Get teacher by ID
	fetched, err := s.GetTeacherByID(ctx, t1.ID, schoolID)
	require.NoError(t, err, "get teacher by ID")
	require.Equal(t, t1.ID, fetched.ID)
	require.Equal(t, "EMP-001", fetched.EmployeeNumber)
	require.Equal(t, "John Doe", fetched.FullName)

	// Get teacher with wrong school ID - should not find
	_, err = s.GetTeacherByID(ctx, t1.ID, uuid.New())
	require.Error(t, err, "get teacher with wrong school should error")
}

func TestStore_GetTeacherByEmployeeNumber(t *testing.T) {
	ctx, pool := testdb.SetupIntegrationTest(t)

	q := storegen.New(pool.StdlibDB)
	s := New(q, pool)

	orgID := testdb.CreateTestOrg(ctx, t, pool)
	schoolID := testdb.CreateTestSchool(ctx, t, pool, orgID, "Test School")

	t1, err := s.CreateTeacher(ctx, schoolID, "EMP-001", "John Doe")
	require.NoError(t, err, "create teacher")

	// Get teacher by employee number
	foundID, err := s.GetTeacherByEmployeeNumber(ctx, schoolID, "EMP-001")
	require.NoError(t, err, "get teacher by employee number")
	require.Equal(t, t1.ID, foundID)

	// Get non-existent teacher by employee number
	_, err = s.GetTeacherByEmployeeNumber(ctx, schoolID, "EMP-999")
	require.Error(t, err, "get non-existent teacher should error")
}

func TestStore_UpdateTeacher(t *testing.T) {
	ctx, pool := testdb.SetupIntegrationTest(t)

	q := storegen.New(pool.StdlibDB)
	s := New(q, pool)

	orgID := testdb.CreateTestOrg(ctx, t, pool)
	schoolID := testdb.CreateTestSchool(ctx, t, pool, orgID, "Test School")

	t1, err := s.CreateTeacher(ctx, schoolID, "EMP-001", "John Doe")
	require.NoError(t, err, "create teacher")

	// Update teacher
	err = s.UpdateTeacher(ctx, t1.ID, schoolID, "EMP-001-UPDATED", "John Updated")
	require.NoError(t, err, "update teacher")

	fetched, err := s.GetTeacherByID(ctx, t1.ID, schoolID)
	require.NoError(t, err, "get updated teacher")
	require.Equal(t, "EMP-001-UPDATED", fetched.EmployeeNumber)
	require.Equal(t, "John Updated", fetched.FullName)
}

func TestStore_SoftDeleteTeacher(t *testing.T) {
	ctx, pool := testdb.SetupIntegrationTest(t)

	q := storegen.New(pool.StdlibDB)
	s := New(q, pool)

	orgID := testdb.CreateTestOrg(ctx, t, pool)
	schoolID := testdb.CreateTestSchool(ctx, t, pool, orgID, "Test School")

	t1, err := s.CreateTeacher(ctx, schoolID, "EMP-001", "John Doe")
	require.NoError(t, err, "create teacher")

	// Soft delete teacher
	err = s.SoftDeleteTeacher(ctx, t1.ID, schoolID)
	require.NoError(t, err, "soft delete teacher")

	// Teacher should not appear in list anymore
	teachers, err := s.ListTeachers(ctx, schoolID, 10, 0, "", "created_at", "desc")
	require.NoError(t, err, "list teachers after soft delete")
	require.Empty(t, teachers, "should have no teachers after soft delete")
}
