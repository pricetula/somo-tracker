-- +goose Up

-- Add soft-delete timestamp to guardians, matching the pattern used by
-- organizations, users, schools, academic_years, students, and teachers.
ALTER TABLE guardians
    ADD COLUMN deleted_at TIMESTAMPTZ;

CREATE INDEX idx_guardians_deleted_at ON guardians (deleted_at) WHERE deleted_at IS NULL;

-- +goose Down

DROP INDEX IF EXISTS idx_guardians_deleted_at;

ALTER TABLE guardians
    DROP COLUMN deleted_at;
