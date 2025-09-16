-- name: CreateDepartment :one
INSERT INTO departments (name) VALUES ($1) RETURNING *;

-- name: GetDepartment :one
SELECT * FROM departments WHERE id = $1::uuid LIMIT 1;

-- name: GetDepartmentByName :one
SELECT * FROM departments WHERE name = $1 LIMIT 1;

-- name: ListDepartments :many
SELECT * FROM departments
ORDER BY name
LIMIT $1 OFFSET $2;

-- name: UpdateDepartment :one
UPDATE departments
SET name = $2
WHERE id = $1::uuid
RETURNING *;

-- name: DeleteDepartment :exec
DELETE FROM departments WHERE id = $1::uuid;

-- name: CountDepartments :one
SELECT COUNT(*) FROM departments;
