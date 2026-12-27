-- +goose Up

-- Composite index for the common list query pattern:
-- school_id + education_level_id (both equality filters in ListSchoolSubjects).
CREATE INDEX idx_school_subjects_school_level
    ON school_subjects (school_id, education_level_id);

-- GIN trigram indexes for ILIKE '%text%' search on code and name.
CREATE INDEX idx_school_subjects_code_trgm
    ON school_subjects USING GIN (code gin_trgm_ops);

CREATE INDEX idx_school_subjects_name_trgm
    ON school_subjects USING GIN (name gin_trgm_ops);

-- +goose Down

DROP INDEX IF EXISTS idx_school_subjects_name_trgm;
DROP INDEX IF EXISTS idx_school_subjects_code_trgm;
DROP INDEX IF EXISTS idx_school_subjects_school_level;
