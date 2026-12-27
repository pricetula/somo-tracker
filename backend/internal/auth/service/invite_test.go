package service

import (
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"testing"
	"time"

	"somotracker/internal/auth/store"
	storegen "somotracker/internal/auth/store/gen"
	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/logger"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// newTestInviteService creates an InviteService wired to the given store.
func newTestInviteService(s store.StoreInterface) *InviteService {
	return &InviteService{store: s, cfg: testConfig(), log: logger.Default()}
}

func mustUUID(t *testing.T) uuid.UUID {
	t.Helper()
	id, err := uuid.NewRandom()
	require.NoError(t, err)
	return id
}

func TestInviteService_CreateInvite_OwnerInvitesAdmin(t *testing.T) {
	ctx := context.Background()
	inviterID := mustUUID(t)
	schoolID := mustUUID(t)
	orgID := mustUUID(t)
	inviteID := mustUUID(t)

	inviter := storegen.User{ID: inviterID, OrganizationID: orgID, Email: "owner@example.com"}
	inviterSchool := storegen.UserSchool{Role: "owner", Status: "ACTIVE"}
	createdInvite := storegen.SchoolInvite{
		ID:             inviteID,
		OrganizationID: orgID,
		SchoolID:       schoolID,
		Email:          "teacher@example.com",
		InvitedBy:      inviterID,
		Role:           "admin",
		Token:          "abc123token",
		Status:         "pending",
		ExpiresAt:      time.Now().Add(InviteTTL),
	}

	store := &mockStore{}
	store.On("GetUserByID", ctx, inviterID).Return(inviter, nil).Once()
	store.On("GetUserSchoolByID", ctx, inviterID, schoolID).Return(&inviterSchool, nil).Once()
	store.On("GetUserByNormalizedEmail", ctx, "teacher@example.com").Return(storegen.User{}, errNoRows).Once()
	store.On("CreateSchoolInvite", ctx, orgID, schoolID, inviterID, "teacher@example.com", mock.Anything, mock.Anything, "admin", mock.Anything, mock.Anything).
		Return(createdInvite, nil).Once()

	svc := newTestInviteService(store)

	resp, err := svc.CreateInvite(ctx, inviterID, schoolID, CreateInviteRequest{
		Email: "Teacher@Example.com",
		Role:  "admin",
	})

	require.NoError(t, err)
	assert.Equal(t, inviteID.String(), resp.ID)
	assert.Equal(t, "teacher@example.com", resp.Email)
	assert.Equal(t, "admin", resp.Role)
	assert.Equal(t, "pending", resp.Status)
	assert.NotEmpty(t, resp.Token)
	assert.True(t, resp.ExpiresAt.After(time.Now()))
}

func TestInviteService_CreateInvite_AdminInvitesAdmin(t *testing.T) {
	ctx := context.Background()
	inviterID := mustUUID(t)
	schoolID := mustUUID(t)
	orgID := mustUUID(t)

	inviter := storegen.User{ID: inviterID, OrganizationID: orgID, Email: "admin@example.com"}
	inviterSchool := storegen.UserSchool{Role: "admin", Status: "ACTIVE"}

	store := &mockStore{}
	store.On("GetUserByID", ctx, inviterID).Return(inviter, nil).Once()
	store.On("GetUserSchoolByID", ctx, inviterID, schoolID).Return(&inviterSchool, nil).Once()
	store.On("GetUserByNormalizedEmail", ctx, "teacher@example.com").Return(storegen.User{}, errNoRows).Once()
	store.On("CreateSchoolInvite", ctx, orgID, schoolID, inviterID, "teacher@example.com", mock.Anything, mock.Anything, "admin", mock.Anything, mock.Anything).
		Return(storegen.SchoolInvite{}, nil).Once()

	svc := newTestInviteService(store)

	_, err := svc.CreateInvite(ctx, inviterID, schoolID, CreateInviteRequest{
		Email: "teacher@example.com",
		Role:  "admin",
	})

	require.NoError(t, err)
}

func TestInviteService_CreateInvite_AdminInvitesOwner_Forbidden(t *testing.T) {
	ctx := context.Background()
	inviterID := mustUUID(t)
	schoolID := mustUUID(t)
	orgID := mustUUID(t)

	inviter := storegen.User{ID: inviterID, OrganizationID: orgID, Email: "admin@example.com"}
	inviterSchool := storegen.UserSchool{Role: "admin", Status: "ACTIVE"}

	store := &mockStore{}
	store.On("GetUserByID", ctx, inviterID).Return(inviter, nil).Once()
	store.On("GetUserSchoolByID", ctx, inviterID, schoolID).Return(&inviterSchool, nil).Once()

	svc := newTestInviteService(store)

	_, err := svc.CreateInvite(ctx, inviterID, schoolID, CreateInviteRequest{
		Email: "owner@example.com",
		Role:  "owner",
	})

	require.Error(t, err)
	assert.Equal(t, apperr.FORBIDDEN, err.(*apperr.Error).Code)
}

func TestInviteService_CreateInvite_ViewerInvites_Forbidden(t *testing.T) {
	ctx := context.Background()
	inviterID := mustUUID(t)
	schoolID := mustUUID(t)
	orgID := mustUUID(t)

	inviter := storegen.User{ID: inviterID, OrganizationID: orgID, Email: "guardian@example.com"}
	inviterSchool := storegen.UserSchool{Role: "guardian", Status: "ACTIVE"}

	store := &mockStore{}
	store.On("GetUserByID", ctx, inviterID).Return(inviter, nil).Once()
	store.On("GetUserSchoolByID", ctx, inviterID, schoolID).Return(&inviterSchool, nil).Once()

	svc := newTestInviteService(store)

	_, err := svc.CreateInvite(ctx, inviterID, schoolID, CreateInviteRequest{
		Email: "someone@example.com",
		Role:  "teacher",
	})

	require.Error(t, err)
	assert.Equal(t, apperr.FORBIDDEN, err.(*apperr.Error).Code)
}

func TestInviteService_CreateInvite_NoActiveMembership_Forbidden(t *testing.T) {
	ctx := context.Background()
	inviterID := mustUUID(t)
	schoolID := mustUUID(t)

	inviter := storegen.User{ID: inviterID, OrganizationID: mustUUID(t), Email: "user@example.com"}

	store := &mockStore{}
	store.On("GetUserByID", ctx, inviterID).Return(inviter, nil).Once()
	store.On("GetUserSchoolByID", ctx, inviterID, schoolID).Return(&storegen.UserSchool{}, errors.New("not found")).Once()

	svc := newTestInviteService(store)

	_, err := svc.CreateInvite(ctx, inviterID, schoolID, CreateInviteRequest{
		Email: "someone@example.com",
		Role:  "teacher",
	})

	require.Error(t, err)
	assert.Equal(t, apperr.FORBIDDEN, err.(*apperr.Error).Code)
}

func TestInviteService_CreateInvite_CrossOrg_Forbidden(t *testing.T) {
	ctx := context.Background()
	inviterID := mustUUID(t)
	schoolID := mustUUID(t)
	inviterOrgID := mustUUID(t)
	targetOrgID := mustUUID(t)

	inviter := storegen.User{ID: inviterID, OrganizationID: inviterOrgID, Email: "owner@example.com"}
	inviterSchool := storegen.UserSchool{Role: "owner", Status: "ACTIVE"}
	targetUser := storegen.User{ID: mustUUID(t), OrganizationID: targetOrgID, Email: "teacher@otherorg.com"}

	store := &mockStore{}
	store.On("GetUserByID", ctx, inviterID).Return(inviter, nil).Once()
	store.On("GetUserSchoolByID", ctx, inviterID, schoolID).Return(&inviterSchool, nil).Once()
	store.On("GetUserByNormalizedEmail", ctx, "teacher@otherorg.com").Return(targetUser, nil).Once()

	svc := newTestInviteService(store)

	_, err := svc.CreateInvite(ctx, inviterID, schoolID, CreateInviteRequest{
		Email: "Teacher@OtherOrg.com",
		Role:  "teacher",
	})

	require.Error(t, err)
	assert.Equal(t, apperr.FORBIDDEN, err.(*apperr.Error).Code)
}

func TestInviteService_CreateInvite_InvalidRole(t *testing.T) {
	ctx := context.Background()
	inviterID := mustUUID(t)
	schoolID := mustUUID(t)

	store := &mockStore{}

	svc := newTestInviteService(store)

	_, err := svc.CreateInvite(ctx, inviterID, schoolID, CreateInviteRequest{
		Email: "someone@example.com",
		Role:  "superadmin",
	})

	require.Error(t, err)
	assert.Equal(t, apperr.INVALID_REQUEST, err.(*apperr.Error).Code)
}

func TestInviteService_AcceptInvite_HappyPath(t *testing.T) {
	ctx := context.Background()
	userID := mustUUID(t)
	inviteID := mustUUID(t)
	orgID := mustUUID(t)
	schoolID := mustUUID(t)

	invite := storegen.SchoolInvite{
		ID:             inviteID,
		OrganizationID: orgID,
		SchoolID:       schoolID,
		Email:          "newuser@example.com",
		Role:           "teacher",
		Status:         "pending",
		ExpiresAt:      time.Now().Add(time.Hour),
	}
	user := storegen.User{ID: userID, OrganizationID: orgID, Email: "NewUser@Example.com"}

	store := &mockStore{}
	store.On("GetSchoolInviteByToken", ctx, "valid-token").Return(invite, nil).Once()
	store.On("GetUserByID", ctx, userID).Return(user, nil).Once()
	// No existing membership: GetUserSchoolByID returns "not found" error
	store.On("GetUserSchoolByID", ctx, userID, schoolID).Return(nil, sql.ErrNoRows).Once()
	store.On("BeginTx", ctx).Return(nil, nil).Once()
	store.On("WithTx", mock.Anything).Return(store).Once()
	store.On("CreateUserSchool", ctx, orgID, userID, schoolID, "teacher").Return(storegen.UserSchool{}, nil).Once()
	store.On("AcceptSchoolInvite", ctx, inviteID).Return(mockResult{Rows: 1}, nil).Once()

	svc := newTestInviteService(store)

	resp, err := svc.AcceptInvite(ctx, userID, AcceptInviteRequest{Token: "valid-token"})

	require.NoError(t, err)
	assert.Equal(t, schoolID.String(), resp.SchoolID)
	assert.Equal(t, "teacher", resp.Role)
}

func TestInviteService_AcceptInvite_SetsUserName(t *testing.T) {
	ctx := context.Background()
	userID := mustUUID(t)
	inviteID := mustUUID(t)
	orgID := mustUUID(t)
	schoolID := mustUUID(t)

	invite := storegen.SchoolInvite{
		ID:             inviteID,
		OrganizationID: orgID,
		SchoolID:       schoolID,
		Email:          "newuser@example.com",
		FirstName:      sql.NullString{String: "John", Valid: true},
		LastName:       sql.NullString{String: "Doe", Valid: true},
		Role:           "teacher",
		Status:         "pending",
		ExpiresAt:      time.Now().Add(time.Hour),
	}
	user := storegen.User{ID: userID, OrganizationID: orgID, Email: "NewUser@Example.com"}

	store := &mockStore{}
	store.On("GetSchoolInviteByToken", ctx, "valid-token").Return(invite, nil).Once()
	store.On("GetUserByID", ctx, userID).Return(user, nil).Once()
	store.On("GetUserSchoolByID", ctx, userID, schoolID).Return(nil, sql.ErrNoRows).Once()
	store.On("BeginTx", ctx).Return(nil, nil).Once()
	store.On("WithTx", mock.Anything).Return(store).Once()
	store.On("CreateUserSchool", ctx, orgID, userID, schoolID, "teacher").Return(storegen.UserSchool{}, nil).Once()
	store.On("UpdateUser", ctx, userID, "John Doe").Return(nil).Once()
	store.On("AcceptSchoolInvite", ctx, inviteID).Return(mockResult{Rows: 1}, nil).Once()

	svc := newTestInviteService(store)

	resp, err := svc.AcceptInvite(ctx, userID, AcceptInviteRequest{Token: "valid-token"})

	require.NoError(t, err)
	assert.Equal(t, schoolID.String(), resp.SchoolID)
	assert.Equal(t, "teacher", resp.Role)
	store.AssertExpectations(t)
}

func TestInviteService_AcceptInvite_Expired(t *testing.T) {
	ctx := context.Background()
	userID := mustUUID(t)

	invite := storegen.SchoolInvite{
		ID:        mustUUID(t),
		Email:     "user@example.com",
		Role:      "teacher",
		Status:    "pending",
		ExpiresAt: time.Now().Add(-time.Hour), // expired
	}

	store := &mockStore{}
	store.On("GetSchoolInviteByToken", ctx, "expired-token").Return(invite, nil).Once()

	svc := newTestInviteService(store)

	_, err := svc.AcceptInvite(ctx, userID, AcceptInviteRequest{Token: "expired-token"})

	require.Error(t, err)
	assert.Equal(t, apperr.INVALID_REQUEST, err.(*apperr.Error).Code)
}

func TestInviteService_AcceptInvite_EmailMismatch_Forbidden(t *testing.T) {
	ctx := context.Background()
	userID := mustUUID(t)

	invite := storegen.SchoolInvite{
		ID:        mustUUID(t),
		Email:     "invited@example.com",
		Role:      "teacher",
		Status:    "pending",
		ExpiresAt: time.Now().Add(time.Hour),
	}
	user := storegen.User{ID: userID, Email: "different@example.com"}

	store := &mockStore{}
	store.On("GetSchoolInviteByToken", ctx, "token").Return(invite, nil).Once()
	store.On("GetUserByID", ctx, userID).Return(user, nil).Once()

	svc := newTestInviteService(store)

	_, err := svc.AcceptInvite(ctx, userID, AcceptInviteRequest{Token: "token"})

	require.Error(t, err)
	assert.Equal(t, apperr.FORBIDDEN, err.(*apperr.Error).Code)
}

func TestInviteService_AcceptInvite_NotFound(t *testing.T) {
	ctx := context.Background()
	userID := mustUUID(t)

	store := &mockStore{}
	store.On("GetSchoolInviteByToken", ctx, "unknown-token").Return(storegen.SchoolInvite{}, errNoRows).Once()

	svc := newTestInviteService(store)

	_, err := svc.AcceptInvite(ctx, userID, AcceptInviteRequest{Token: "unknown-token"})

	require.Error(t, err)
	assert.Equal(t, apperr.NOT_FOUND, err.(*apperr.Error).Code)
}

func TestInviteService_AcceptInvite_AlreadyMember(t *testing.T) {
	ctx := context.Background()
	userID := mustUUID(t)
	inviteID := mustUUID(t)
	orgID := mustUUID(t)
	schoolID := mustUUID(t)

	invite := storegen.SchoolInvite{
		ID:             inviteID,
		OrganizationID: orgID,
		SchoolID:       schoolID,
		Email:          "user@example.com",
		Role:           "teacher",
		Status:         "pending",
		ExpiresAt:      time.Now().Add(time.Hour),
	}
	user := storegen.User{ID: userID, OrganizationID: orgID, Email: "User@Example.com"}
	existingMembership := storegen.UserSchool{Status: "ACTIVE"}

	store := &mockStore{}
	store.On("GetSchoolInviteByToken", ctx, "token").Return(invite, nil).Once()
	store.On("GetUserByID", ctx, userID).Return(user, nil).Once()
	store.On("GetUserSchoolByID", ctx, userID, schoolID).Return(&existingMembership, nil).Once()

	svc := newTestInviteService(store)

	_, err := svc.AcceptInvite(ctx, userID, AcceptInviteRequest{Token: "token"})

	require.Error(t, err)
	assert.Equal(t, apperr.INVALID_REQUEST, err.(*apperr.Error).Code)
}

func TestInviteService_AcceptInvite_SchoolNotActive(t *testing.T) {
	ctx := context.Background()
	userID := mustUUID(t)
	inviteID := mustUUID(t)
	orgID := mustUUID(t)
	schoolID := mustUUID(t)

	invite := storegen.SchoolInvite{
		ID:             inviteID,
		OrganizationID: orgID,
		SchoolID:       schoolID,
		Email:          "user@example.com",
		Role:           "teacher",
		Status:         "pending",
		ExpiresAt:      time.Now().Add(time.Hour),
	}
	user := storegen.User{ID: userID, OrganizationID: orgID, Email: "User@Example.com"}

	store := &mockStore{}
	store.On("GetSchoolInviteByToken", ctx, "token").Return(invite, nil).Once()
	store.On("GetUserByID", ctx, userID).Return(user, nil).Once()
	// School is SUSPENDED
	store.On("GetUserSchoolByID", ctx, userID, schoolID).Return(nil, sql.ErrNoRows).Once()

	svc := newTestInviteService(store)
	// Override the school status lookup to return SUSPENDED
	svc.getSchoolStatus = func(ctx context.Context, id uuid.UUID) (string, error) {
		return "SUSPENDED", nil
	}

	_, err := svc.AcceptInvite(ctx, userID, AcceptInviteRequest{Token: "token"})

	require.Error(t, err)
	assert.Equal(t, apperr.FORBIDDEN, err.(*apperr.Error).Code)
}

func TestInviteService_AcceptInvite_ConcurrentAccept(t *testing.T) {
	ctx := context.Background()
	userID := mustUUID(t)
	inviteID := mustUUID(t)
	orgID := mustUUID(t)
	schoolID := mustUUID(t)

	invite := storegen.SchoolInvite{
		ID:             inviteID,
		OrganizationID: orgID,
		SchoolID:       schoolID,
		Email:          "user@example.com",
		Role:           "teacher",
		Status:         "pending",
		ExpiresAt:      time.Now().Add(time.Hour),
	}
	user := storegen.User{ID: userID, OrganizationID: orgID, Email: "User@Example.com"}

	store := &mockStore{}
	store.On("GetSchoolInviteByToken", ctx, "token").Return(invite, nil).Once()
	store.On("GetUserByID", ctx, userID).Return(user, nil).Once()
	store.On("GetUserSchoolByID", ctx, userID, schoolID).Return(nil, sql.ErrNoRows).Once()
	store.On("BeginTx", ctx).Return(nil, nil).Once()
	store.On("WithTx", mock.Anything).Return(store).Once()
	store.On("CreateUserSchool", ctx, orgID, userID, schoolID, "teacher").Return(storegen.UserSchool{}, nil).Once()
	// RowsAffected == 0 means another request already accepted this invite
	store.On("AcceptSchoolInvite", ctx, inviteID).Return(mockResult{Rows: 0}, nil).Once()

	svc := newTestInviteService(store)

	_, err := svc.AcceptInvite(ctx, userID, AcceptInviteRequest{Token: "token"})

	require.Error(t, err)
	assert.Equal(t, apperr.INVALID_REQUEST, err.(*apperr.Error).Code)
}

func TestInviteService_RescindInvite_InviterRescindsOwn(t *testing.T) {
	ctx := context.Background()
	inviterID := mustUUID(t)
	inviteID := mustUUID(t)
	schoolID := mustUUID(t)

	invite := storegen.SchoolInvite{
		ID:        inviteID,
		SchoolID:  schoolID,
		InvitedBy: inviterID,
		Email:     "someone@example.com",
		Role:      "teacher",
		Status:    "pending",
	}

	store := &mockStore{}
	store.On("GetSchoolInviteByID", ctx, inviteID).Return(invite, nil).Once()
	store.On("RescindSchoolInvite", ctx, inviteID).Return(nil).Once()

	svc := newTestInviteService(store)

	err := svc.RescindInvite(ctx, inviterID, inviteID)

	require.NoError(t, err)
}

func TestInviteService_RescindInvite_OwnerRescindsOthers(t *testing.T) {
	ctx := context.Background()
	inviterID := mustUUID(t)      // the person calling rescind (owner)
	otherInviterID := mustUUID(t) // the original invite creator
	inviteID := mustUUID(t)
	schoolID := mustUUID(t)

	invite := storegen.SchoolInvite{
		ID:        inviteID,
		SchoolID:  schoolID,
		InvitedBy: otherInviterID,
		Email:     "someone@example.com",
		Role:      "teacher",
		Status:    "pending",
	}
	ownerMembership := storegen.UserSchool{Role: "owner", Status: "ACTIVE"}

	store := &mockStore{}
	store.On("GetSchoolInviteByID", ctx, inviteID).Return(invite, nil).Once()
	store.On("GetUserSchoolByID", ctx, inviterID, schoolID).Return(&ownerMembership, nil).Once()
	store.On("RescindSchoolInvite", ctx, inviteID).Return(nil).Once()

	svc := newTestInviteService(store)

	err := svc.RescindInvite(ctx, inviterID, inviteID)

	require.NoError(t, err)
}

func TestInviteService_RescindInvite_NonOwnerNonInviter_Forbidden(t *testing.T) {
	ctx := context.Background()
	callerID := mustUUID(t)
	otherInviterID := mustUUID(t)
	inviteID := mustUUID(t)
	schoolID := mustUUID(t)

	invite := storegen.SchoolInvite{
		ID:        inviteID,
		SchoolID:  schoolID,
		InvitedBy: otherInviterID,
		Email:     "someone@example.com",
		Role:      "teacher",
		Status:    "pending",
	}
	guardianMembership := storegen.UserSchool{Role: "guardian", Status: "ACTIVE"}

	store := &mockStore{}
	store.On("GetSchoolInviteByID", ctx, inviteID).Return(invite, nil).Once()
	store.On("GetUserSchoolByID", ctx, callerID, schoolID).Return(&guardianMembership, nil).Once()

	svc := newTestInviteService(store)

	err := svc.RescindInvite(ctx, callerID, inviteID)

	require.Error(t, err)
	assert.Equal(t, apperr.FORBIDDEN, err.(*apperr.Error).Code)
}

func TestInviteService_RescindInvite_AlreadyAccepted(t *testing.T) {
	ctx := context.Background()
	inviterID := mustUUID(t)
	inviteID := mustUUID(t)

	invite := storegen.SchoolInvite{
		ID:        inviteID,
		InvitedBy: inviterID,
		Email:     "someone@example.com",
		Role:      "teacher",
		Status:    "accepted",
	}

	store := &mockStore{}
	store.On("GetSchoolInviteByID", ctx, inviteID).Return(invite, nil).Once()

	svc := newTestInviteService(store)

	err := svc.RescindInvite(ctx, inviterID, inviteID)

	require.Error(t, err)
	assert.Equal(t, apperr.INVALID_REQUEST, err.(*apperr.Error).Code)
}

func TestInviteService_RescindInvite_NotFound(t *testing.T) {
	ctx := context.Background()
	inviterID := mustUUID(t)
	inviteID := mustUUID(t)

	store := &mockStore{}
	store.On("GetSchoolInviteByID", ctx, inviteID).Return(storegen.SchoolInvite{}, errNoRows).Once()

	svc := newTestInviteService(store)

	err := svc.RescindInvite(ctx, inviterID, inviteID)

	require.Error(t, err)
	assert.Equal(t, apperr.NOT_FOUND, err.(*apperr.Error).Code)
}

func TestInviteService_CreateInvite_GetUserByIDError(t *testing.T) {
	ctx := context.Background()
	inviterID := mustUUID(t)
	schoolID := mustUUID(t)

	store := &mockStore{}
	store.On("GetUserByID", ctx, inviterID).Return(storegen.User{}, errors.New("db connection error")).Once()

	svc := newTestInviteService(store)

	_, err := svc.CreateInvite(ctx, inviterID, schoolID, CreateInviteRequest{
		Email: "someone@example.com",
		Role:  "teacher",
	})

	require.Error(t, err)
	assert.Equal(t, apperr.NOT_FOUND, err.(*apperr.Error).Code)
}

func TestInviteService_CreateInvite_GetUserSchoolByIDError(t *testing.T) {
	ctx := context.Background()
	inviterID := mustUUID(t)
	schoolID := mustUUID(t)
	orgID := mustUUID(t)

	inviter := storegen.User{ID: inviterID, OrganizationID: orgID, Email: "owner@example.com"}

	store := &mockStore{}
	store.On("GetUserByID", ctx, inviterID).Return(inviter, nil).Once()
	store.On("GetUserSchoolByID", ctx, inviterID, schoolID).Return(nil, errors.New("db connection error")).Once()

	svc := newTestInviteService(store)

	_, err := svc.CreateInvite(ctx, inviterID, schoolID, CreateInviteRequest{
		Email: "someone@example.com",
		Role:  "teacher",
	})

	require.Error(t, err)
	assert.Equal(t, apperr.FORBIDDEN, err.(*apperr.Error).Code)
}

func TestInviteService_CreateInvite_CreateSchoolInviteError(t *testing.T) {
	ctx := context.Background()
	inviterID := mustUUID(t)
	schoolID := mustUUID(t)
	orgID := mustUUID(t)

	inviter := storegen.User{ID: inviterID, OrganizationID: orgID, Email: "owner@example.com"}
	inviterSchool := storegen.UserSchool{Role: "owner", Status: "ACTIVE"}

	store := &mockStore{}
	store.On("GetUserByID", ctx, inviterID).Return(inviter, nil).Once()
	store.On("GetUserSchoolByID", ctx, inviterID, schoolID).Return(&inviterSchool, nil).Once()
	store.On("GetUserByNormalizedEmail", ctx, "someone@example.com").Return(storegen.User{}, errNoRows).Once()
	store.On("CreateSchoolInvite", ctx, orgID, schoolID, inviterID, "someone@example.com", mock.Anything, mock.Anything, "teacher", mock.Anything, mock.Anything).
		Return(storegen.SchoolInvite{}, errors.New("db connection error")).Once()

	svc := newTestInviteService(store)

	_, err := svc.CreateInvite(ctx, inviterID, schoolID, CreateInviteRequest{
		Email: "someone@example.com",
		Role:  "teacher",
	})

	require.Error(t, err)
	assert.Equal(t, apperr.INTERNAL_ERROR, err.(*apperr.Error).Code)
}

func TestInviteService_AcceptInvite_GetUserByIDError(t *testing.T) {
	ctx := context.Background()
	userID := mustUUID(t)

	invite := storegen.SchoolInvite{
		ID:        mustUUID(t),
		Email:     "user@example.com",
		Role:      "teacher",
		Status:    "pending",
		ExpiresAt: time.Now().Add(time.Hour),
	}

	store := &mockStore{}
	store.On("GetSchoolInviteByToken", ctx, "token").Return(invite, nil).Once()
	store.On("GetUserByID", ctx, userID).Return(storegen.User{}, errors.New("db connection error")).Once()

	svc := newTestInviteService(store)

	_, err := svc.AcceptInvite(ctx, userID, AcceptInviteRequest{Token: "token"})

	require.Error(t, err)
	assert.Equal(t, apperr.NOT_FOUND, err.(*apperr.Error).Code)
}

func TestInviteService_AcceptInvite_SchoolStatusLookupError(t *testing.T) {
	ctx := context.Background()
	userID := mustUUID(t)
	inviteID := mustUUID(t)
	orgID := mustUUID(t)
	schoolID := mustUUID(t)

	invite := storegen.SchoolInvite{
		ID:             inviteID,
		OrganizationID: orgID,
		SchoolID:       schoolID,
		Email:          "user@example.com",
		Role:           "teacher",
		Status:         "pending",
		ExpiresAt:      time.Now().Add(time.Hour),
	}
	user := storegen.User{ID: userID, OrganizationID: orgID, Email: "User@Example.com"}

	store := &mockStore{}
	store.On("GetSchoolInviteByToken", ctx, "token").Return(invite, nil).Once()
	store.On("GetUserByID", ctx, userID).Return(user, nil).Once()
	store.On("GetUserSchoolByID", ctx, userID, schoolID).Return(nil, sql.ErrNoRows).Once()

	svc := newTestInviteService(store)
	svc.getSchoolStatus = func(ctx context.Context, id uuid.UUID) (string, error) {
		return "", errors.New("school service unavailable")
	}

	_, err := svc.AcceptInvite(ctx, userID, AcceptInviteRequest{Token: "token"})

	require.Error(t, err)
	assert.Equal(t, apperr.INTERNAL_ERROR, err.(*apperr.Error).Code)
}

func TestInviteService_AcceptInvite_BeginTxError(t *testing.T) {
	ctx := context.Background()
	userID := mustUUID(t)
	inviteID := mustUUID(t)
	orgID := mustUUID(t)
	schoolID := mustUUID(t)

	invite := storegen.SchoolInvite{
		ID:             inviteID,
		OrganizationID: orgID,
		SchoolID:       schoolID,
		Email:          "user@example.com",
		Role:           "teacher",
		Status:         "pending",
		ExpiresAt:      time.Now().Add(time.Hour),
	}
	user := storegen.User{ID: userID, OrganizationID: orgID, Email: "User@Example.com"}

	store := &mockStore{}
	store.On("GetSchoolInviteByToken", ctx, "token").Return(invite, nil).Once()
	store.On("GetUserByID", ctx, userID).Return(user, nil).Once()
	store.On("GetUserSchoolByID", ctx, userID, schoolID).Return(nil, sql.ErrNoRows).Once()
	store.On("BeginTx", ctx).Return(nil, errors.New("db connection error")).Once()

	svc := newTestInviteService(store)

	_, err := svc.AcceptInvite(ctx, userID, AcceptInviteRequest{Token: "token"})

	require.Error(t, err)
	assert.Equal(t, apperr.INTERNAL_ERROR, err.(*apperr.Error).Code)
}

func TestInviteService_AcceptInvite_CreateUserSchoolError(t *testing.T) {
	ctx := context.Background()
	userID := mustUUID(t)
	inviteID := mustUUID(t)
	orgID := mustUUID(t)
	schoolID := mustUUID(t)

	invite := storegen.SchoolInvite{
		ID:             inviteID,
		OrganizationID: orgID,
		SchoolID:       schoolID,
		Email:          "user@example.com",
		Role:           "teacher",
		Status:         "pending",
		ExpiresAt:      time.Now().Add(time.Hour),
	}
	user := storegen.User{ID: userID, OrganizationID: orgID, Email: "User@Example.com"}

	store := &mockStore{}
	store.On("GetSchoolInviteByToken", ctx, "token").Return(invite, nil).Once()
	store.On("GetUserByID", ctx, userID).Return(user, nil).Once()
	store.On("GetUserSchoolByID", ctx, userID, schoolID).Return(nil, sql.ErrNoRows).Once()
	store.On("BeginTx", ctx).Return(nil, nil).Once()
	store.On("WithTx", mock.Anything).Return(store).Once()
	store.On("CreateUserSchool", ctx, orgID, userID, schoolID, "teacher").Return(storegen.UserSchool{}, errors.New("db connection error")).Once()

	svc := newTestInviteService(store)

	_, err := svc.AcceptInvite(ctx, userID, AcceptInviteRequest{Token: "token"})

	require.Error(t, err)
	assert.Equal(t, apperr.INTERNAL_ERROR, err.(*apperr.Error).Code)
}

func TestInviteService_RescindInvite_GetSchoolInviteByIDError(t *testing.T) {
	ctx := context.Background()
	inviterID := mustUUID(t)
	inviteID := mustUUID(t)

	store := &mockStore{}
	store.On("GetSchoolInviteByID", ctx, inviteID).Return(storegen.SchoolInvite{}, errors.New("db connection error")).Once()

	svc := newTestInviteService(store)

	err := svc.RescindInvite(ctx, inviterID, inviteID)

	require.Error(t, err)
	assert.Equal(t, apperr.INTERNAL_ERROR, err.(*apperr.Error).Code)
}

// mockInviteEmailSender is a testify-based mock for InviteEmailSender.
type mockInviteEmailSender struct {
	mock.Mock
}

func (m *mockInviteEmailSender) SendInvite(ctx context.Context, email, token, inviterEmail, acceptURL string) error {
	args := m.Called(ctx, email, token, inviterEmail, acceptURL)
	return args.Error(0)
}

// compile-time check
var _ InviteEmailSender = (*mockInviteEmailSender)(nil)

func TestInviteService_CreateInvite_SendsEmail(t *testing.T) {
	ctx := context.Background()
	inviterID := mustUUID(t)
	schoolID := mustUUID(t)
	orgID := mustUUID(t)
	inviteID := mustUUID(t)

	inviter := storegen.User{ID: inviterID, OrganizationID: orgID, Email: "owner@example.com"}
	inviterSchool := storegen.UserSchool{Role: "owner", Status: "ACTIVE"}
	createdInvite := storegen.SchoolInvite{
		ID:             inviteID,
		OrganizationID: orgID,
		SchoolID:       schoolID,
		Email:          "teacher@example.com",
		InvitedBy:      inviterID,
		Role:           "teacher",
		Token:          "invite-token-123",
		Status:         "pending",
		ExpiresAt:      time.Now().Add(InviteTTL),
	}

	emailSender := &mockInviteEmailSender{}
	emailSender.On("SendInvite", ctx, "teacher@example.com", mock.Anything, "owner@example.com", mock.Anything).Return(nil).Once()

	store := &mockStore{}
	store.On("GetUserByID", ctx, inviterID).Return(inviter, nil).Once()
	store.On("GetUserSchoolByID", ctx, inviterID, schoolID).Return(&inviterSchool, nil).Once()
	store.On("GetUserByNormalizedEmail", ctx, "teacher@example.com").Return(storegen.User{}, errNoRows).Once()
	store.On("CreateSchoolInvite", ctx, orgID, schoolID, inviterID, "teacher@example.com", mock.Anything, mock.Anything, "teacher", mock.Anything, mock.Anything).
		Return(createdInvite, nil).Once()

	cfg := testConfig()
	cfg.AppURL = "https://app.example.com"

	svc := newTestInviteService(store)
	svc.cfg = cfg
	svc.WithInviteEmailSender(emailSender)

	resp, err := svc.CreateInvite(ctx, inviterID, schoolID, CreateInviteRequest{
		Email: "teacher@example.com",
		Role:  "teacher",
	})

	require.NoError(t, err)
	assert.Equal(t, "teacher@example.com", resp.Email)
	assert.NotEmpty(t, resp.Token)
	emailSender.AssertExpectations(t)
}

func TestInviteService_CreateInvite_EmailFailureDoesNotFailInvite(t *testing.T) {
	ctx := context.Background()
	inviterID := mustUUID(t)
	schoolID := mustUUID(t)
	orgID := mustUUID(t)
	inviteID := mustUUID(t)

	inviter := storegen.User{ID: inviterID, OrganizationID: orgID, Email: "owner@example.com"}
	inviterSchool := storegen.UserSchool{Role: "owner", Status: "ACTIVE"}
	createdInvite := storegen.SchoolInvite{
		ID:             inviteID,
		OrganizationID: orgID,
		SchoolID:       schoolID,
		Email:          "teacher@example.com",
		InvitedBy:      inviterID,
		Role:           "teacher",
		Token:          "invite-token-123",
		Status:         "pending",
		ExpiresAt:      time.Now().Add(InviteTTL),
	}

	emailSender := &mockInviteEmailSender{}
	emailSender.On("SendInvite", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(errors.New("brevo API error")).Once()

	store := &mockStore{}
	store.On("GetUserByID", ctx, inviterID).Return(inviter, nil).Once()
	store.On("GetUserSchoolByID", ctx, inviterID, schoolID).Return(&inviterSchool, nil).Once()
	store.On("GetUserByNormalizedEmail", ctx, "teacher@example.com").Return(storegen.User{}, errNoRows).Once()
	store.On("CreateSchoolInvite", ctx, orgID, schoolID, inviterID, "teacher@example.com", mock.Anything, mock.Anything, "teacher", mock.Anything, mock.Anything).
		Return(createdInvite, nil).Once()

	cfg := testConfig()
	cfg.AppURL = "https://app.example.com"

	svc := newTestInviteService(store)
	svc.cfg = cfg
	svc.WithInviteEmailSender(emailSender)

	// Email failure should NOT fail the invite creation
	resp, err := svc.CreateInvite(ctx, inviterID, schoolID, CreateInviteRequest{
		Email: "teacher@example.com",
		Role:  "teacher",
	})

	require.NoError(t, err)
	assert.Equal(t, "teacher@example.com", resp.Email)
	assert.NotEmpty(t, resp.Token)
}

func TestInviteService_CreateInvite_NoEmailSender_SkipsEmail(t *testing.T) {
	ctx := context.Background()
	inviterID := mustUUID(t)
	schoolID := mustUUID(t)
	orgID := mustUUID(t)
	inviteID := mustUUID(t)

	inviter := storegen.User{ID: inviterID, OrganizationID: orgID, Email: "owner@example.com"}
	inviterSchool := storegen.UserSchool{Role: "owner", Status: "ACTIVE"}
	createdInvite := storegen.SchoolInvite{
		ID:             inviteID,
		OrganizationID: orgID,
		SchoolID:       schoolID,
		Email:          "teacher@example.com",
		InvitedBy:      inviterID,
		Role:           "teacher",
		Token:          "invite-token-123",
		Status:         "pending",
		ExpiresAt:      time.Now().Add(InviteTTL),
	}

	store := &mockStore{}
	store.On("GetUserByID", ctx, inviterID).Return(inviter, nil).Once()
	store.On("GetUserSchoolByID", ctx, inviterID, schoolID).Return(&inviterSchool, nil).Once()
	store.On("GetUserByNormalizedEmail", ctx, "teacher@example.com").Return(storegen.User{}, errNoRows).Once()
	store.On("CreateSchoolInvite", ctx, orgID, schoolID, inviterID, "teacher@example.com", mock.Anything, mock.Anything, "teacher", mock.Anything, mock.Anything).
		Return(createdInvite, nil).Once()

	// No email sender configured, AppURL empty
	svc := newTestInviteService(store)

	resp, err := svc.CreateInvite(ctx, inviterID, schoolID, CreateInviteRequest{
		Email: "teacher@example.com",
		Role:  "teacher",
	})

	require.NoError(t, err)
	assert.Equal(t, "teacher@example.com", resp.Email)
	assert.Equal(t, "invite-token-123", resp.Token)
}

func TestInviteService_CreateInvite_EmptyAppURL_SkipsEmail(t *testing.T) {
	ctx := context.Background()
	inviterID := mustUUID(t)
	schoolID := mustUUID(t)
	orgID := mustUUID(t)
	inviteID := mustUUID(t)

	inviter := storegen.User{ID: inviterID, OrganizationID: orgID, Email: "owner@example.com"}
	inviterSchool := storegen.UserSchool{Role: "owner", Status: "ACTIVE"}
	createdInvite := storegen.SchoolInvite{
		ID:             inviteID,
		OrganizationID: orgID,
		SchoolID:       schoolID,
		Email:          "teacher@example.com",
		InvitedBy:      inviterID,
		Role:           "teacher",
		Token:          "invite-token-123",
		Status:         "pending",
		ExpiresAt:      time.Now().Add(InviteTTL),
	}

	emailSender := &mockInviteEmailSender{}
	// SendInvite should NOT be called
	emailSender.On("SendInvite", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil).Times(0)

	store := &mockStore{}
	store.On("GetUserByID", ctx, inviterID).Return(inviter, nil).Once()
	store.On("GetUserSchoolByID", ctx, inviterID, schoolID).Return(&inviterSchool, nil).Once()
	store.On("GetUserByNormalizedEmail", ctx, "teacher@example.com").Return(storegen.User{}, errNoRows).Once()
	store.On("CreateSchoolInvite", ctx, orgID, schoolID, inviterID, "teacher@example.com", mock.Anything, mock.Anything, "teacher", mock.Anything, mock.Anything).
		Return(createdInvite, nil).Once()

	cfg := testConfig()
	// AppURL is intentionally empty — no email should be sent

	svc := newTestInviteService(store)
	svc.cfg = cfg
	svc.WithInviteEmailSender(emailSender)

	resp, err := svc.CreateInvite(ctx, inviterID, schoolID, CreateInviteRequest{
		Email: "teacher@example.com",
		Role:  "teacher",
	})

	require.NoError(t, err)
	assert.Equal(t, "teacher@example.com", resp.Email)
	assert.NotEmpty(t, resp.Token)
	// No email should have been sent because AppURL is empty
	emailSender.AssertNotCalled(t, "SendInvite")
}

func TestInviteService_ListInvites_HappyPath(t *testing.T) {
	ctx := context.Background()
	schoolID := mustUUID(t)

	invite1 := storegen.ListSchoolInvitesRow{
		ID:         mustUUID(t),
		SchoolID:   schoolID,
		Email:      "teacher1@example.com",
		Role:       "teacher",
		Status:     "pending",
		ExpiresAt:  time.Now().Add(InviteTTL),
		CreatedAt:  time.Now().Add(-time.Hour),
		AcceptedAt: sql.NullTime{},
	}
	invite2 := storegen.ListSchoolInvitesRow{
		ID:         mustUUID(t),
		SchoolID:   schoolID,
		Email:      "teacher2@example.com",
		Role:       "admin",
		Status:     "pending",
		ExpiresAt:  time.Now().Add(InviteTTL),
		CreatedAt:  time.Now(),
		AcceptedAt: sql.NullTime{},
	}

	store := &mockStore{}
	store.On("ListSchoolInvites", ctx, schoolID, "", "", time.Time{}, uuid.Nil, int32(21)).
		Return([]storegen.ListSchoolInvitesRow{invite1, invite2}, nil).Once()

	svc := newTestInviteService(store)

	resp, err := svc.ListInvites(ctx, schoolID, ListInvitesRequest{
		Limit: 20,
	})

	require.NoError(t, err)
	require.Len(t, resp.Data, 2)
	assert.Equal(t, "teacher1@example.com", resp.Data[0].Email)
	assert.Equal(t, "teacher2@example.com", resp.Data[1].Email)
	assert.False(t, resp.HasMore)
	assert.Empty(t, resp.NextCursor)
}

func TestInviteService_ListInvites_WithCursor(t *testing.T) {
	ctx := context.Background()
	schoolID := mustUUID(t)
	cursorCreatedAt := time.Now().Add(-24 * time.Hour)
	cursorID := mustUUID(t)

	invite := storegen.ListSchoolInvitesRow{
		ID:         mustUUID(t),
		SchoolID:   schoolID,
		Email:      "teacher@example.com",
		Role:       "teacher",
		Status:     "pending",
		ExpiresAt:  time.Now().Add(InviteTTL),
		CreatedAt:  cursorCreatedAt.Add(-time.Hour),
		AcceptedAt: sql.NullTime{},
	}

	store := &mockStore{}
	store.On("ListSchoolInvites", ctx, schoolID, "", "", mock.Anything, cursorID, int32(11)).
		Return([]storegen.ListSchoolInvitesRow{invite}, nil).Once()

	svc := newTestInviteService(store)

	cursorPayload := cursorCreatedAt.UTC().Format(time.RFC3339) + "|" + cursorID.String()
	cursor := base64.StdEncoding.EncodeToString([]byte(cursorPayload))

	resp, err := svc.ListInvites(ctx, schoolID, ListInvitesRequest{
		Limit:  10,
		Cursor: cursor,
	})

	require.NoError(t, err)
	require.Len(t, resp.Data, 1)
	assert.Equal(t, "teacher@example.com", resp.Data[0].Email)
}

func TestInviteService_ListInvites_WithStatusFilter(t *testing.T) {
	ctx := context.Background()
	schoolID := mustUUID(t)

	store := &mockStore{}
	store.On("ListSchoolInvites", ctx, schoolID, "pending", "", time.Time{}, uuid.Nil, int32(51)).
		Return([]storegen.ListSchoolInvitesRow{}, nil).Once()

	svc := newTestInviteService(store)

	resp, err := svc.ListInvites(ctx, schoolID, ListInvitesRequest{
		Limit:  50,
		Status: "pending",
	})

	require.NoError(t, err)
	assert.Empty(t, resp.Data)
	assert.False(t, resp.HasMore)
}

func TestInviteService_ListInvites_WithSearch(t *testing.T) {
	ctx := context.Background()
	schoolID := mustUUID(t)

	store := &mockStore{}
	store.On("ListSchoolInvites", ctx, schoolID, "", "teacher@example.com", time.Time{}, uuid.Nil, int32(51)).
		Return([]storegen.ListSchoolInvitesRow{}, nil).Once()

	svc := newTestInviteService(store)

	resp, err := svc.ListInvites(ctx, schoolID, ListInvitesRequest{
		Limit:  50,
		Search: "teacher@example.com",
	})

	require.NoError(t, err)
	assert.Empty(t, resp.Data)
}

func TestInviteService_ListInvites_HasMore(t *testing.T) {
	ctx := context.Background()
	schoolID := mustUUID(t)

	invites := make([]storegen.ListSchoolInvitesRow, 21)
	for i := range invites {
		invites[i] = storegen.ListSchoolInvitesRow{
			ID:         mustUUID(t),
			SchoolID:   schoolID,
			Email:      fmt.Sprintf("teacher%d@example.com", i),
			Role:       "teacher",
			Status:     "pending",
			ExpiresAt:  time.Now().Add(InviteTTL),
			CreatedAt:  time.Now(),
			AcceptedAt: sql.NullTime{},
		}
	}

	store := &mockStore{}
	store.On("ListSchoolInvites", ctx, schoolID, "", "", time.Time{}, uuid.Nil, int32(21)).
		Return(invites, nil).Once()

	svc := newTestInviteService(store)

	resp, err := svc.ListInvites(ctx, schoolID, ListInvitesRequest{
		Limit: 20,
	})

	require.NoError(t, err)
	require.Len(t, resp.Data, 20)
	assert.True(t, resp.HasMore)
	assert.NotEmpty(t, resp.NextCursor)
}

func TestInviteService_ListInvites_StoreError(t *testing.T) {
	ctx := context.Background()
	schoolID := mustUUID(t)

	store := &mockStore{}
	store.On("ListSchoolInvites", ctx, schoolID, "", "", mock.Anything, uuid.Nil, int32(51)).
		Return(nil, errors.New("db connection error")).Once()

	svc := newTestInviteService(store)

	_, err := svc.ListInvites(ctx, schoolID, ListInvitesRequest{Limit: 50})

	require.Error(t, err)
	assert.Equal(t, apperr.INTERNAL_ERROR, err.(*apperr.Error).Code)
}

func TestInviteService_ListInvites_InvalidSort(t *testing.T) {
	ctx := context.Background()
	schoolID := mustUUID(t)

	store := &mockStore{}
	svc := newTestInviteService(store)

	_, err := svc.ListInvites(ctx, schoolID, ListInvitesRequest{
		Limit: 50,
		Sort:  "invalid_field",
	})

	require.Error(t, err)
	assert.Equal(t, apperr.INVALID_REQUEST, err.(*apperr.Error).Code)
}

func TestInviteService_ListInvites_InvalidOrder(t *testing.T) {
	ctx := context.Background()
	schoolID := mustUUID(t)

	store := &mockStore{}
	svc := newTestInviteService(store)

	_, err := svc.ListInvites(ctx, schoolID, ListInvitesRequest{
		Limit: 50,
		Order: "invalid_order",
	})

	require.Error(t, err)
	assert.Equal(t, apperr.INVALID_REQUEST, err.(*apperr.Error).Code)
}

func TestInviteService_ListInvites_InvalidCursor(t *testing.T) {
	ctx := context.Background()
	schoolID := mustUUID(t)

	store := &mockStore{}
	svc := newTestInviteService(store)

	_, err := svc.ListInvites(ctx, schoolID, ListInvitesRequest{
		Limit:  50,
		Cursor: "not-valid-base64!!!",
	})

	require.Error(t, err)
	assert.Equal(t, apperr.INVALID_REQUEST, err.(*apperr.Error).Code)
}

func TestInviteService_CreateInvite_GetUserByNormalizedEmailError(t *testing.T) {
	ctx := context.Background()
	inviterID := mustUUID(t)
	schoolID := mustUUID(t)
	orgID := mustUUID(t)

	inviter := storegen.User{ID: inviterID, OrganizationID: orgID, Email: "owner@example.com"}
	inviterSchool := storegen.UserSchool{Role: "owner", Status: "ACTIVE"}

	// GetUserByNormalizedEmail returns a non-errNoRows error; the service
	// silently continues (does not block the invite).
	store := &mockStore{}
	store.On("GetUserByID", ctx, inviterID).Return(inviter, nil).Once()
	store.On("GetUserSchoolByID", ctx, inviterID, schoolID).Return(&inviterSchool, nil).Once()
	store.On("GetUserByNormalizedEmail", ctx, "someone@example.com").
		Return(storegen.User{}, errors.New("db connection error")).Once()
	store.On("CreateSchoolInvite", ctx, orgID, schoolID, inviterID, "someone@example.com", mock.Anything, mock.Anything, "teacher", mock.Anything, mock.Anything).
		Return(storegen.SchoolInvite{}, nil).Once()

	svc := newTestInviteService(store)

	_, err := svc.CreateInvite(ctx, inviterID, schoolID, CreateInviteRequest{
		Email: "someone@example.com",
		Role:  "teacher",
	})

	require.NoError(t, err)
}

func TestInviteService_ListInvites_DefaultLimit(t *testing.T) {
	ctx := context.Background()
	schoolID := mustUUID(t)

	store := &mockStore{}
	// Limit 0 should default to 50, so the store is called with limit+1 = 51
	store.On("ListSchoolInvites", ctx, schoolID, "", "", time.Time{}, uuid.Nil, int32(51)).
		Return([]storegen.ListSchoolInvitesRow{}, nil).Once()

	svc := newTestInviteService(store)

	resp, err := svc.ListInvites(ctx, schoolID, ListInvitesRequest{})

	require.NoError(t, err)
	assert.Empty(t, resp.Data)
	assert.False(t, resp.HasMore)
}

func TestInviteService_ExpireInvites_ExpiredPendingInvites(t *testing.T) {
	ctx := context.Background()

	expiredID1 := mustUUID(t)
	expiredID2 := mustUUID(t)

	store := &mockStore{}
	store.On("ExpireSchoolInvites", ctx).
		Return([]uuid.UUID{expiredID1, expiredID2}, nil).Once()

	svc := newTestInviteService(store)

	err := svc.ExpireInvites(ctx)

	require.NoError(t, err)
}

func TestInviteService_ExpireInvites_NoExpiredInvites(t *testing.T) {
	ctx := context.Background()

	store := &mockStore{}
	store.On("ExpireSchoolInvites", ctx).
		Return([]uuid.UUID{}, nil).Once()

	svc := newTestInviteService(store)

	err := svc.ExpireInvites(ctx)

	require.NoError(t, err)
}

func TestInviteService_ExpireInvites_StoreError(t *testing.T) {
	ctx := context.Background()

	store := &mockStore{}
	store.On("ExpireSchoolInvites", ctx).
		Return(nil, errors.New("db connection error")).Once()

	svc := newTestInviteService(store)

	err := svc.ExpireInvites(ctx)

	require.Error(t, err)
	assert.Equal(t, apperr.INTERNAL_ERROR, err.(*apperr.Error).Code)
}

func TestInviteService_ResendInvite_PendingInvite(t *testing.T) {
	ctx := context.Background()
	inviterID := mustUUID(t)
	inviteID := mustUUID(t)
	schoolID := mustUUID(t)
	orgID := mustUUID(t)

	inviter := storegen.User{ID: inviterID, OrganizationID: orgID, Email: "owner@example.com"}
	inviterSchool := storegen.UserSchool{Role: "owner", Status: "ACTIVE"}
	invite := storegen.SchoolInvite{
		ID:             inviteID,
		OrganizationID: orgID,
		SchoolID:       schoolID,
		Email:          "teacher@example.com",
		InvitedBy:      inviterID,
		Role:           "teacher",
		Status:         "pending",
		ExpiresAt:      time.Now().Add(-time.Hour), // expired
	}
	updatedInvite := storegen.SchoolInvite{
		ID:             inviteID,
		OrganizationID: orgID,
		SchoolID:       schoolID,
		Email:          "teacher@example.com",
		InvitedBy:      inviterID,
		Role:           "teacher",
		Status:         "pending",
		ExpiresAt:      time.Now().Add(InviteTTL),
	}

	store := &mockStore{}
	store.On("GetSchoolInviteByID", ctx, inviteID).Return(invite, nil).Once()
	store.On("GetUserSchoolByID", ctx, inviterID, schoolID).Return(&inviterSchool, nil).Once()
	store.On("ResendSchoolInvite", ctx, inviteID, mock.Anything, mock.Anything).
		Return(updatedInvite, nil).Once()
	store.On("GetUserByID", ctx, inviterID).Return(inviter, nil).Once()

	svc := newTestInviteService(store)

	resp, err := svc.ResendInvite(ctx, inviterID, inviteID)

	require.NoError(t, err)
	assert.Equal(t, inviteID.String(), resp.ID)
	assert.Equal(t, "pending", resp.Status)
	assert.NotNil(t, resp.ExpiresAt)
	assert.True(t, resp.ExpiresAt.After(time.Now()))
}

func TestInviteService_ResendInvite_ExpiredInvite(t *testing.T) {
	ctx := context.Background()
	inviterID := mustUUID(t)
	inviteID := mustUUID(t)
	schoolID := mustUUID(t)
	orgID := mustUUID(t)

	inviter := storegen.User{ID: inviterID, OrganizationID: orgID, Email: "owner@example.com"}
	inviterSchool := storegen.UserSchool{Role: "owner", Status: "ACTIVE"}
	invite := storegen.SchoolInvite{
		ID:             inviteID,
		OrganizationID: orgID,
		SchoolID:       schoolID,
		Email:          "teacher@example.com",
		InvitedBy:      inviterID,
		Role:           "teacher",
		Status:         "expired",
		ExpiresAt:      time.Now().Add(-time.Hour),
	}
	updatedInvite := storegen.SchoolInvite{
		ID:             inviteID,
		OrganizationID: orgID,
		SchoolID:       schoolID,
		Email:          "teacher@example.com",
		InvitedBy:      inviterID,
		Role:           "teacher",
		Status:         "pending",
		ExpiresAt:      time.Now().Add(InviteTTL),
	}

	store := &mockStore{}
	store.On("GetSchoolInviteByID", ctx, inviteID).Return(invite, nil).Once()
	store.On("GetUserSchoolByID", ctx, inviterID, schoolID).Return(&inviterSchool, nil).Once()
	store.On("ResendSchoolInvite", ctx, inviteID, mock.Anything, mock.Anything).
		Return(updatedInvite, nil).Once()
	store.On("GetUserByID", ctx, inviterID).Return(inviter, nil).Once()

	svc := newTestInviteService(store)

	resp, err := svc.ResendInvite(ctx, inviterID, inviteID)

	require.NoError(t, err)
	assert.Equal(t, "pending", resp.Status)
}

func TestInviteService_ResendInvite_AcceptedInvite_Conflict(t *testing.T) {
	ctx := context.Background()
	inviterID := mustUUID(t)
	inviteID := mustUUID(t)

	invite := storegen.SchoolInvite{
		ID:        inviteID,
		Email:     "teacher@example.com",
		Role:      "teacher",
		Status:    "accepted",
		ExpiresAt: time.Now().Add(InviteTTL),
	}

	store := &mockStore{}
	store.On("GetSchoolInviteByID", ctx, inviteID).Return(invite, nil).Once()

	svc := newTestInviteService(store)

	_, err := svc.ResendInvite(ctx, inviterID, inviteID)

	require.Error(t, err)
	assert.Equal(t, apperr.CONFLICT, err.(*apperr.Error).Code)
}

func TestInviteService_ResendInvite_RescindedInvite_Conflict(t *testing.T) {
	ctx := context.Background()
	inviterID := mustUUID(t)
	inviteID := mustUUID(t)

	invite := storegen.SchoolInvite{
		ID:        inviteID,
		Email:     "teacher@example.com",
		Role:      "teacher",
		Status:    "rescinded",
		ExpiresAt: time.Now().Add(InviteTTL),
	}

	store := &mockStore{}
	store.On("GetSchoolInviteByID", ctx, inviteID).Return(invite, nil).Once()

	svc := newTestInviteService(store)

	_, err := svc.ResendInvite(ctx, inviterID, inviteID)

	require.Error(t, err)
	assert.Equal(t, apperr.CONFLICT, err.(*apperr.Error).Code)
}

func TestInviteService_ResendInvite_NotFound(t *testing.T) {
	ctx := context.Background()
	inviterID := mustUUID(t)
	inviteID := mustUUID(t)

	store := &mockStore{}
	store.On("GetSchoolInviteByID", ctx, inviteID).Return(storegen.SchoolInvite{}, errNoRows).Once()

	svc := newTestInviteService(store)

	_, err := svc.ResendInvite(ctx, inviterID, inviteID)

	require.Error(t, err)
	assert.Equal(t, apperr.NOT_FOUND, err.(*apperr.Error).Code)
}

func TestInviteService_ResendInvite_NonInviterNonOwner_Forbidden(t *testing.T) {
	ctx := context.Background()
	inviterID := mustUUID(t) // the person calling resend (non-owner, non-inviter)
	inviteID := mustUUID(t)
	schoolID := mustUUID(t)
	orgID := mustUUID(t)

	otherInviterID := mustUUID(t) // the original invite creator
	inviterSchool := storegen.UserSchool{Role: "guardian", Status: "ACTIVE"}
	invite := storegen.SchoolInvite{
		ID:             inviteID,
		OrganizationID: orgID,
		SchoolID:       schoolID,
		Email:          "teacher@example.com",
		InvitedBy:      otherInviterID,
		Role:           "teacher",
		Status:         "pending",
	}

	store := &mockStore{}
	store.On("GetSchoolInviteByID", ctx, inviteID).Return(invite, nil).Once()
	store.On("GetUserSchoolByID", ctx, inviterID, schoolID).Return(&inviterSchool, nil).Once()

	svc := newTestInviteService(store)

	_, err := svc.ResendInvite(ctx, inviterID, inviteID)

	require.Error(t, err)
	assert.Equal(t, apperr.FORBIDDEN, err.(*apperr.Error).Code)
}

func TestInviteService_ResendInvite_NotActiveMembership_Forbidden(t *testing.T) {
	ctx := context.Background()
	inviterID := mustUUID(t)
	inviteID := mustUUID(t)

	invite := storegen.SchoolInvite{
		ID:        inviteID,
		Email:     "teacher@example.com",
		Role:      "teacher",
		Status:    "pending",
		InvitedBy: inviterID,
	}

	store := &mockStore{}
	store.On("GetSchoolInviteByID", ctx, inviteID).Return(invite, nil).Once()
	store.On("GetUserSchoolByID", ctx, inviterID, invite.SchoolID).Return(nil, errors.New("not found")).Once()

	svc := newTestInviteService(store)

	_, err := svc.ResendInvite(ctx, inviterID, inviteID)

	require.Error(t, err)
	assert.Equal(t, apperr.FORBIDDEN, err.(*apperr.Error).Code)
}
