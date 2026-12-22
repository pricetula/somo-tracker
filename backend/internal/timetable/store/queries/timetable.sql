-- name: ListPeriods :many
SELECT p.id, p.school_id, p.name, p.start_time, p.end_time, p.sort_order, p.is_break, p.is_active, p.created_at, p.updated_at
FROM periods p
WHERE p.school_id = $1 AND ($2::boolean IS NULL OR p.is_active = $2)
ORDER BY p.sort_order, p.name
LIMIT $3 OFFSET $4;

-- name: GetPeriod :one
SELECT p.id, p.school_id, p.name, p.start_time, p.end_time, p.sort_order, p.is_break, p.is_active, p.created_at, p.updated_at
FROM periods p
WHERE p.id = $1 AND p.school_id = $2;

-- name: CreatePeriod :one
INSERT INTO periods (school_id, name, start_time, end_time, sort_order, is_break, is_active)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, school_id, name, start_time, end_time, sort_order, is_break, is_active, created_at, updated_at;

-- name: UpdatePeriod :exec
UPDATE periods
SET name = $2,
    start_time = $3,
    end_time = $4,
    sort_order = $5,
    is_break = $6,
    is_active = $7,
    updated_at = NOW()
WHERE id = $1 AND school_id = $8;

-- name: DeletePeriod :exec
UPDATE periods
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1 AND school_id = $2;

-- name: ListRooms :many
SELECT r.id, r.school_id, r.name, r.capacity, r.room_type, r.is_active, r.created_at, r.updated_at
FROM rooms r
WHERE r.school_id = $1 AND ($2::boolean IS NULL OR r.is_active = $2)
ORDER BY r.name
LIMIT $3 OFFSET $4;

-- name: GetRoom :one
SELECT r.id, r.school_id, r.name, r.capacity, r.room_type, r.is_active, r.created_at, r.updated_at
FROM rooms r
WHERE r.id = $1 AND r.school_id = $2;

-- name: CreateRoom :one
INSERT INTO rooms (school_id, name, capacity, room_type, is_active)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, school_id, name, capacity, room_type, is_active, created_at, updated_at;

-- name: UpdateRoom :exec
UPDATE rooms
SET name = $2,
    capacity = $3,
    room_type = $4,
    is_active = $5,
    updated_at = NOW()
WHERE id = $1 AND school_id = $6;

-- name: DeleteRoom :exec
UPDATE rooms
SET deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1 AND school_id = $2;

-- name: ListTimetableEntries :many
SELECT te.id, te.school_id, te.academic_term_id, te.class_id, te.subject_id, te.teacher_id,
       te.period_id, te.room_id, te.day_of_week, te.is_active, te.created_at, te.updated_at,
       c.class_name, s.name as subject_name, t.full_name as teacher_name,
       p.name as period_name, p.start_time, p.end_time, p.sort_order,
       r.name as room_name
FROM timetable_entries te
JOIN classes c ON c.id = te.class_id
JOIN school_subjects s ON s.id = te.subject_id
JOIN teachers t ON t.id = te.teacher_id
JOIN periods p ON p.id = te.period_id
JOIN rooms r ON r.id = te.room_id
WHERE te.school_id = $1
  AND ($2::uuid IS NULL OR te.academic_term_id = $2)
  AND ($3::uuid IS NULL OR te.class_id = $3)
  AND ($4::uuid IS NULL OR te.teacher_id = $4)
  AND ($5::int IS NULL OR te.day_of_week = $5)
ORDER BY p.sort_order, te.day_of_week
LIMIT $6 OFFSET $7;

-- name: GetTimetableEntry :one
SELECT te.id, te.school_id, te.academic_term_id, te.class_id, te.subject_id, te.teacher_id,
       te.period_id, te.room_id, te.day_of_week, te.is_active, te.created_at, te.updated_at,
       c.class_name, s.name as subject_name, t.full_name as teacher_name,
       p.name as period_name, p.start_time, p.end_time, p.sort_order,
       r.name as room_name
FROM timetable_entries te
JOIN classes c ON c.id = te.class_id
JOIN school_subjects s ON s.id = te.subject_id
JOIN teachers t ON t.id = te.teacher_id
JOIN periods p ON p.id = te.period_id
JOIN rooms r ON r.id = te.room_id
WHERE te.id = $1 AND te.school_id = $2;

-- name: CreateTimetableEntry :one
INSERT INTO timetable_entries (school_id, academic_term_id, class_id, subject_id, teacher_id, period_id, room_id, day_of_week, is_active)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING id, school_id, academic_term_id, class_id, subject_id, teacher_id, period_id, room_id, day_of_week, is_active, created_at, updated_at;

-- name: UpdateTimetableEntry :exec
UPDATE timetable_entries
SET academic_term_id = $2,
    class_id = $3,
    subject_id = $4,
    teacher_id = $5,
    period_id = $6,
    room_id = $7,
    day_of_week = $8,
    is_active = $9,
    updated_at = NOW()
WHERE id = $1 AND school_id = $10;

-- name: DeleteTimetableEntry :exec
DELETE FROM timetable_entries
WHERE id = $1 AND school_id = $2;

-- name: GetClassWeeklyTimetable :many
SELECT te.id, te.school_id, te.academic_term_id, te.class_id, te.subject_id, te.teacher_id,
       te.period_id, te.room_id, te.day_of_week, te.is_active, te.created_at, te.updated_at,
       s.name as subject_name, t.full_name as teacher_name,
       p.name as period_name, p.start_time, p.end_time, p.sort_order,
       r.name as room_name
FROM timetable_entries te
JOIN school_subjects s ON s.id = te.subject_id
JOIN teachers t ON t.id = te.teacher_id
JOIN periods p ON p.id = te.period_id
JOIN rooms r ON r.id = te.room_id
WHERE te.class_id = $1 AND te.academic_term_id = $2 AND te.is_active = TRUE
ORDER BY p.sort_order, te.day_of_week;

-- name: GetTeacherWeeklyTimetable :many
SELECT te.id, te.school_id, te.academic_term_id, te.class_id, te.subject_id, te.teacher_id,
       te.period_id, te.room_id, te.day_of_week, te.is_active, te.created_at, te.updated_at,
       c.class_name, s.name as subject_name,
       p.name as period_name, p.start_time, p.end_time, p.sort_order,
       r.name as room_name
FROM timetable_entries te
JOIN classes c ON c.id = te.class_id
JOIN school_subjects s ON s.id = te.subject_id
JOIN periods p ON p.id = te.period_id
JOIN rooms r ON r.id = te.room_id
WHERE te.teacher_id = $1 AND te.academic_term_id = $2 AND te.is_active = TRUE
ORDER BY p.sort_order, te.day_of_week;
