package service

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
	"somotracker/internal/owners/store"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// mockStore implements store.StoreInterface for testing.
type mockStore struct {
	mock.Mock
}

func (m *mockStore) ListOwners(ctx context.Context, schoolID uuid.UUID, limit, offset int32, search, sortBy, sortOrder, statuses string) ([]store.Owner, error) {
	args := m.Called(ctx, schoolID, limit, offset, search, sortBy, sortOrder, statuses)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]store.Owner), args.Error(1)
}

func (m *mockStore) ListOwnersCursor(ctx context.Context, schoolID uuid.UUID, limit int32, search, statuses string, cursorCreatedAt time.Time, cursorID uuid.UUID) ([]store.Owner, error) {
	args := m.Called(ctx, schoolID, limit, search, statuses, cursorCreatedAt, cursorID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]store.Owner), args.Error(1)
}

func (m *mockStore) GetOwnerByID(ctx context.Context, ownerID, schoolID uuid.UUID) (*store.Owner, error) {
	args := m.Called(ctx, ownerID, schoolID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*store.Owner), args.Error(1)
}

func (m *mockStore) GetUserSchoolByID(ctx context.Context, userID, schoolID uuid.UUID) (*store.UserSchool, error) {
	args := m.Called(ctx, userID, schoolID)
	return args.Get(0).(*store.UserSchool), args.Error(1)
}

func (m *mockStore) WithTx(tx *sql.Tx) store.StoreInterface {
	args := m.Called(tx)
	return args.Get(0).(store.StoreInterface)
}

func (m *mockStore) BeginTx(ctx context.Context) (*sql.Tx, error) {
	args := m.Called(ctx)
	return args.Get(0).(*sql.Tx), args.Error(1)
}

func newTestService(ms *mockStore) *Service {
	return New(ms, &config.Config{}, logger.New("debug"))
}

func TestListOwners(t *testing.T) {
	t.Run("returns paginated owners", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		schoolID := uuid.New()
		ctx := context.Background()

		ownerID := uuid.New()
		ms.On("ListOwners", ctx, schoolID, int32(21), int32(0), "", "created_at", "desc", "", mock.Anything, mock.Anything).Return([]store.Owner{
			{
				ID:               ownerID.String(),
				Email:            "owner@example.com",
				Name:             "Owner User",
				Status:           "ACTIVE",
				EmailVerifiedAt:  sql.NullTime{Time: time.Now(), Valid: true},
				CreatedAt:        time.Now().Format(time.RFC3339),
				UpdatedAt:        time.Now().Format(time.RFC3339),
				Role:             "owner",
				MembershipStatus: "ACTIVE",
			},
		}, nil)

		resp, err := svc.ListOwners(ctx, schoolID, int32(20), int32(0), "", "created_at", "desc", "", time.Time{}, uuid.Nil)

		require.NoError(t, err)
		assert.Len(t, resp.Owners, 1)
		assert.Equal(t, ownerID.String(), resp.Owners[0].ID)
		assert.Equal(t, "owner@example.com", resp.Owners[0].Email)
		assert.True(t, resp.Owners[0].EmailVerified)
		assert.Equal(t, int32(20), resp.Limit)
		assert.Equal(t, int32(0), resp.Offset)
		ms.AssertExpectations(t)
	})

	t.Run("returns empty list when no owners", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("ListOwners", ctx, schoolID, int32(21), int32(0), "", "created_at", "desc", "", mock.Anything, mock.Anything).Return([]store.Owner{}, nil)

		resp, err := svc.ListOwners(ctx, schoolID, int32(20), int32(0), "", "created_at", "desc", "", time.Time{}, uuid.Nil)

		require.NoError(t, err)
		assert.Empty(t, resp.Owners)
		ms.AssertExpectations(t)
	})

	t.Run("returns internal error on store failure", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("ListOwners", ctx, schoolID, int32(21), int32(0), "", "created_at", "desc", "", mock.Anything, mock.Anything).Return(nil, errors.New("db error"))

		_, err := svc.ListOwners(ctx, schoolID, int32(20), int32(0), "", "created_at", "desc", "", time.Time{}, uuid.Nil)

		require.Error(t, err)
		assert.Equal(t, apperr.INTERNAL_ERROR, err.(*apperr.Error).Code)
		ms.AssertExpectations(t)
	})
}

func TestGetOwner(t *testing.T) {
	t.Run("returns owner successfully", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ownerID := uuid.New()
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("GetOwnerByID", mock.Anything, ownerID, schoolID).Return(&store.Owner{
			ID:               ownerID.String(),
			Email:            "owner@example.com",
			Name:             "Owner User",
			Status:           "ACTIVE",
			EmailVerifiedAt:  sql.NullTime{Time: time.Now(), Valid: true},
			CreatedAt:        time.Now().Format(time.RFC3339),
			UpdatedAt:        time.Now().Format(time.RFC3339),
			Role:             "owner",
			MembershipStatus: "ACTIVE",
		}, nil)

		resp, err := svc.GetOwner(ctx, ownerID, schoolID)

		require.NoError(t, err)
		assert.Equal(t, ownerID.String(), resp.ID)
		assert.Equal(t, "owner@example.com", resp.Email)
		assert.True(t, resp.EmailVerified)
		ms.AssertExpectations(t)
	})

	t.Run("returns not found when owner does not exist", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ownerID := uuid.New()
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("GetOwnerByID", mock.Anything, ownerID, schoolID).Return(nil, sql.ErrNoRows)

		_, err := svc.GetOwner(ctx, ownerID, schoolID)

		require.Error(t, err)
		assert.Equal(t, apperr.NOT_FOUND, err.(*apperr.Error).Code)
		ms.AssertExpectations(t)
	})

	t.Run("returns internal error on store failure", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		ownerID := uuid.New()
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("GetOwnerByID", mock.Anything, ownerID, schoolID).Return(nil, errors.New("db error"))

		_, err := svc.GetOwner(ctx, ownerID, schoolID)

		require.Error(t, err)
		assert.Equal(t, apperr.INTERNAL_ERROR, err.(*apperr.Error).Code)
		ms.AssertExpectations(t)
	})
}
