package backup

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// mockService implements Service for testing.
type mockService struct {
	mock.Mock
}

func (m *mockService) RecordBackupStarted(ctx context.Context, backupType string, orgID *uuid.UUID) error {
	args := m.Called(ctx, backupType, orgID)
	return args.Error(0)
}

func (m *mockService) RecordBackupCompleted(ctx context.Context, backupType string, orgID *uuid.UUID, backupPath string, sizeBytes int64) error {
	args := m.Called(ctx, backupType, orgID, backupPath, sizeBytes)
	return args.Error(0)
}

func (m *mockService) RecordBackupFailed(ctx context.Context, backupType string, orgID *uuid.UUID, err error) error {
	args := m.Called(ctx, backupType, orgID, err)
	return args.Error(0)
}

func (m *mockService) GetAllBackupStatus(ctx context.Context) ([]BackupStatus, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]BackupStatus), args.Error(1)
}

func (m *mockService) GetLatestBackupStatus(ctx context.Context, backupType string, orgID *uuid.UUID) (*BackupStatus, error) {
	args := m.Called(ctx, backupType, orgID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*BackupStatus), args.Error(1)
}

func TestHandler_BackupStatus(t *testing.T) {
	svc := &mockService{}
	svc.On("GetAllBackupStatus", mock.Anything).Return([]BackupStatus{
		{BackupType: "base", Status: "completed", BackupPath: "s3://bucket/base.tar", SizeBytes: 1024},
		{BackupType: "wal_archive", Status: "failed", ErrorMessage: "network timeout"},
		{BackupType: "logical_dump", Status: "completed", OrgID: &uuid.UUID{}},
	}, nil)

	h := NewHandler(svc)
	app := fiber.New()
	h.RegisterRoutes(app)

	resp, err := app.Test(httptest.NewRequest(fiber.MethodGet, "/backup/status", nil))
	require.NoError(t, err)
	require.Equal(t, 200, resp.StatusCode)
	require.NotNil(t, resp.Body)
}

func TestHandler_BackupStatusByType_Found(t *testing.T) {
	bs := &BackupStatus{
		BackupType: "base",
		Status:     "completed",
		BackupPath: "s3://bucket/base.tar",
		SizeBytes:  1024,
	}

	svc := &mockService{}
	svc.On("GetLatestBackupStatus", mock.Anything, "base", mock.MatchedBy(func(x interface{}) bool { return true })).Return(bs, nil)

	h := NewHandler(svc)
	app := fiber.New()
	h.RegisterRoutes(app)

	resp, err := app.Test(httptest.NewRequest(fiber.MethodGet, "/backup/status/base", nil))
	require.NoError(t, err)
	require.Equal(t, 200, resp.StatusCode)
	require.NotNil(t, resp.Body)
}

func TestHandler_BackupStatusByType_NotFound(t *testing.T) {
	svc := &mockService{}
	svc.On("GetLatestBackupStatus", mock.Anything, "wal_archive", mock.MatchedBy(func(x interface{}) bool { return true })).Return(nil, nil)

	h := NewHandler(svc)
	app := fiber.New()
	h.RegisterRoutes(app)

	resp, err := app.Test(httptest.NewRequest(fiber.MethodGet, "/backup/status/wal_archive", nil))
	require.NoError(t, err)
	require.Equal(t, 404, resp.StatusCode)
	require.NotNil(t, resp.Body)
}

func TestBackupStatusResponse(t *testing.T) {
	orgID := uuid.New()
	now := time.Now()
	completedAt := now.Add(time.Minute)

	bs := BackupStatus{
		ID:            uuid.New(),
		BackupType:    "base",
		OrgID:         &orgID,
		Status:        "completed",
		StartedAt:     now,
		CompletedAt:   &completedAt,
		ErrorMessage:  "",
		BackupPath:    "s3://bucket/backup.tar",
		SizeBytes:     1024,
		CreatedAt:     now,
	}

	result := backupStatusResponse(bs)

	assert.Equal(t, "base", result["backup_type"])
	assert.Equal(t, "completed", result["status"])
	assert.Equal(t, orgID.String(), result["org_id"])
	assert.Equal(t, "s3://bucket/backup.tar", result["backup_path"])
	assert.Equal(t, int64(1024), result["size_bytes"])
	assert.Equal(t, now.Format(time.RFC3339), result["started_at"])
	assert.Equal(t, completedAt.Format(time.RFC3339), result["completed_at"])
}

func TestBackupStatusResponse_Minimal(t *testing.T) {
	bs := BackupStatus{
		BackupType: "wal_archive",
		Status:     "failed",
		StartedAt:  time.Now(),
	}

	result := backupStatusResponse(bs)

	assert.Equal(t, "wal_archive", result["backup_type"])
	assert.Equal(t, "failed", result["status"])
	_, hasOrgID := result["org_id"]
	assert.False(t, hasOrgID)
	_, hasBackupPath := result["backup_path"]
	assert.False(t, hasBackupPath)
}
