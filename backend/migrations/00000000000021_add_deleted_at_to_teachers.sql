-- +goose Up

-- Add soft-delete timestamp to teachers, matching the pattern used by
-- organizations, users, schools, academic_years, and students.
ALTER TABLE teachers
    ADD COLUMN deleted_at TIMESTAMPTZ;

CREATE INDEX idx_teachers_deleted_at ON teachers (deleted_at) WHERE deleted_at IS NULL;

-- +goose Down

DROP INDEX IF EXISTS idx_teachers_deleted_at;

ALTER TABLE teachers
    DROP COLUMN deleted_at;
