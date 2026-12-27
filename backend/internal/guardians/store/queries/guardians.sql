-- name: ListGuardians :many
SELECT id, school_id, full_name, phone, email, relationship, address,
       is_emergency_contact, created_at, updated_at, deleted_at
FROM guardians
WHERE school_id = $1 AND deleted_at IS NULL
  AND ($2::text = '' OR full_name ILIKE '%' || $2 || '%' OR phone ILIKE '%' || $2 || '%' OR email ILIKE '%' || $2 || '%')
ORDER BY
  CASE WHEN $3 = 'full_name' AND $4 = 'asc' THEN full_name END ASC,
  CASE WHEN $3 = 'full_name' AND $4 = 'desc' THEN full_name END DESC,
  CASE WHEN $3 = 'created_at' AND $4 = 'asc' THEN created_at END ASC,
  CASE WHEN $3 = 'created_at' AND $4 = 'desc' THEN created_at END DESC,
  created_at DESC
LIMIT $5 OFFSET $6;

-- name: ListGuardiansCursor :many
SELECT id, school_id, full_name, phone, email, relationship, address,
       is_emergency_contact, created_at, updated_at, deleted_at
FROM guardians
WHERE school_id = $1 AND deleted_at IS NULL
  AND ($2::text = '' OR full_name ILIKE '%' || $2 || '%' OR phone ILIKE '%' || $2 || '%' OR email ILIKE '%' || $2 || '%')
  AND (created_at, id) > ($3::timestamptz, $4::uuid)
ORDER BY created_at DESC, id DESC
LIMIT $5;

-- name: GetGuardianByID :one
SELECT id, school_id, full_name, phone, email, relationship, address,
       is_emergency_contact, created_at, updated_at, deleted_at
FROM guardians
WHERE id = $1 AND school_id = $2 AND deleted_at IS NULL;

-- name: GetGuardianByPhone :one
SELECT id FROM guardians
WHERE school_id = $1 AND phone = $2 AND deleted_at IS NULL;

-- name: CreateGuardian :one
INSERT INTO guardians (school_id, full_name, phone, email, relationship, address, is_emergency_contact)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, school_id, full_name, phone, email, relationship, address,
          is_emergency_contact, created_at, updated_at, deleted_at;

-- name: UpdateGuardian :exec
UPDATE guardians
SET full_name = $2,
    phone = $3,
    email = $4,
    relationship = $5,
    address = $6,
    is_emergency_contact = $7,
    updated_at = NOW()
WHERE id = $1 AND school_id = $8 AND deleted_at IS NULL;

-- name: SoftDeleteGuardian :exec
UPDATE guardians
SET deleted_at = NOW(), updated_at = NOW()
WHERE id = $1 AND school_id = $2 AND deleted_at IS NULL;

-- name: ListStudentGuardians :many
SELECT id, student_id, guardian_id, is_primary, created_at, updated_at
FROM student_guardians
WHERE student_id = $1
ORDER BY is_primary DESC, created_at;

-- name: CreateStudentGuardian :one
INSERT INTO student_guardians (student_id, guardian_id, is_primary)
VALUES ($1, $2, $3)
RETURNING id, student_id, guardian_id, is_primary, created_at, updated_at;

-- name: GetStudentGuardianLink :one
SELECT id, student_id, guardian_id, is_primary, created_at, updated_at
FROM student_guardians
WHERE student_id = $1 AND guardian_id = $2;

-- name: DeleteStudentGuardian :exec
DELETE FROM student_guardians
WHERE id = $1;

-- name: GetUserSchoolByID :one
SELECT us.id, us.organization_id, us.user_id, us.school_id, us.role, us.status,
       us.created_at, us.revoked_at
FROM user_schools us
WHERE us.user_id = $1 AND us.school_id = $2 AND us.status = 'ACTIVE' AND us.revoked_at IS NULL;
