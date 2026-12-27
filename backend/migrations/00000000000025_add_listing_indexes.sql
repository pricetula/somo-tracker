-- +goose Up

-- Enable pg_trgm for efficient substring/ILIKE search via GIN indexes.
CREATE EXTENSION IF NOT EXISTS "pg_trgm";

-- Add student lifecycle status column.
ALTER TABLE students
    ADD COLUMN status TEXT NOT NULL DEFAULT 'active';

-- Composite index for the most common list query pattern:
-- school_id + deleted_at + status (all equality filters in ListStudents).
CREATE INDEX idx_students_school_deleted_status
    ON students (school_id, deleted_at, status)
    WHERE deleted_at IS NULL;

-- Composite index supporting the default sort order (created_at DESC).
-- Allows index-only scan for filter + sort without a separate sort step.
CREATE INDEX idx_students_school_deleted_created
    ON students (school_id, deleted_at, created_at DESC)
    WHERE deleted_at IS NULL;

-- GIN trigram indexes for ILIKE '%text%' search on full_name and
-- admission_number. Standard B-tree indexes cannot support leading-wildcard
-- pattern matching; GIN trigram indexes can.
CREATE INDEX idx_students_full_name_trgm
    ON students USING GIN (full_name gin_trgm_ops);

CREATE INDEX idx_students_admission_number_trgm
    ON students USING GIN (admission_number gin_trgm_ops);

-- +goose Down

DROP INDEX IF EXISTS idx_students_school_deleted_created;
DROP INDEX IF EXISTS idx_students_admission_number_trgm;
DROP INDEX IF EXISTS idx_students_full_name_trgm;
DROP INDEX IF EXISTS idx_students_school_deleted_status;
DROP EXTENSION IF EXISTS "pg_trgm";
ALTER TABLE students DROP COLUMN status;
