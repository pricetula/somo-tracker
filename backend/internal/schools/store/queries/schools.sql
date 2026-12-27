-- name: ListSchoolsByUser :many
SELECT s.id, s.organization_id, s.name, s.status, s.created_at, s.updated_at, s.deleted_at
FROM schools s
JOIN user_schools us ON us.school_id = s.id AND us.organization_id = s.organization_id
WHERE us.user_id = $1 AND us.status = 'ACTIVE' AND s.deleted_at IS NULL
ORDER BY s.name
LIMIT $2 OFFSET $3;

-- name: GetUserSchoolByID :one
SELECT us.id, us.organization_id, us.user_id, us.school_id, us.role, us.status, us.created_at, us.revoked_at
FROM user_schools us
WHERE us.user_id = $1 AND us.school_id = $2 AND us.status = 'ACTIVE' AND us.revoked_at IS NULL;

-- name: GetSchoolByID :one
SELECT s.id, s.organization_id, s.name, s.country_id, s.education_system_id,
       s.school_type, s.language_of_instruction, s.registration_number,
       s.status, s.created_at, s.updated_at, s.deleted_at
FROM schools s
WHERE s.id = $1 AND s.deleted_at IS NULL;

-- name: CreateSchool :one
INSERT INTO schools (organization_id, name, country_id, education_system_id, status)
VALUES ($1, $2, $3, $4, 'ACTIVE')
RETURNING id, organization_id, name, country_id, education_system_id, status, created_at, updated_at, deleted_at;

-- name: UpdateSchool :exec
UPDATE schools
SET name = $2,
    school_type = $3,
    language_of_instruction = $4,
    updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL;

-- name: DeleteSchool :exec
UPDATE schools
SET deleted_at = NOW()
WHERE id = $1 AND deleted_at IS NULL;

-- name: GetSchoolGradingScale :one
SELECT sgs.id, sgs.school_id, sgs.education_system_id, sgs.name,
       sgs.is_default, sgs.is_active, sgs.created_at, sgs.updated_at
FROM school_grading_scales sgs
WHERE sgs.school_id = $1 AND sgs.is_active = TRUE
LIMIT 1;

-- name: ListSchoolGradingBands :many
SELECT sgb.id, sgb.school_grading_scale_id, sgb.grade, sgb.scale_type,
       sgb.rubric_level, sgb.min_score, sgb.max_score, sgb.sort_order,
       sgb.created_at, sgb.updated_at
FROM school_grading_bands sgb
JOIN school_grading_scales sgs ON sgs.id = sgb.school_grading_scale_id
WHERE sgs.school_id = $1 AND sgs.is_active = TRUE
ORDER BY sgb.sort_order;

-- name: UpsertSchoolGradingScale :one
INSERT INTO school_grading_scales (school_id, education_system_id, name, is_default, is_active)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (school_id, name) DO UPDATE SET
  education_system_id = EXCLUDED.education_system_id,
  is_default = EXCLUDED.is_default,
  is_active = EXCLUDED.is_active,
  updated_at = NOW()
RETURNING id, school_id, education_system_id, name, is_default, is_active, created_at, updated_at;

-- name: UpsertSchoolGradingBand :one
INSERT INTO school_grading_bands (school_grading_scale_id, grade, scale_type, rubric_level, min_score, max_score, sort_order)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (school_grading_scale_id, grade) DO UPDATE SET
  scale_type = EXCLUDED.scale_type,
  rubric_level = EXCLUDED.rubric_level,
  min_score = EXCLUDED.min_score,
  max_score = EXCLUDED.max_score,
  sort_order = EXCLUDED.sort_order,
  updated_at = NOW()
RETURNING id, school_grading_scale_id, grade, scale_type, rubric_level, min_score, max_score, sort_order, created_at, updated_at;

-- name: ListSchoolSubjects :many
SELECT ss.id, ss.school_id, ss.education_level_id, ss.code, ss.name,
       ss.is_compulsory, ss.is_active, ss.created_at
FROM school_subjects ss
WHERE ss.school_id = $1 AND ss.is_active = TRUE
ORDER BY ss.code
LIMIT $2 OFFSET $3;

-- name: UpsertSchoolSubject :one
INSERT INTO school_subjects (school_id, education_level_id, code, name, is_compulsory, is_active)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (school_id, education_level_id, code) DO UPDATE SET
  name = EXCLUDED.name,
  is_compulsory = EXCLUDED.is_compulsory,
  is_active = EXCLUDED.is_active
RETURNING id, school_id, education_level_id, code, name, is_compulsory, is_active, created_at;

-- name: UpdateSchoolSubjectFlags :exec
UPDATE school_subjects
SET is_compulsory = $2,
    is_active = $3,
    updated_at = NOW()
WHERE id = $1 AND school_id = $4;

-- name: GetSchoolGradingBandByID :one
SELECT sgb.id, sgb.school_grading_scale_id, sgb.grade, sgb.scale_type,
       sgb.rubric_level, sgb.min_score, sgb.max_score, sgb.sort_order,
       sgb.created_at, sgb.updated_at
FROM school_grading_bands sgb
JOIN school_grading_scales sgs ON sgs.id = sgb.school_grading_scale_id
WHERE sgb.id = $1 AND sgs.school_id = $2;

-- name: UpdateSchoolGradingBand :exec
UPDATE school_grading_bands sgb
SET grade = $2,
    scale_type = $3,
    rubric_level = $4,
    min_score = $5,
    max_score = $6,
    sort_order = $7,
    updated_at = NOW()
FROM school_grading_scales sgs
WHERE sgb.id = $1
  AND sgb.school_grading_scale_id = sgs.id
  AND sgs.school_id = $8
  AND sgs.is_active = TRUE;

-- name: UpsertGradeYear :one
INSERT INTO grade_years (school_id, education_level_id, grade_name, grade_number, is_active)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (school_id, education_level_id, grade_number) DO UPDATE SET
  grade_name = EXCLUDED.grade_name,
  is_active = EXCLUDED.is_active,
  updated_at = NOW()
RETURNING id;

-- name: UpsertStream :one
INSERT INTO streams (school_id, name, sort_order, is_active)
VALUES ($1, $2, $3, $4)
ON CONFLICT (school_id, name) DO UPDATE SET
  sort_order = EXCLUDED.sort_order,
  is_active = EXCLUDED.is_active,
  updated_at = NOW()
RETURNING id, school_id, name, sort_order, is_active, created_at, updated_at;

-- name: UpsertClass :one
INSERT INTO classes (school_id, grade_year_id, stream_id, class_name, is_active)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (grade_year_id, stream_id) DO UPDATE SET
  class_name = EXCLUDED.class_name,
  is_active = EXCLUDED.is_active,
  updated_at = NOW()
RETURNING id, school_id, grade_year_id, stream_id, class_name, is_active, created_at, updated_at;

-- name: CreateSchoolSeedingOutbox :one
INSERT INTO school_seeding_outbox (school_id, education_system_id, status, attempts, next_attempt_at, created_at, updated_at)
VALUES ($1, $2, 'pending', 0, NOW(), NOW(), NOW())
RETURNING id, school_id, education_system_id, status, attempts, next_attempt_at, created_at, updated_at;

-- name: ClaimNextPendingSchoolSeedingOutbox :one
SELECT id, school_id, education_system_id, status, attempts, next_attempt_at, created_at, updated_at
FROM school_seeding_outbox
WHERE status = 'pending' AND next_attempt_at <= NOW()
ORDER BY next_attempt_at ASC
FOR UPDATE SKIP LOCKED;

-- name: MarkSchoolSeedingOutboxSent :exec
UPDATE school_seeding_outbox
SET status = 'sent', updated_at = NOW()
WHERE id = $1;

-- name: MarkSchoolSeedingOutboxFailed :exec
UPDATE school_seeding_outbox
SET status = $2, attempts = $3, next_attempt_at = $4, updated_at = NOW()
WHERE id = $1;

-- name: ListSchoolSubjectsWithLevel :many
SELECT ss.id, ss.school_id, ss.education_level_id, ss.code, ss.name,
       ss.is_compulsory, ss.is_active, ss.created_at,
       el.id AS education_level_id__1, el.name AS level_name, el.sort_order
FROM school_subjects ss
JOIN education_levels el ON el.id = ss.education_level_id
WHERE ss.school_id = $1
  AND ($2::uuid IS NULL OR ss.education_level_id = $2)
  AND ($3::text = '' OR ss.code ILIKE '%' || $3 || '%' OR ss.name ILIKE '%' || $3 || '%')
  AND ($4 = '' OR ss.is_compulsory = ($4 = 'true'))
  AND ($5 = '' OR ss.is_active = ($5 = 'true'))
ORDER BY
  CASE WHEN $6 = 'code' AND $7 = 'asc' THEN ss.code END ASC,
  CASE WHEN $6 = 'code' AND $7 = 'desc' THEN ss.code END DESC,
  CASE WHEN $6 = 'name' AND $7 = 'asc' THEN ss.name END ASC,
  CASE WHEN $6 = 'name' AND $7 = 'desc' THEN ss.name END DESC,
  CASE WHEN $6 = 'level_name' AND $7 = 'asc' THEN el.name END ASC,
  CASE WHEN $6 = 'level_name' AND $7 = 'desc' THEN el.name END DESC,
  el.sort_order ASC, ss.code ASC
LIMIT $8 OFFSET $9;

-- name: GetSchoolSubjectByID :one
SELECT ss.id, ss.school_id, ss.education_level_id, ss.code, ss.name,
       ss.is_compulsory, ss.is_active, ss.created_at
FROM school_subjects ss
WHERE ss.id = $1 AND ss.school_id = $2;
