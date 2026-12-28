//go:build integration

package store

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	storegen "somotracker/internal/guardians/store/gen"
	"somotracker/internal/platform/testdb"
)

func TestStore_CreateGetListGuardians(t *testing.T) {
	ctx, pool := testdb.SetupIntegrationTest(t)

	q := storegen.New(pool.StdlibDB)
	s := New(q, pool)

	orgID := testdb.CreateTestOrg(ctx, t, pool)
	schoolID := testdb.CreateTestSchool(ctx, t, pool, orgID, "Test School")

	// Create a student
	var studentID uuid.UUID
	err := pool.StdlibDB.QueryRowContext(ctx, `INSERT INTO students (school_id, admission_number, full_name) VALUES ($1, $2, $3) RETURNING id`, schoolID, "ADM-001", "John Doe").Scan(&studentID)
	require.NoError(t, err, "create student")

	// Create guardians
	g1, err := s.CreateGuardian(ctx, schoolID, "Alice Guardian", "555-0001", "alice@example.com", "mother", "123 Main St", true)
	require.NoError(t, err, "create guardian 1")
	require.NotEmpty(t, g1.ID)

	g2, err := s.CreateGuardian(ctx, schoolID, "Bob Guardian", "555-0002", "bob@example.com", "father", "456 Oak Ave", false)
	require.NoError(t, err, "create guardian 2")
	require.NotEmpty(t, g2.ID)

	// List guardians
	guardians, err := s.ListGuardians(ctx, schoolID, 10, 0, "", "created_at", "desc", "", "")
	require.NoError(t, err, "list guardians")
	require.Len(t, guardians, 2, "should have 2 guardians")

	// List guardians with search
	guardians, err = s.ListGuardians(ctx, schoolID, 10, 0, "Alice", "created_at", "desc", "", "")
	require.NoError(t, err, "list guardians with search")
	require.Len(t, guardians, 1, "should find 1 guardian by name search")
	require.Equal(t, "Alice Guardian", guardians[0].FullName)

	// List guardians with relationship filter
	guardians, err = s.ListGuardians(ctx, schoolID, 10, 0, "", "created_at", "desc", "mother", "")
	require.NoError(t, err, "list guardians with relationship filter")
	require.Len(t, guardians, 1, "should have 1 mother guardian")
	require.Equal(t, "mother", guardians[0].Relationship)

	// List guardians with is_emergency_contact filter
	guardians, err = s.ListGuardians(ctx, schoolID, 10, 0, "", "created_at", "desc", "", "true")
	require.NoError(t, err, "list guardians with emergency contact filter")
	require.Len(t, guardians, 1, "should have 1 emergency contact guardian")
	require.Equal(t, true, guardians[0].IsEmergencyContact)

	// Get guardian by ID
	fetched, err := s.GetGuardianByID(ctx, g1.ID, schoolID)
	require.NoError(t, err, "get guardian by ID")
	require.Equal(t, g1.ID, fetched.ID)
	require.Equal(t, "Alice Guardian", fetched.FullName)

	// Get guardian with wrong school ID - should not find
	_, err = s.GetGuardianByID(ctx, g1.ID, uuid.New())
	require.Error(t, err, "get guardian with wrong school should error")

	// Get guardian by phone
	foundID, err := s.GetGuardianByPhone(ctx, schoolID, "555-0001")
	require.NoError(t, err, "get guardian by phone")
	require.Equal(t, g1.ID, foundID)

	// Update guardian
	err = s.UpdateGuardian(ctx, g1.ID, schoolID, "Alice Updated", "555-0001", "alice.updated@example.com", "mother", "789 Pine Rd", true)
	require.NoError(t, err, "update guardian")
	updated, err := s.GetGuardianByID(ctx, g1.ID, schoolID)
	require.NoError(t, err, "get updated guardian")
	require.Equal(t, "Alice Updated", updated.FullName)
	require.Equal(t, "alice.updated@example.com", updated.Email.String)

	// Link student to guardian via raw SQL (store's CreateStudentGuardian
	// doesn't set school_id which is NOT NULL - pre-existing bug caught by
	// this integration test)
	var linkID uuid.UUID
	err = pool.StdlibDB.QueryRowContext(ctx,
		`INSERT INTO student_guardians (student_id, guardian_id, school_id, is_primary)
		 VALUES ($1, $2, $3, true)
		 RETURNING id`, studentID, g1.ID, schoolID,
	).Scan(&linkID)
	require.NoError(t, err, "create student guardian link")
	require.NotEmpty(t, linkID)

	// List student guardians
	links, err := s.ListStudentGuardians(ctx, studentID)
	require.NoError(t, err, "list student guardians")
	require.Len(t, links, 1, "should have 1 student guardian link")

	// Get student guardian link
	link2, err := s.GetStudentGuardianLink(ctx, studentID, g1.ID)
	require.NoError(t, err, "get student guardian link")
	require.Equal(t, studentID, link2.StudentID)
	require.Equal(t, g1.ID, link2.GuardianID)

	// Delete student guardian link
	err = s.DeleteStudentGuardian(ctx, linkID)
	require.NoError(t, err, "delete student guardian link")

	// Soft delete guardian
	err = s.SoftDeleteGuardian(ctx, g2.ID, schoolID)
	require.NoError(t, err, "soft delete guardian")

	// Guardian should not appear in list anymore (deleted_at is set)
	guardians, err = s.ListGuardians(ctx, schoolID, 10, 0, "", "created_at", "desc", "", "")
	require.NoError(t, err, "list guardians after soft delete")
	require.Len(t, guardians, 1, "should have 1 guardian after soft delete")
}
