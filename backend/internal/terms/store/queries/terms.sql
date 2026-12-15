-- name: CreateAcademicTerm :one
INSERT INTO academic_terms (school_id, academic_year_id, term_name, start_date, end_date, sort_order)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, school_id, academic_year_id, term_name, start_date, end_date, sort_order, created_at;

-- name: ListAcademicTerms :many
SELECT at.id, at.school_id, at.academic_year_id, at.term_name, at.start_date,
       at.end_date, at.sort_order, at.created_at
FROM academic_terms at
WHERE at.school_id = $1 AND at.academic_year_id = $2
ORDER BY at.sort_order
LIMIT $3 OFFSET $4;

-- name: UpdateAcademicTerm :execresult
UPDATE academic_terms
SET term_name = $4, start_date = $5, end_date = $6, sort_order = $7
WHERE id = $1 AND school_id = $2 AND academic_year_id = $3;

-- name: GetAcademicYearByID :one
SELECT ay.id, ay.school_id, ay.year_label, ay.start_date, ay.end_date,
       ay.is_active, ay.created_at, ay.updated_at
FROM academic_years ay
WHERE ay.id = $1 AND ay.deleted_at IS NULL;

-- name: UpsertAcademicTerm :one
INSERT INTO academic_terms (school_id, academic_year_id, term_name, start_date, end_date, sort_order)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (school_id, academic_year_id, sort_order) DO UPDATE SET
  term_name = EXCLUDED.term_name,
  start_date = EXCLUDED.start_date,
  end_date = EXCLUDED.end_date
RETURNING id, school_id, academic_year_id, term_name, start_date, end_date, sort_order, created_at;
