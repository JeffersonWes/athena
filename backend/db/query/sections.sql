-- name: CreateSection :one
INSERT INTO sections (department_id, name, year) 
VALUES ($1::uuid, $2, $3) RETURNING *;

-- name: GetSection :one
SELECT * FROM sections WHERE id = $1::uuid AND is_deleted = false LIMIT 1;

-- name: ListSections :many
SELECT * FROM sections
WHERE is_deleted = false
ORDER BY department_id, year, name
LIMIT $1 OFFSET $2;

-- name: ListSectionsByDepartment :many
SELECT * FROM sections
WHERE department_id = $1::uuid AND is_deleted = false
ORDER BY year, name
LIMIT $2 OFFSET $3;

-- name: ListSectionsByYear :many
SELECT * FROM sections
WHERE year = $1 AND is_deleted = false
ORDER BY department_id, name
LIMIT $2 OFFSET $3;

-- name: UpdateSection :one
UPDATE sections
SET department_id = $2::uuid, name = $3, year = $4
WHERE id = $1::uuid AND is_deleted = false
RETURNING *;

-- name: DeleteSection :exec
UPDATE sections
SET is_deleted = true
WHERE id = $1::uuid;

-- name: CountSections :one
SELECT COUNT(*) FROM sections WHERE is_deleted = false;
