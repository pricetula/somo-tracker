-- +goose Up

-- Backup status tracking table for monitoring backup health.
-- Records the status of pg_basebackup, WAL archiving, and logical dumps
-- so the /readyz endpoint and monitoring can report on backup health.
CREATE TABLE backup_status (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    backup_type TEXT NOT NULL CHECK (backup_type IN ('base', 'wal_archive', 'logical_dump')),
    org_id UUID REFERENCES organizations(id) ON DELETE CASCADE, -- NULL for base/WAL backups
    status TEXT NOT NULL CHECK (status IN ('started', 'completed', 'failed')),
    started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ,
    error_message TEXT,
    backup_path TEXT, -- S3 path or local path to the backup artifact
    size_bytes BIGINT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_backup_status_type ON backup_status (backup_type);
CREATE INDEX idx_backup_status_org_id ON backup_status (org_id);
CREATE INDEX idx_backup_status_created_at ON backup_status (created_at DESC);

-- +goose Down

DROP INDEX IF EXISTS idx_backup_status_created_at;
DROP INDEX IF EXISTS idx_backup_status_org_id;
DROP INDEX IF EXISTS idx_backup_status_type;

DROP TABLE IF EXISTS backup_status;
