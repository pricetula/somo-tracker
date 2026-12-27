-- +goose Up

-- Add student lifecycle status column, matching the values used by the
-- frontend filter (active, inactive, graduated).
ALTER TABLE students
    ADD COLUMN status TEXT NOT NULL DEFAULT 'active';

CREATE INDEX idx_students_status ON students (status);

-- +goose Down

DROP INDEX IF EXISTS idx_students_status;

ALTER TABLE students
    DROP COLUMN status;
