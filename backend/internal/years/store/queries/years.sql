-- name: CreateAcademicYear :one
INSERT INTO academic_years (school_id, year_label, start_date, end_date, is_active, is_locked)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, school_id, year_label, start_date, end_date, is_active, is_locked, created_at, updated_at;

-- name: ListAcademicYearsPage :many
SELECT ay.id, ay.school_id, ay.year_label, ay.start_date, ay.end_date,
       ay.is_active, ay.is_locked, ay.created_at, ay.updated_at
FROM academic_years ay
WHERE ay.school_id = $1 AND ay.deleted_at IS NULL
ORDER BY ay.start_date DESC
LIMIT $2 OFFSET $3;

-- name: UpdateAcademicYear :exec
UPDATE academic_years
SET year_label = $3, start_date = $4, end_date = $5, is_active = $6, is_locked = $7, updated_at = NOW()
WHERE id = $1 AND school_id = $2 AND deleted_at IS NULL;

-- name: GetAcademicYearByID :one
SELECT ay.id, ay.school_id, ay.year_label, ay.start_date, ay.end_date,
       ay.is_active, ay.is_locked, ay.created_at, ay.updated_at
FROM academic_years ay
WHERE ay.id = $1 AND ay.deleted_at IS NULL;

-- name: GetActiveAcademicYear :one
SELECT ay.id, ay.school_id, ay.year_label, ay.start_date, ay.end_date,
       ay.is_active, ay.is_locked, ay.created_at, ay.updated_at
FROM academic_years ay
WHERE ay.school_id = $1 AND ay.is_active = TRUE AND ay.deleted_at IS NULL;

-- name: UpsertAcademicYear :one
INSERT INTO academic_years (school_id, year_label, start_date, end_date, is_active, is_locked)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (school_id, year_label) DO UPDATE SET
  start_date = EXCLUDED.start_date,
  end_date = EXCLUDED.end_date,
  is_active = EXCLUDED.is_active,
  is_locked = EXCLUDED.is_locked,
  updated_at = NOW()
RETURNING id, school_id, year_label, start_date, end_date, is_active, is_locked, created_at, updated_at;
