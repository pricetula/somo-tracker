-- +goose Up

-- Add explicit lock state to academic years. Locked years are read-only:
-- no label/date changes and no new terms can be created under them.
ALTER TABLE academic_years
    ADD COLUMN is_locked BOOLEAN NOT NULL DEFAULT FALSE;

-- Add active, lock, and updated_at to academic terms. One active term per year
-- allows preparing future terms (e.g. January next year) while the
-- current term is still active.
ALTER TABLE academic_terms
    ADD COLUMN is_active BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN is_locked BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();

-- One active term per (school, academic_year).
CREATE UNIQUE INDEX uq_academic_terms_active_year
    ON academic_terms (school_id, academic_year_id)
    WHERE is_active = TRUE;

-- Scope attendance records to a specific term within the academic year.
ALTER TABLE attendance_records
    ADD COLUMN term_id UUID NOT NULL REFERENCES academic_terms(id);

CREATE INDEX idx_attendance_records_term ON attendance_records (term_id);

-- +goose Down

DROP INDEX IF EXISTS idx_attendance_records_term;

ALTER TABLE attendance_records
    DROP COLUMN term_id;

DROP INDEX IF EXISTS uq_academic_terms_active_year;

ALTER TABLE academic_terms
    DROP COLUMN updated_at,
    DROP COLUMN is_locked,
    DROP COLUMN is_active;

ALTER TABLE academic_years
    DROP COLUMN is_locked;
