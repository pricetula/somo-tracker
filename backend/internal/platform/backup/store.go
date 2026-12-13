// Package backup provides backup status tracking for the Somotracker
// backend, following ADR-0021 (Backup & Disaster Recovery).
package backup

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// BackupStatus represents the status of a backup operation.
type BackupStatus struct {
	ID            uuid.UUID
	BackupType    string // base, wal_archive, logical_dump
	OrgID         *uuid.UUID
	Status        string // started, completed, failed
	StartedAt     time.Time
	CompletedAt   *time.Time
	ErrorMessage  string
	BackupPath    string
	SizeBytes     int64
	CreatedAt     time.Time
}

// Store is the interface for backup status persistence.
type Store interface {
	// RecordBackupStatus inserts a new backup status record.
	RecordBackupStatus(ctx context.Context, bs BackupStatus) error

	// GetLatestBackupStatus returns the latest status for a given backup type
	// (and optionally org for logical dumps).
	GetLatestBackupStatus(ctx context.Context, backupType string, orgID *uuid.UUID) (*BackupStatus, error)

	// GetAllBackupStatus returns the latest status for each backup type.
	GetAllBackupStatus(ctx context.Context) ([]BackupStatus, error)
}

// storeImpl wraps sql.DB for backup status tracking.
type storeImpl struct {
	db *sql.DB
}

// NewStore creates a backup store. If db is nil, all operations are no-ops.
func NewStore(db *sql.DB) Store {
	return &storeImpl{db: db}
}

// RecordBackupStatus inserts a new backup status record.
func (s *storeImpl) RecordBackupStatus(ctx context.Context, bs BackupStatus) error {
	if s.db == nil {
		return nil
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO backup_status (
			backup_type, org_id, status, started_at, completed_at,
			error_message, backup_path, size_bytes
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`,
		bs.BackupType, bs.OrgID, bs.Status, bs.StartedAt, bs.CompletedAt,
		bs.ErrorMessage, bs.BackupPath, bs.SizeBytes,
	)
	if err != nil {
		return fmt.Errorf("record backup status: %w", err)
	}
	return nil
}

// GetLatestBackupStatus returns the latest status for a given backup type
// (and optionally org for logical dumps).
func (s *storeImpl) GetLatestBackupStatus(ctx context.Context, backupType string, orgID *uuid.UUID) (*BackupStatus, error) {
	if s.db == nil {
		return nil, nil
	}
	var bs BackupStatus
	var orgIDArg interface{} = orgID
	var completedAt sql.NullTime
	var createdAt time.Time
	var errorMessage, backupPath sql.NullString
	var sizeBytes sql.NullInt64

	query := `
		SELECT id, backup_type, org_id, status, started_at, completed_at,
		       error_message, backup_path, size_bytes, created_at
		FROM backup_status
		WHERE backup_type = $1 AND org_id IS NOT DISTINCT FROM $2
		ORDER BY created_at DESC
		LIMIT 1
	`

	err := s.db.QueryRowContext(ctx, query, backupType, orgIDArg).Scan(
		&bs.ID, &bs.BackupType, &bs.OrgID, &bs.Status, &bs.StartedAt,
		&completedAt, &errorMessage, &backupPath, &sizeBytes, &createdAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get latest backup status: %w", err)
	}

	if completedAt.Valid {
		t := completedAt.Time
		bs.CompletedAt = &t
	}
	bs.ErrorMessage = errorMessage.String
	bs.BackupPath = backupPath.String
	if sizeBytes.Valid {
		bs.SizeBytes = sizeBytes.Int64
	}
	bs.CreatedAt = createdAt

	return &bs, nil
}

// GetAllBackupStatus returns the latest status for each backup type.
func (s *storeImpl) GetAllBackupStatus(ctx context.Context) ([]BackupStatus, error) {
	if s.db == nil {
		return nil, nil
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT DISTINCT ON (backup_type) id, backup_type, org_id, status,
		       started_at, completed_at, error_message, backup_path,
		       size_bytes, created_at
		FROM backup_status
		ORDER BY backup_type, created_at DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("get all backup status: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var items []BackupStatus
	for rows.Next() {
		var bs BackupStatus
		var completedAt sql.NullTime
		var createdAt time.Time
		var orgID sql.NullString
		var errorMessage, backupPath sql.NullString
		var sizeBytes sql.NullInt64

		if err := rows.Scan(
			&bs.ID, &bs.BackupType, &orgID, &bs.Status, &bs.StartedAt,
			&completedAt, &errorMessage, &backupPath, &sizeBytes, &createdAt,
		); err != nil {
			return nil, fmt.Errorf("scan backup status: %w", err)
		}

		if orgID.Valid {
			parsed, err := uuid.Parse(orgID.String)
			if err != nil {
				return nil, fmt.Errorf("parse org_id: %w", err)
			}
			bs.OrgID = &parsed
		}
		if completedAt.Valid {
			t := completedAt.Time
			bs.CompletedAt = &t
		}
		bs.ErrorMessage = errorMessage.String
		bs.BackupPath = backupPath.String
		if sizeBytes.Valid {
			bs.SizeBytes = sizeBytes.Int64
		}
		bs.CreatedAt = createdAt

		items = append(items, bs)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate backup status: %w", err)
	}

	return items, nil
}
