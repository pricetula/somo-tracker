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
	"somotracker/internal/viewers/store"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// mockStore implements store.StoreInterface for testing.
type mockStore struct {
	mock.Mock
}

func (m *mockStore) ListViewers(ctx context.Context, schoolID uuid.UUID, limit, offset int32) ([]store.Viewer, error) {
	args := m.Called(ctx, schoolID, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]store.Viewer), args.Error(1)
}

func (m *mockStore) GetViewerByID(ctx context.Context, viewerID, schoolID uuid.UUID) (*store.Viewer, error) {
	args := m.Called(ctx, viewerID, schoolID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*store.Viewer), args.Error(1)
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

func TestListViewers(t *testing.T) {
	t.Run("returns paginated viewers", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		schoolID := uuid.New()
		ctx := context.Background()

		viewerID := uuid.New()
		ms.On("ListViewers", mock.Anything, schoolID, int32(20), int32(0)).Return([]store.Viewer{
			{
				ID:               viewerID.String(),
				Email:            "jane@example.com",
				Name:             "Jane Doe",
				Status:           "ACTIVE",
				EmailVerifiedAt:  sql.NullTime{Time: time.Now(), Valid: true},
				CreatedAt:        time.Now().Format(time.RFC3339),
				UpdatedAt:        time.Now().Format(time.RFC3339),
				Role:             "viewer",
				MembershipStatus: "ACTIVE",
			},
		}, nil)

		resp, err := svc.ListViewers(ctx, schoolID, 20, 0)

		require.NoError(t, err)
		assert.Len(t, resp.Viewers, 1)
		assert.Equal(t, viewerID.String(), resp.Viewers[0].ID)
		assert.Equal(t, "jane@example.com", resp.Viewers[0].Email)
		assert.True(t, resp.Viewers[0].EmailVerified)
		assert.Equal(t, int32(20), resp.Limit)
		assert.Equal(t, int32(0), resp.Offset)
		ms.AssertExpectations(t)
	})

	t.Run("returns empty list when no viewers", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("ListViewers", mock.Anything, schoolID, int32(20), int32(0)).Return([]store.Viewer{}, nil)

		resp, err := svc.ListViewers(ctx, schoolID, 20, 0)

		require.NoError(t, err)
		assert.Empty(t, resp.Viewers)
		ms.AssertExpectations(t)
	})

	t.Run("returns internal error on store failure", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("ListViewers", mock.Anything, schoolID, int32(20), int32(0)).Return(nil, errors.New("db error"))

		_, err := svc.ListViewers(ctx, schoolID, 20, 0)

		require.Error(t, err)
		assert.Equal(t, apperr.INTERNAL_ERROR, err.(*apperr.Error).Code)
		ms.AssertExpectations(t)
	})
}

func TestGetViewer(t *testing.T) {
	t.Run("returns viewer successfully", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		viewerID := uuid.New()
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("GetViewerByID", mock.Anything, viewerID, schoolID).Return(&store.Viewer{
			ID:               viewerID.String(),
			Email:            "jane@example.com",
			Name:             "Jane Doe",
			Status:           "ACTIVE",
			EmailVerifiedAt:  sql.NullTime{Time: time.Now(), Valid: true},
			CreatedAt:        time.Now().Format(time.RFC3339),
			UpdatedAt:        time.Now().Format(time.RFC3339),
			Role:             "viewer",
			MembershipStatus: "ACTIVE",
		}, nil)

		resp, err := svc.GetViewer(ctx, viewerID, schoolID)

		require.NoError(t, err)
		assert.Equal(t, viewerID.String(), resp.ID)
		assert.Equal(t, "jane@example.com", resp.Email)
		assert.True(t, resp.EmailVerified)
		ms.AssertExpectations(t)
	})

	t.Run("returns not found when viewer does not exist", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		viewerID := uuid.New()
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("GetViewerByID", mock.Anything, viewerID, schoolID).Return(nil, sql.ErrNoRows)

		_, err := svc.GetViewer(ctx, viewerID, schoolID)

		require.Error(t, err)
		assert.Equal(t, apperr.NOT_FOUND, err.(*apperr.Error).Code)
		ms.AssertExpectations(t)
	})

	t.Run("returns internal error on store failure", func(t *testing.T) {
		ms := &mockStore{}
		svc := newTestService(ms)
		viewerID := uuid.New()
		schoolID := uuid.New()
		ctx := context.Background()

		ms.On("GetViewerByID", mock.Anything, viewerID, schoolID).Return(nil, errors.New("db error"))

		_, err := svc.GetViewer(ctx, viewerID, schoolID)

		require.Error(t, err)
		assert.Equal(t, apperr.INTERNAL_ERROR, err.(*apperr.Error).Code)
		ms.AssertExpectations(t)
	})
}
