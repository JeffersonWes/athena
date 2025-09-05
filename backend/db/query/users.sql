-- name: CreateUser :one
INSERT INTO users (
  email, password_hash, full_name, role, department_id, section_id, year
) VALUES (
  $1, $2, $3, $4, $5, $6, $7
) RETURNING *;

-- name: GetUser :one
SELECT * FROM users WHERE id = $1 LIMIT 1;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1 LIMIT 1;

-- name: ListUsers :many
SELECT * FROM users
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: ListUsersByRole :many
SELECT * FROM users
WHERE role = $1
ORDER BY full_name
LIMIT $2 OFFSET $3;

-- name: ListUsersByDepartment :many
SELECT * FROM users
WHERE department_id = $1
ORDER BY full_name
LIMIT $2 OFFSET $3;

-- name: ListUsersBySection :many
SELECT * FROM users
WHERE section_id = $1
ORDER BY full_name
LIMIT $2 OFFSET $3;

-- name: UpdateUser :one
UPDATE users
SET email = $2, full_name = $3, role = $4, department_id = $5, section_id = $6, year = $7
WHERE id = $1
RETURNING *;

-- name: UpdateUserPassword :exec
UPDATE users
SET password_hash = $2
WHERE id = $1;

-- name: DeleteUser :exec
DELETE FROM users WHERE id = $1;

-- name: CountUsers :one
SELECT COUNT(*) FROM users;

-- name: CountUsersByRole :one
SELECT COUNT(*) FROM users WHERE role = $1;
