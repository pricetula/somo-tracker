// Package backup provides backup status tracking for the Somotracker
// backend, following ADR-0021 (Backup & Disaster Recovery).
package backup

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Service handles backup status business logic.
type Service interface {
	// RecordBackupStarted records that a backup has started.
	RecordBackupStarted(ctx context.Context, backupType string, orgID *uuid.UUID) error

	// RecordBackupCompleted records that a backup completed successfully.
	RecordBackupCompleted(ctx context.Context, backupType string, orgID *uuid.UUID, backupPath string, sizeBytes int64) error

	// RecordBackupFailed records that a backup failed.
	RecordBackupFailed(ctx context.Context, backupType string, orgID *uuid.UUID, err error) error

	// GetLatestBackupStatus returns the latest status for a given backup type.
	GetLatestBackupStatus(ctx context.Context, backupType string, orgID *uuid.UUID) (*BackupStatus, error)

	// GetAllBackupStatus returns the latest status for each backup type.
	GetAllBackupStatus(ctx context.Context) ([]BackupStatus, error)
}

// serviceImpl is the concrete implementation of Service.
type serviceImpl struct {
	store Store
}

// NewService creates a backup service.
func NewService(s Store) Service {
	return &serviceImpl{store: s}
}

// RecordBackupStarted records that a backup has started.
func (s *serviceImpl) RecordBackupStarted(ctx context.Context, backupType string, orgID *uuid.UUID) error {
	RecordBackupRun(backupType, "started")
	return s.store.RecordBackupStatus(ctx, BackupStatus{
		BackupType:  backupType,
		OrgID:       orgID,
		Status:      "started",
		StartedAt:   time.Now(),
	})
}

// RecordBackupCompleted records that a backup completed successfully.
func (s *serviceImpl) RecordBackupCompleted(ctx context.Context, backupType string, orgID *uuid.UUID, backupPath string, sizeBytes int64) error {
	now := time.Now()
	err := s.store.RecordBackupStatus(ctx, BackupStatus{
		BackupType:  backupType,
		OrgID:       orgID,
		Status:      "completed",
		StartedAt:   now,
		CompletedAt: &now,
		BackupPath:  backupPath,
		SizeBytes:   sizeBytes,
	})
	if err != nil {
		return err
	}
	RecordBackupRun(backupType, "completed")
	RecordBackupDuration(backupType, time.Since(now).Seconds())
	RecordBackupSize(backupType, sizeBytes)
	RecordBackupLastSuccess(backupType, now)
	return nil
}

// RecordBackupFailed records that a backup failed.
func (s *serviceImpl) RecordBackupFailed(ctx context.Context, backupType string, orgID *uuid.UUID, err error) error {
	now := time.Now()
	err = s.store.RecordBackupStatus(ctx, BackupStatus{
		BackupType:   backupType,
		OrgID:        orgID,
		Status:       "failed",
		StartedAt:    now,
		ErrorMessage: err.Error(),
	})
	if err != nil {
		return err
	}
	RecordBackupRun(backupType, "failed")
	return err
}

// GetLatestBackupStatus returns the latest status for a given backup type.
func (s *serviceImpl) GetLatestBackupStatus(ctx context.Context, backupType string, orgID *uuid.UUID) (*BackupStatus, error) {
	return s.store.GetLatestBackupStatus(ctx, backupType, orgID)
}

// GetAllBackupStatus returns the latest status for each backup type.
func (s *serviceImpl) GetAllBackupStatus(ctx context.Context) ([]BackupStatus, error) {
	return s.store.GetAllBackupStatus(ctx)
}
