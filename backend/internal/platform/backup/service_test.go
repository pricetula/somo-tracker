package backup

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// mockStore implements Store for testing.
type mockStore struct {
	mock.Mock
}

func (m *mockStore) RecordBackupStatus(ctx context.Context, bs BackupStatus) error {
	args := m.Called(ctx, bs)
	return args.Error(0)
}

func (m *mockStore) GetLatestBackupStatus(ctx context.Context, backupType string, orgID *uuid.UUID) (*BackupStatus, error) {
	args := m.Called(ctx, backupType, orgID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*BackupStatus), args.Error(1)
}

func (m *mockStore) GetAllBackupStatus(ctx context.Context) ([]BackupStatus, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]BackupStatus), args.Error(1)
}

func TestService_RecordBackupStarted(t *testing.T) {
	ctx := context.Background()
	orgID := uuid.New()

	mockStore := &mockStore{}
	mockStore.On("RecordBackupStatus", ctx, mock.MatchedBy(func(bs BackupStatus) bool {
		return bs.BackupType == "base" &&
			bs.OrgID != nil && *bs.OrgID == orgID &&
			bs.Status == "started"
	})).Return(nil)

	svc := NewService(mockStore)
	err := svc.RecordBackupStarted(ctx, "base", &orgID)
	require.NoError(t, err)
	mockStore.AssertExpectations(t)
}

func TestService_RecordBackupCompleted(t *testing.T) {
	ctx := context.Background()
	orgID := uuid.New()

	mockStore := &mockStore{}
	mockStore.On("RecordBackupStatus", ctx, mock.MatchedBy(func(bs BackupStatus) bool {
		return bs.BackupType == "base" &&
			bs.Status == "completed" &&
			bs.BackupPath == "s3://bucket/backup.tar" &&
			bs.SizeBytes == 1024
	})).Return(nil)

	svc := NewService(mockStore)
	err := svc.RecordBackupCompleted(ctx, "base", &orgID, "s3://bucket/backup.tar", 1024)
	require.NoError(t, err)
	mockStore.AssertExpectations(t)
}

func TestService_RecordBackupFailed(t *testing.T) {
	ctx := context.Background()

	mockStore := &mockStore{}
	mockStore.On("RecordBackupStatus", ctx, mock.MatchedBy(func(bs BackupStatus) bool {
		return bs.BackupType == "logical_dump" &&
			bs.Status == "failed" &&
			bs.ErrorMessage == "connection timeout"
	})).Return(nil)

	svc := NewService(mockStore)
	err := svc.RecordBackupFailed(ctx, "logical_dump", nil, errors.New("connection timeout"))
	require.NoError(t, err)
	mockStore.AssertExpectations(t)
}

func TestService_GetLatestBackupStatus(t *testing.T) {
	ctx := context.Background()

	expected := &BackupStatus{
		ID:         uuid.New(),
		BackupType: "base",
		Status:     "completed",
	}

	mockStore := &mockStore{}
	mockStore.On("GetLatestBackupStatus", ctx, "base", mock.MatchedBy(func(x interface{}) bool { return true })).Return(expected, nil)

	svc := NewService(mockStore)
	result, err := svc.GetLatestBackupStatus(ctx, "base", nil)
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, expected.ID, result.ID)
	assert.Equal(t, "base", result.BackupType)
	assert.Equal(t, "completed", result.Status)
	mockStore.AssertExpectations(t)
}

func TestService_GetLatestBackupStatus_NotFound(t *testing.T) {
	ctx := context.Background()

	mockStore := &mockStore{}
	mockStore.On("GetLatestBackupStatus", ctx, "wal_archive", mock.MatchedBy(func(x interface{}) bool { return true })).Return(nil, nil)

	svc := NewService(mockStore)
	result, err := svc.GetLatestBackupStatus(ctx, "wal_archive", nil)
	require.NoError(t, err)
	assert.Nil(t, result)
	mockStore.AssertExpectations(t)
}

func TestService_GetAllBackupStatus(t *testing.T) {
	ctx := context.Background()

	all := []BackupStatus{
		{BackupType: "base", Status: "completed"},
		{BackupType: "wal_archive", Status: "failed"},
		{BackupType: "logical_dump", Status: "completed"},
	}

	mockStore := &mockStore{}
	mockStore.On("GetAllBackupStatus", ctx).Return(all, nil)

	svc := NewService(mockStore)
	result, err := svc.GetAllBackupStatus(ctx)
	require.NoError(t, err)
	require.Len(t, result, 3)
	assert.Equal(t, "base", result[0].BackupType)
	assert.Equal(t, "wal_archive", result[1].BackupType)
	assert.Equal(t, "logical_dump", result[2].BackupType)
	mockStore.AssertExpectations(t)
}
