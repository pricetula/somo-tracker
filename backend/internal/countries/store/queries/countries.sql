-- name: ListCountries :many
SELECT id, name, code, created_at, updated_at
FROM countries
ORDER BY name
LIMIT $1 OFFSET $2;

-- name: GetCountry :one
SELECT id, name, code, created_at, updated_at
FROM countries
WHERE id = $1;
