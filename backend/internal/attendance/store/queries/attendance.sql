-- name: ListAttendance :many
SELECT ar.id, ar.school_id, ar.student_id, ar.class_id, ar.academic_year_id,
       ar.term_id, ar.attendance_date, ar.status, ar.recorded_by_teacher_id,
       ar.recorded_at, ar.updated_at
FROM attendance_records ar
WHERE ar.school_id = $1
  AND ($2::uuid IS NULL OR ar.class_id = $2)
  AND ($3::uuid IS NULL OR ar.student_id = $3)
  AND ($4::date IS NULL OR ar.attendance_date = $4)
  AND ($5::date IS NULL OR ar.attendance_date >= $5)
  AND ($6::date IS NULL OR ar.attendance_date <= $6)
  AND ($7::uuid IS NULL OR ar.academic_year_id = $7)
ORDER BY ar.attendance_date DESC, ar.recorded_at DESC
LIMIT $8 OFFSET $9;

-- name: GetAttendanceByDate :many
SELECT ar.id, ar.school_id, ar.student_id, ar.class_id, ar.academic_year_id,
       ar.term_id, ar.attendance_date, ar.status, ar.recorded_by_teacher_id,
       ar.recorded_at, ar.updated_at
FROM attendance_records ar
WHERE ar.school_id = $1 AND ar.attendance_date = $2
ORDER BY ar.student_id;

-- name: GetAttendanceByStudent :many
SELECT ar.id, ar.school_id, ar.student_id, ar.class_id, ar.academic_year_id,
       ar.term_id, ar.attendance_date, ar.status, ar.recorded_by_teacher_id,
       ar.recorded_at, ar.updated_at
FROM attendance_records ar
WHERE ar.school_id = $1 AND ar.student_id = $2
  AND ($3::date IS NULL OR ar.attendance_date >= $3)
  AND ($4::date IS NULL OR ar.attendance_date <= $4)
ORDER BY ar.attendance_date DESC;

-- name: GetAttendanceByID :one
SELECT ar.id, ar.school_id, ar.student_id, ar.class_id, ar.academic_year_id,
       ar.term_id, ar.attendance_date, ar.status, ar.recorded_by_teacher_id,
       ar.recorded_at, ar.updated_at
FROM attendance_records ar
WHERE ar.id = $1 AND ar.school_id = $2;

-- name: CreateAttendance :one
INSERT INTO attendance_records (school_id, student_id, class_id, academic_year_id,
                                term_id, attendance_date, status, recorded_by_teacher_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id, school_id, student_id, class_id, academic_year_id,
          term_id, attendance_date, status, recorded_by_teacher_id, recorded_at, updated_at;

-- name: UpdateAttendance :exec
UPDATE attendance_records
SET status = $2,
    updated_at = NOW()
WHERE id = $1 AND school_id = $3;

-- name: UpsertAttendance :one
INSERT INTO attendance_records (school_id, student_id, class_id, academic_year_id,
                                term_id, attendance_date, status, recorded_by_teacher_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (student_id, attendance_date) DO UPDATE SET
    class_id = EXCLUDED.class_id,
    academic_year_id = EXCLUDED.academic_year_id,
    term_id = EXCLUDED.term_id,
    status = EXCLUDED.status,
    recorded_by_teacher_id = EXCLUDED.recorded_by_teacher_id,
    updated_at = NOW()
RETURNING id, school_id, student_id, class_id, academic_year_id,
          term_id, attendance_date, status, recorded_by_teacher_id, recorded_at, updated_at;

-- name: CheckTeacherAssignedToClass :one
SELECT EXISTS (
    SELECT 1 FROM teacher_qualifications tq
    JOIN grade_years gy ON tq.education_level_id = gy.education_level_id
    JOIN classes c ON gy.id = c.grade_year_id
    WHERE tq.teacher_id = $1
      AND c.id = $2
      AND c.school_id = $3
);

-- name: GetUserSchoolByID :one
SELECT us.id, us.organization_id, us.user_id, us.school_id, us.role, us.status,
       us.created_at, us.revoked_at
FROM user_schools us
WHERE us.user_id = $1 AND us.school_id = $2 AND us.status = 'ACTIVE' AND us.revoked_at IS NULL;
