//go:build integration

package store

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"somotracker/internal/platform/testdb"
)

func TestStore_ListOwners(t *testing.T) {
	ctx, pool := testdb.SetupIntegrationTest(t)

	s := New(pool)

	orgID := testdb.CreateTestOrg(ctx, t, pool)
	schoolID := testdb.CreateTestSchool(ctx, t, pool, orgID, "Test School")
	userID := testdb.CreateTestUser(ctx, t, pool, orgID, "owner@example.com", "Owner User")
	testdb.CreateTestUserSchool(ctx, t, pool, orgID.String(), userID.String(), schoolID.String(), "owner")

	// List owners - should find the owner we created
	owners, err := s.ListOwners(ctx, schoolID, 10, 0, "", "created_at", "desc", "")
	require.NoError(t, err, "list owners")
	require.Len(t, owners, 1, "should have 1 owner")
	require.Equal(t, userID.String(), owners[0].ID)
	require.Equal(t, "owner@example.com", owners[0].Email)
	require.Equal(t, "owner", owners[0].Role)

	// List owners with status filter - ACTIVE should match
	owners, err = s.ListOwners(ctx, schoolID, 10, 0, "", "created_at", "desc", "ACTIVE")
	require.NoError(t, err, "list owners with status filter")
	require.Len(t, owners, 1, "should have 1 owner with ACTIVE status")

	// List owners with non-matching status filter - should be empty
	owners, err = s.ListOwners(ctx, schoolID, 10, 0, "", "created_at", "desc", "SUSPENDED")
	require.NoError(t, err, "list owners with non-matching status")
	require.Empty(t, owners, "should have no owners with SUSPENDED status")

	// List owners with search - should find by email
	owners, err = s.ListOwners(ctx, schoolID, 10, 0, "owner@example.com", "created_at", "desc", "")
	require.NoError(t, err, "list owners with search")
	require.Len(t, owners, 1, "should find owner by email search")

	// List owners with search - no match
	owners, err = s.ListOwners(ctx, schoolID, 10, 0, "nonexistent@example.com", "created_at", "desc", "")
	require.NoError(t, err, "list owners with no-match search")
	require.Empty(t, owners, "should have no owners matching nonexistent email")
}

func TestStore_ListOwnersCursor(t *testing.T) {
	ctx, pool := testdb.SetupIntegrationTest(t)

	s := New(pool)

	orgID := testdb.CreateTestOrg(ctx, t, pool)
	schoolID := testdb.CreateTestSchool(ctx, t, pool, orgID, "Test School")
	userID := testdb.CreateTestUser(ctx, t, pool, orgID, "owner@example.com", "Owner User")
	testdb.CreateTestUserSchool(ctx, t, pool, orgID.String(), userID.String(), schoolID.String(), "owner")

	// List owners with cursor pagination (zero time means no cursor filter)
	owners, err := s.ListOwnersCursor(ctx, schoolID, 10, "", "", time.Time{}, uuid.Nil)
	require.NoError(t, err, "list owners cursor")
	require.Len(t, owners, 1, "should have 1 owner")
	require.Equal(t, userID.String(), owners[0].ID)
}

func TestStore_GetOwnerByID(t *testing.T) {
	ctx, pool := testdb.SetupIntegrationTest(t)

	s := New(pool)

	orgID := testdb.CreateTestOrg(ctx, t, pool)
	schoolID := testdb.CreateTestSchool(ctx, t, pool, orgID, "Test School")
	userID := testdb.CreateTestUser(ctx, t, pool, orgID, "owner@example.com", "Owner User")
	testdb.CreateTestUserSchool(ctx, t, pool, orgID.String(), userID.String(), schoolID.String(), "owner")

	// Get owner by ID
	owner, err := s.GetOwnerByID(ctx, userID, schoolID)
	require.NoError(t, err, "get owner by ID")
	require.Equal(t, userID.String(), owner.ID)
	require.Equal(t, "owner@example.com", owner.Email)
	require.Equal(t, "owner", owner.Role)

	// Get owner with wrong school ID - should not find
	_, err = s.GetOwnerByID(ctx, userID, uuid.New())
	require.Error(t, err, "get owner with wrong school should error")
}

func TestStore_GetUserSchoolByID(t *testing.T) {
	ctx, pool := testdb.SetupIntegrationTest(t)

	s := New(pool)

	orgID := testdb.CreateTestOrg(ctx, t, pool)
	schoolID := testdb.CreateTestSchool(ctx, t, pool, orgID, "Test School")
	userID := testdb.CreateTestUser(ctx, t, pool, orgID, "owner@example.com", "Owner User")
	testdb.CreateTestUserSchool(ctx, t, pool, orgID.String(), userID.String(), schoolID.String(), "owner")

	// Get user school by ID
	us, err := s.GetUserSchoolByID(ctx, userID, schoolID)
	require.NoError(t, err, "get user school by ID")
	require.Equal(t, "owner", us.Role)
	require.Equal(t, "ACTIVE", us.Status)
}
