-- name: CreateSection :one
INSERT INTO sections (department_id, name, year) 
VALUES ($1::uuid, $2, $3) RETURNING *;

-- name: GetSection :one
SELECT * FROM sections WHERE id = $1::uuid LIMIT 1;

-- name: ListSections :many
SELECT * FROM sections
ORDER BY department_id, year, name
LIMIT $1 OFFSET $2;

-- name: ListSectionsByDepartment :many
SELECT * FROM sections
WHERE department_id = $1::uuid
ORDER BY year, name
LIMIT $2 OFFSET $3;

-- name: ListSectionsByYear :many
SELECT * FROM sections
WHERE year = $1
ORDER BY department_id, name
LIMIT $2 OFFSET $3;

-- name: UpdateSection :one
UPDATE sections
SET department_id = $2::uuid, name = $3, year = $4
WHERE id = $1::uuid
RETURNING *;

-- name: DeleteSection :exec
DELETE FROM sections WHERE id = $1::uuid;

-- name: CountSections :one
SELECT COUNT(*) FROM sections;
