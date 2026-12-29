-- name: CreateAcademicTerm :one
INSERT INTO academic_terms (school_id, academic_year_id, term_name, start_date, end_date, sort_order, is_active, is_locked)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id, school_id, academic_year_id, term_name, start_date, end_date, sort_order, is_active, is_locked, created_at;

-- name: ListAcademicTerms :many
SELECT at.id, at.school_id, at.academic_year_id, at.term_name, at.start_date,
       at.end_date, at.sort_order, at.is_active, at.is_locked, at.created_at
FROM academic_terms at
WHERE at.school_id = $1 AND at.academic_year_id = $2
ORDER BY at.sort_order
LIMIT $3 OFFSET $4;

-- name: UpdateAcademicTerm :execresult
UPDATE academic_terms
SET term_name = $4, start_date = $5, end_date = $6, sort_order = $7, is_active = $8, is_locked = $9
WHERE id = $1 AND school_id = $2 AND academic_year_id = $3;

-- name: GetAcademicYearByID :one
SELECT ay.id, ay.school_id, ay.year_label, ay.start_date, ay.end_date,
       ay.is_active, ay.is_locked, ay.created_at, ay.updated_at
FROM academic_years ay
WHERE ay.id = $1 AND ay.deleted_at IS NULL;

-- name: GetAcademicTermByID :one
SELECT at.id, at.school_id, at.academic_year_id, at.term_name, at.start_date,
       at.end_date, at.sort_order, at.is_active, at.is_locked, at.created_at
FROM academic_terms at
WHERE at.id = $1 AND at.school_id = $2;

-- name: GetActiveAcademicTerm :one
SELECT at.id, at.school_id, at.academic_year_id, at.term_name, at.start_date,
       at.end_date, at.sort_order, at.is_active, at.is_locked, at.created_at
FROM academic_terms at
WHERE at.school_id = $1 AND at.academic_year_id = $2 AND at.is_active = TRUE;

-- name: UpsertAcademicTerm :one
INSERT INTO academic_terms (school_id, academic_year_id, term_name, start_date, end_date, sort_order, is_active, is_locked)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (school_id, academic_year_id, sort_order) DO UPDATE SET
  term_name = EXCLUDED.term_name,
  start_date = EXCLUDED.start_date,
  end_date = EXCLUDED.end_date,
  is_active = EXCLUDED.is_active,
  is_locked = EXCLUDED.is_locked,
  updated_at = NOW()
RETURNING id, school_id, academic_year_id, term_name, start_date, end_date, sort_order, is_active, is_locked, created_at;
