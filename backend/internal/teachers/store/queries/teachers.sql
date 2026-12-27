-- name: ListTeachers :many
SELECT id, school_id, employee_number, full_name, created_at, updated_at, deleted_at
FROM teachers
WHERE school_id = $1 AND deleted_at IS NULL
ORDER BY full_name
LIMIT $2 OFFSET $3;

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
