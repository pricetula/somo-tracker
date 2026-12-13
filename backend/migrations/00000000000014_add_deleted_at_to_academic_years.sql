-- +goose Up

-- Add soft-delete timestamp to academic_years, matching the pattern used by
-- organizations, users, and schools. Several generated queries (GetAcademicYearByID,
-- ListAcademicYearsPage, UpdateAcademicYear) already filter on deleted_at IS NULL.
ALTER TABLE academic_years
    ADD COLUMN deleted_at TIMESTAMPTZ;

CREATE INDEX idx_academic_years_deleted_at ON academic_years (deleted_at) WHERE deleted_at IS NULL;

-- +goose Down

DROP INDEX IF EXISTS idx_academic_years_deleted_at;

ALTER TABLE academic_years
    DROP COLUMN deleted_at;
