-- name: CreateUser :one
INSERT INTO users (
  email, password_hash, full_name, role, department_id, section_id, year
) VALUES (
  $1, $2, $3, $4, $5, $6, $7
) RETURNING *;

-- name: GetUser :one
SELECT * FROM users WHERE id = $1 AND is_deleted = false LIMIT 1;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1 AND is_deleted = false LIMIT 1;

-- name: ListUsers :many
SELECT * FROM users
WHERE is_deleted = false
ORDER BY full_name
LIMIT $1 OFFSET $2;

-- name: ListUsersByRole :many
SELECT * FROM users
WHERE role = $1 AND is_deleted = false
ORDER BY full_name
LIMIT $2 OFFSET $3;

-- name: ListUsersByDepartment :many
SELECT * FROM users
WHERE department_id = $1 AND is_deleted = false
ORDER BY full_name;

-- name: ListUsersBySection :many
SELECT * FROM users
WHERE section_id = $1 AND is_deleted = false
ORDER BY full_name
LIMIT $2 OFFSET $3;

-- name: UpdateUser :one
UPDATE users
SET email = $2, full_name = $3, role = $4, department_id = $5, section_id = $6, year = $7, updated_at = NOW()
WHERE id = $1 AND is_deleted = false
RETURNING *;

-- name: UpdateUserPassword :exec
UPDATE users
SET password_hash = $2, updated_at = NOW()
WHERE id = $1 AND is_deleted = false;

-- name: UpdateUserRole :one
UPDATE users
SET role = $2, updated_at = NOW()
WHERE id = $1 AND is_deleted = false
RETURNING *;

-- name: DeleteUser :exec
UPDATE users
SET is_deleted = true, updated_at = NOW()
WHERE id = $1;

-- name: CountUsers :one
SELECT COUNT(*) FROM users WHERE is_deleted = false;

-- name: CountUsersByRole :one
SELECT COUNT(*) FROM users WHERE role = $1 AND is_deleted = false;

-- name: SetPasswordResetToken :exec
UPDATE users
SET reset_token = $2, reset_token_expires_at = $3, updated_at = NOW()
WHERE email = $1 AND is_deleted = false;

-- name: GetUserByResetToken :one
SELECT * FROM users 
WHERE reset_token = $1 
  AND reset_token_expires_at > NOW() 
  AND is_deleted = false 
LIMIT 1;

-- name: ClearPasswordResetToken :exec
UPDATE users
SET reset_token = NULL, reset_token_expires_at = NULL, updated_at = NOW()
WHERE id = $1;
