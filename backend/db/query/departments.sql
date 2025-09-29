-- name: CreateDepartment :one
INSERT INTO departments (name) VALUES ($1) RETURNING *;

-- name: GetDepartment :one
SELECT * FROM departments WHERE id = $1::uuid AND is_deleted = false LIMIT 1;

-- name: GetDepartmentByName :one
SELECT * FROM departments WHERE name = $1 AND is_deleted = false LIMIT 1;

-- name: ListDepartments :many
SELECT * FROM departments
WHERE is_deleted = false
ORDER BY name
LIMIT $1 OFFSET $2;

-- name: UpdateDepartment :one
UPDATE departments
SET name = $2
WHERE id = $1::uuid AND is_deleted = false
RETURNING *;

-- name: DeleteDepartment :exec
UPDATE departments
SET is_deleted = true
WHERE id = $1::uuid;

-- name: CountDepartments :one
SELECT COUNT(*) FROM departments WHERE is_deleted = false;
