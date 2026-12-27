-- name: ListTeachers :many
SELECT t.id, t.school_id, t.employee_number, t.full_name, t.created_at, t.updated_at, t.deleted_at
FROM teachers t
WHERE t.school_id = $1 AND t.deleted_at IS NULL
  AND ($2::text = '' OR t.full_name ILIKE '%' || $2 || '%' OR t.employee_number ILIKE '%' || $2 || '%')
ORDER BY
  CASE WHEN $3 = 'full_name' AND $4 = 'asc' THEN t.full_name END ASC,
  CASE WHEN $3 = 'full_name' AND $4 = 'desc' THEN t.full_name END DESC,
  CASE WHEN $3 = 'created_at' AND $4 = 'asc' THEN t.created_at END ASC,
  CASE WHEN $3 = 'created_at' AND $4 = 'desc' THEN t.created_at END DESC,
  t.created_at DESC
LIMIT $5 OFFSET $6;

-- name: ListTeachersCursor :many
SELECT t.id, t.school_id, t.employee_number, t.full_name, t.created_at, t.updated_at, t.deleted_at
FROM teachers t
WHERE t.school_id = $1 AND t.deleted_at IS NULL
  AND ($2::text = '' OR t.full_name ILIKE '%' || $2 || '%' OR t.employee_number ILIKE '%' || $2 || '%')
  AND (t.created_at, t.id) > ($3::timestamptz, $4::uuid)
ORDER BY t.created_at DESC, t.id DESC
LIMIT $5;

-- name: GetTeacherByID :one
SELECT id, school_id, employee_number, full_name, created_at, updated_at, deleted_at
FROM teachers
WHERE id = $1 AND school_id = $2 AND deleted_at IS NULL;

-- name: GetTeacherByEmployeeNumber :one
SELECT id FROM teachers
WHERE school_id = $1 AND employee_number = $2 AND deleted_at IS NULL;

-- name: CreateTeacher :one
INSERT INTO teachers (school_id, employee_number, full_name)
VALUES ($1, $2, $3)
RETURNING id, school_id, employee_number, full_name, created_at, updated_at, deleted_at;

-- name: UpdateTeacher :exec
UPDATE teachers
SET employee_number = $2,
    full_name = $3,
    updated_at = NOW()
WHERE id = $1 AND school_id = $4 AND deleted_at IS NULL;

-- name: SoftDeleteTeacher :exec
UPDATE teachers
SET deleted_at = NOW(), updated_at = NOW()
WHERE id = $1 AND school_id = $2 AND deleted_at IS NULL;

-- name: GetUserSchoolByID :one
SELECT us.id, us.organization_id, us.user_id, us.school_id, us.role, us.status,
       us.created_at, us.revoked_at
FROM user_schools us
WHERE us.user_id = $1 AND us.school_id = $2 AND us.status = 'ACTIVE' AND us.revoked_at IS NULL;
