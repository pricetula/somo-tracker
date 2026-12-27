-- name: ListStudents :many
SELECT s.id, s.school_id, s.admission_number, s.full_name, s.date_of_birth,
       s.created_at, s.updated_at, s.deleted_at, s.status
FROM students s
WHERE s.school_id = $1
  AND s.deleted_at IS NULL
  AND ($2::text = '' OR s.full_name ILIKE '%' || $2 || '%' OR s.admission_number ILIKE '%' || $2 || '%')
  AND ($3::text = '' OR s.status = ANY(string_to_array($3, ',')))
ORDER BY
  CASE WHEN $4 = 'full_name' AND $5 = 'asc' THEN s.full_name END ASC,
  CASE WHEN $4 = 'full_name' AND $5 = 'desc' THEN s.full_name END DESC,
  CASE WHEN $4 = 'admission_number' AND $5 = 'asc' THEN s.admission_number END ASC,
  CASE WHEN $4 = 'admission_number' AND $5 = 'desc' THEN s.admission_number END DESC,
  CASE WHEN $4 = 'created_at' AND $5 = 'asc' THEN s.created_at END ASC,
  CASE WHEN $4 = 'created_at' AND $5 = 'desc' THEN s.created_at END DESC,
  s.created_at DESC
LIMIT $6 OFFSET $7;

-- name: ListStudentsCursor :many
SELECT s.id, s.school_id, s.admission_number, s.full_name, s.date_of_birth,
       s.created_at, s.updated_at, s.deleted_at, s.status
FROM students s
WHERE s.school_id = $1
  AND s.deleted_at IS NULL
  AND ($2::text = '' OR s.full_name ILIKE '%' || $2 || '%' OR s.admission_number ILIKE '%' || $2 || '%')
  AND ($3::text = '' OR s.status = ANY(string_to_array($3, ',')))
  AND (s.created_at, s.id) > ($4::timestamptz, $5::uuid)
ORDER BY s.created_at DESC, s.id DESC
LIMIT $6;

-- name: GetStudentByID :one
SELECT s.id, s.school_id, s.admission_number, s.full_name, s.date_of_birth,
       s.created_at, s.updated_at, s.deleted_at, s.status
FROM students s
WHERE s.id = $1 AND s.school_id = $2 AND s.deleted_at IS NULL;

-- name: GetStudentByAdmissionNumber :one
SELECT id FROM students
WHERE school_id = $1 AND admission_number = $2 AND deleted_at IS NULL;

-- name: CreateStudent :one
INSERT INTO students (school_id, admission_number, full_name, date_of_birth)
VALUES ($1, $2, $3, $4)
RETURNING id, school_id, admission_number, full_name, date_of_birth, created_at, updated_at, deleted_at, status;

-- name: UpdateStudent :exec
UPDATE students
SET full_name = $2,
    date_of_birth = $3,
    updated_at = NOW()
WHERE id = $1 AND school_id = $4 AND deleted_at IS NULL;

-- name: SoftDeleteStudent :exec
UPDATE students
SET deleted_at = NOW(), updated_at = NOW()
WHERE id = $1 AND school_id = $2 AND deleted_at IS NULL;

-- name: GetActiveEnrollment :one
SELECT e.id, e.student_id, e.class_id, e.academic_year_id, e.status,
       e.created_at, e.updated_at
FROM enrollments e
WHERE e.student_id = $1 AND e.academic_year_id = $2 AND e.status = 'active';

-- name: CreateEnrollment :one
INSERT INTO enrollments (school_id, student_id, class_id, academic_year_id, status)
VALUES ($1, $2, $3, $4, 'active')
RETURNING id, school_id, student_id, class_id, academic_year_id, status, created_at, updated_at;

-- name: WithdrawEnrollment :exec
UPDATE enrollments
SET status = 'withdrawn', updated_at = NOW()
WHERE student_id = $1 AND academic_year_id = $2 AND status = 'active';

-- name: WithdrawAllEnrollmentsForStudent :exec
UPDATE enrollments
SET status = 'withdrawn', updated_at = NOW()
WHERE student_id = $1 AND status = 'active';

-- name: GetClassByID :one
SELECT c.id, c.school_id, c.grade_year_id, c.stream_id, c.class_name, c.is_active
FROM classes c
WHERE c.id = $1 AND c.school_id = $2;

-- name: GetAcademicYearByID :one
SELECT ay.id, ay.school_id, ay.year_label AS name, ay.start_date, ay.end_date, ay.is_active AS status,
       ay.created_at, ay.updated_at, ay.deleted_at
FROM academic_years ay
WHERE ay.id = $1 AND ay.school_id = $2 AND ay.deleted_at IS NULL;

-- name: GetUserSchoolByID :one
SELECT us.id, us.organization_id, us.user_id, us.school_id, us.role, us.status,
       us.created_at, us.revoked_at
FROM user_schools us
WHERE us.user_id = $1 AND us.school_id = $2 AND us.status = 'ACTIVE' AND us.revoked_at IS NULL;
