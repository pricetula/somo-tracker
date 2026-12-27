-- +goose Up

-- Add soft-delete timestamp to students, matching the pattern used by
-- organizations, users, schools, and academic_years.
ALTER TABLE students
    ADD COLUMN deleted_at TIMESTAMPTZ;

CREATE INDEX idx_students_deleted_at ON students (deleted_at) WHERE deleted_at IS NULL;

-- +goose Down

DROP INDEX IF EXISTS idx_students_deleted_at;

ALTER TABLE students
    DROP COLUMN deleted_at;
