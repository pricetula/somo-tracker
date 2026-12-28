//go:build integration

package store

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"somotracker/internal/platform/testdb"
)

func TestStore_ListAdmins(t *testing.T) {
	ctx, pool := testdb.SetupIntegrationTest(t)

	s := New(pool)

	orgID := testdb.CreateTestOrg(ctx, t, pool)
	schoolID := testdb.CreateTestSchool(ctx, t, pool, orgID, "Test School")
	userID := testdb.CreateTestUser(ctx, t, pool, orgID, "admin@example.com", "Admin User")
	testdb.CreateTestUserSchool(ctx, t, pool, orgID.String(), userID.String(), schoolID.String(), "admin")

	// List admins - should find the admin we created
	admins, err := s.ListAdmins(ctx, schoolID, 10, 0, "", "created_at", "desc", "")
	require.NoError(t, err, "list admins")
	require.Len(t, admins, 1, "should have 1 admin")
	require.Equal(t, userID.String(), admins[0].ID)
	require.Equal(t, "admin@example.com", admins[0].Email)
	require.Equal(t, "admin", admins[0].Role)

	// List admins with status filter - ACTIVE should match
	admins, err = s.ListAdmins(ctx, schoolID, 10, 0, "", "created_at", "desc", "ACTIVE")
	require.NoError(t, err, "list admins with status filter")
	require.Len(t, admins, 1, "should have 1 admin with ACTIVE status")

	// List admins with non-matching status filter - should be empty
	admins, err = s.ListAdmins(ctx, schoolID, 10, 0, "", "created_at", "desc", "SUSPENDED")
	require.NoError(t, err, "list admins with non-matching status")
	require.Empty(t, admins, "should have no admins with SUSPENDED status")

	// List admins with search - should find by email
	admins, err = s.ListAdmins(ctx, schoolID, 10, 0, "admin@example.com", "created_at", "desc", "")
	require.NoError(t, err, "list admins with search")
	require.Len(t, admins, 1, "should find admin by email search")

	// List admins with search - no match
	admins, err = s.ListAdmins(ctx, schoolID, 10, 0, "nonexistent@example.com", "created_at", "desc", "")
	require.NoError(t, err, "list admins with no-match search")
	require.Empty(t, admins, "should have no admins matching nonexistent email")
}

func TestStore_ListAdminsCursor(t *testing.T) {
	ctx, pool := testdb.SetupIntegrationTest(t)

	s := New(pool)

	orgID := testdb.CreateTestOrg(ctx, t, pool)
	schoolID := testdb.CreateTestSchool(ctx, t, pool, orgID, "Test School")
	userID := testdb.CreateTestUser(ctx, t, pool, orgID, "admin@example.com", "Admin User")
	testdb.CreateTestUserSchool(ctx, t, pool, orgID.String(), userID.String(), schoolID.String(), "admin")

	// List admins with cursor pagination (zero time means no cursor filter)
	admins, err := s.ListAdminsCursor(ctx, schoolID, 10, "", "", time.Time{}, uuid.Nil)
	require.NoError(t, err, "list admins cursor")
	require.Len(t, admins, 1, "should have 1 admin")
	require.Equal(t, userID.String(), admins[0].ID)
}

func TestStore_GetAdminByID(t *testing.T) {
	ctx, pool := testdb.SetupIntegrationTest(t)

	s := New(pool)

	orgID := testdb.CreateTestOrg(ctx, t, pool)
	schoolID := testdb.CreateTestSchool(ctx, t, pool, orgID, "Test School")
	userID := testdb.CreateTestUser(ctx, t, pool, orgID, "admin@example.com", "Admin User")
	testdb.CreateTestUserSchool(ctx, t, pool, orgID.String(), userID.String(), schoolID.String(), "admin")

	// Get admin by ID
	admin, err := s.GetAdminByID(ctx, userID, schoolID)
	require.NoError(t, err, "get admin by ID")
	require.Equal(t, userID.String(), admin.ID)
	require.Equal(t, "admin@example.com", admin.Email)
	require.Equal(t, "admin", admin.Role)

	// Get admin with wrong school ID - should not find
	_, err = s.GetAdminByID(ctx, userID, uuid.New())
	require.Error(t, err, "get admin with wrong school should error")
}

func TestStore_GetUserSchoolByID(t *testing.T) {
	ctx, pool := testdb.SetupIntegrationTest(t)

	s := New(pool)

	orgID := testdb.CreateTestOrg(ctx, t, pool)
	schoolID := testdb.CreateTestSchool(ctx, t, pool, orgID, "Test School")
	userID := testdb.CreateTestUser(ctx, t, pool, orgID, "admin@example.com", "Admin User")
	testdb.CreateTestUserSchool(ctx, t, pool, orgID.String(), userID.String(), schoolID.String(), "admin")

	// Get user school by ID
	us, err := s.GetUserSchoolByID(ctx, userID, schoolID)
	require.NoError(t, err, "get user school by ID")
	require.Equal(t, "admin", us.Role)
	require.Equal(t, "ACTIVE", us.Status)
}
