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
	"somotracker/internal/admins/store"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// mockStore implements store.StoreInterface for testing.
type mockStore struct {
	mock.Mock
}

func (m *mockStore) ListAdmins(ctx context.Context, schoolID uuid.UUID, limit, offset int32, search, sortBy, sortOrder, statuses string) ([]store.Admin, error) {
	args := m.Called(ctx, schoolID, limit, offset, search, sortBy, sortOrder, statuses)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]store.Admin), args.Error(1)
}

func (m *mockStore) ListAdminsCursor(ctx context.Context, schoolID uuid.UUID, limit int32, search, statuses string, cursorCreatedAt time.Time, cursorID uuid.UUID) ([]store.Admin, error) {
	args := m.Called(ctx, schoolID, limit, search, statuses, cursorCreatedAt, cursorID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]store.Admin), args.Error(1)
}

func (m *mockStore) GetAdminByID(ctx context.Context, adminID, schoolID uuid.UUID) (*store.Admin, error) {
	args := m.Called(ctx, adminID, schoolID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*store.Admin), args.Error(1)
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

func TestListAdmins(t *testing.T) {
	t.Run("returns paginated admins", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		schoolID := uuid.New()
		ctx := context.Background()

		adminID := uuid.New()
		ms.On("ListAdmins", ctx, schoolID, int32(21), int32(0), "", "created_at", "desc", "", mock.Anything, mock.Anything).Return([]store.Admin{
			{
				ID:               adminID.String(),
				Email:            "admin@example.com",
				Name:             "Admin User",
				Status:           "ACTIVE",
				EmailVerifiedAt:  sql.NullTime{Time: time.Now(), Valid: true},
				CreatedAt:        time.Now().Format(time.RFC3339),
				UpdatedAt:        time.Now().Format(time.RFC3339),
				Role:             "admin",
				MembershipStatus: "ACTIVE",
			},
		}, nil)

		resp, err := svc.ListAdmins(ctx, schoolID, int32(20), int32(0), "", "created_at", "desc", "", time.Time{}, uuid.Nil)

		require.NoError(t, err)
		assert.Len(t, resp.Admins, 1)
		assert.Equal(t, adminID.String(), resp.Admins[0].ID)
		assert.Equal(t, "admin@example.com", resp.Admins[0].Email)
		assert.True(t, resp.Admins[0].EmailVerified)
		assert.Equal(t, int32(20), resp.Limit)
		assert.Equal(t, int32(0), resp.Offset)
		ms.AssertExpectations(t)
	})

	t.Run("returns empty list when no admins", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("ListAdmins", ctx, schoolID, int32(21), int32(0), "", "created_at", "desc", "", mock.Anything, mock.Anything).Return([]store.Admin{}, nil)

		resp, err := svc.ListAdmins(ctx, schoolID, int32(20), int32(0), "", "created_at", "desc", "", time.Time{}, uuid.Nil)

		require.NoError(t, err)
		assert.Empty(t, resp.Admins)
		ms.AssertExpectations(t)
	})

	t.Run("returns internal error on store failure", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("ListAdmins", ctx, schoolID, int32(21), int32(0), "", "created_at", "desc", "", mock.Anything, mock.Anything).Return(nil, errors.New("db error"))

		_, err := svc.ListAdmins(ctx, schoolID, int32(20), int32(0), "", "created_at", "desc", "", time.Time{}, uuid.Nil)

		require.Error(t, err)
		assert.Equal(t, apperr.INTERNAL_ERROR, err.(*apperr.Error).Code)
		ms.AssertExpectations(t)
	})
}

func TestGetAdmin(t *testing.T) {
	t.Run("returns admin successfully", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		adminID := uuid.New()
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("GetAdminByID", mock.Anything, adminID, schoolID).Return(&store.Admin{
			ID:               adminID.String(),
			Email:            "admin@example.com",
			Name:             "Admin User",
			Status:           "ACTIVE",
			EmailVerifiedAt:  sql.NullTime{Time: time.Now(), Valid: true},
			CreatedAt:        time.Now().Format(time.RFC3339),
			UpdatedAt:        time.Now().Format(time.RFC3339),
			Role:             "admin",
			MembershipStatus: "ACTIVE",
		}, nil)

		resp, err := svc.GetAdmin(ctx, adminID, schoolID)

		require.NoError(t, err)
		assert.Equal(t, adminID.String(), resp.ID)
		assert.Equal(t, "admin@example.com", resp.Email)
		assert.True(t, resp.EmailVerified)
		ms.AssertExpectations(t)
	})

	t.Run("returns not found when admin does not exist", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		adminID := uuid.New()
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("GetAdminByID", mock.Anything, adminID, schoolID).Return(nil, sql.ErrNoRows)

		_, err := svc.GetAdmin(ctx, adminID, schoolID)

		require.Error(t, err)
		assert.Equal(t, apperr.NOT_FOUND, err.(*apperr.Error).Code)
		ms.AssertExpectations(t)
	})

	t.Run("returns internal error on store failure", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		adminID := uuid.New()
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("GetAdminByID", mock.Anything, adminID, schoolID).Return(nil, errors.New("db error"))

		_, err := svc.GetAdmin(ctx, adminID, schoolID)

		require.Error(t, err)
		assert.Equal(t, apperr.INTERNAL_ERROR, err.(*apperr.Error).Code)
		ms.AssertExpectations(t)
	})
}
