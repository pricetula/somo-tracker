-- +goose Up

-- Make academic_years idempotent: unique on school + year_label so re-seeding
-- does not duplicate academic years.
ALTER TABLE academic_years
  ADD CONSTRAINT uq_academic_years_school_label UNIQUE (school_id, year_label);

-- Fix global grading_scales uniqueness when school_id IS NULL.
-- PostgreSQL treats NULL as distinct in a plain UNIQUE constraint, so
-- ON CONFLICT never matches an existing NULL school_id row and a duplicate
-- global scale is inserted on every startup.
-- NULLS NOT DISTINCT makes NULL school_id values treated as equal for
-- uniqueness purposes (supported on PostgreSQL 15+; project uses PG 18).
ALTER TABLE grading_scales
  DROP CONSTRAINT grading_scales_education_system_id_name_school_id_key;

ALTER TABLE grading_scales
  ADD CONSTRAINT uq_grading_scales_system_name_school
  UNIQUE NULLS NOT DISTINCT (education_system_id, name, school_id);

-- +goose Down

ALTER TABLE grading_scales
  DROP CONSTRAINT uq_grading_scales_system_name_school;

ALTER TABLE grading_scales
  ADD CONSTRAINT grading_scales_education_system_id_name_school_id_key
  UNIQUE (education_system_id, name, school_id);

ALTER TABLE academic_years
  DROP CONSTRAINT uq_academic_years_school_label;
