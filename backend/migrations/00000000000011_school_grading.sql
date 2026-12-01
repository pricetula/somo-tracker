-- +goose Up

-- School grading scales: school-specific override of the education system default grading scale.
-- When a school is created with an education_system_id, the system default grading scale
-- is copied here so the school admin can override grades/bands for their school only.
CREATE TABLE school_grading_scales (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    school_id UUID NOT NULL REFERENCES schools(id) ON DELETE CASCADE,
    education_system_id UUID NOT NULL REFERENCES education_systems(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    is_default BOOL NOT NULL DEFAULT FALSE,
    is_active BOOL NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (school_id, name),
    UNIQUE (id, school_id)
);

CREATE INDEX idx_school_grading_scales_school ON school_grading_scales (school_id);
CREATE INDEX idx_school_grading_scales_system ON school_grading_scales (education_system_id);

-- School grading bands: school-specific grade bands within a school grading scale.
-- Supports both percentage-based and rubric-based grading. Normalized rows only — no JSONB.
CREATE TABLE school_grading_bands (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    school_grading_scale_id UUID NOT NULL REFERENCES school_grading_scales(id) ON DELETE CASCADE,
    grade TEXT NOT NULL,
    scale_type TEXT NOT NULL DEFAULT 'percentage',
    rubric_level TEXT,
    min_score DECIMAL NOT NULL,
    max_score DECIMAL NOT NULL,
    sort_order INT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_school_rubric_level_check CHECK (
        (scale_type = 'percentage' AND rubric_level IS NULL)
        OR (scale_type = 'rubric' AND rubric_level IS NOT NULL)
    ),
    CONSTRAINT chk_school_score_range CHECK (min_score <= max_score),
    UNIQUE (school_grading_scale_id, grade)
);

CREATE INDEX idx_school_grading_bands_scale ON school_grading_bands (school_grading_scale_id);

-- +goose Down

DROP TABLE IF EXISTS school_grading_bands;

DROP TABLE IF EXISTS school_grading_scales;
