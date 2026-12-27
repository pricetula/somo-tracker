-- name: ListGradeYears :many
SELECT id, school_id, education_level_id, grade_name, grade_number,
       is_active, created_at, updated_at
FROM grade_years
WHERE school_id = $1 AND is_active = TRUE
ORDER BY grade_number, grade_name
LIMIT $2 OFFSET $3;

-- name: GetGradeYearByID :one
SELECT id, school_id, education_level_id, grade_name, grade_number,
       is_active, created_at, updated_at
FROM grade_years
WHERE id = $1 AND school_id = $2;

-- name: CreateGradeYear :one
INSERT INTO grade_years (school_id, education_level_id, grade_name, grade_number, is_active)
VALUES ($1, $2, $3, $4, TRUE)
RETURNING id, school_id, education_level_id, grade_name, grade_number, is_active, created_at, updated_at;

-- name: UpdateGradeYear :exec
UPDATE grade_years
SET education_level_id = $2,
    grade_name = $3,
    grade_number = $4,
    is_active = $5,
    updated_at = NOW()
WHERE id = $1 AND school_id = $6;

-- name: ListStreams :many
SELECT id, school_id, name, sort_order, is_active, created_at, updated_at
FROM streams
WHERE school_id = $1 AND is_active = TRUE
ORDER BY sort_order, name
LIMIT $2 OFFSET $3;

-- name: GetStreamByID :one
SELECT id, school_id, name, sort_order, is_active, created_at, updated_at
FROM streams
WHERE id = $1 AND school_id = $2;

-- name: CreateStream :one
INSERT INTO streams (school_id, name, sort_order, is_active)
VALUES ($1, $2, $3, TRUE)
RETURNING id, school_id, name, sort_order, is_active, created_at, updated_at;

-- name: UpdateStream :exec
UPDATE streams
SET name = $2,
    sort_order = $3,
    is_active = $4,
    updated_at = NOW()
WHERE id = $1 AND school_id = $5;

-- name: ListClasses :many
SELECT c.id, c.school_id, c.grade_year_id, c.stream_id, c.class_name,
       c.is_active, c.created_at, c.updated_at
FROM classes c
WHERE c.school_id = $1 AND c.is_active = TRUE
ORDER BY c.class_name
LIMIT $2 OFFSET $3;

-- name: GetClassByID :one
SELECT c.id, c.school_id, c.grade_year_id, c.stream_id, c.class_name,
       c.is_active, c.created_at, c.updated_at
FROM classes c
WHERE c.id = $1 AND c.school_id = $2;

-- name: CreateClass :one
INSERT INTO classes (school_id, grade_year_id, stream_id, class_name, is_active)
VALUES ($1, $2, $3, $4, TRUE)
RETURNING id, school_id, grade_year_id, stream_id, class_name, is_active, created_at, updated_at;

-- name: UpdateClass :exec
UPDATE classes
SET grade_year_id = $2,
    stream_id = $3,
    class_name = $4,
    is_active = $5,
    updated_at = NOW()
WHERE id = $1 AND school_id = $6;

-- name: GetUserSchoolByID :one
SELECT us.id, us.organization_id, us.user_id, us.school_id, us.role, us.status,
       us.created_at, us.revoked_at
FROM user_schools us
WHERE us.user_id = $1 AND us.school_id = $2 AND us.status = 'ACTIVE' AND us.revoked_at IS NULL;
