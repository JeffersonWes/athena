-- name: CreateFileShare :one
INSERT INTO file_shares (
    file_key,
    owner_id,
    shared_with_id,
    permission
) VALUES (
    $1, $2, $3, $4
) RETURNING *;

-- name: GetFileShare :one
SELECT * FROM file_shares
WHERE id = $1 AND is_deleted = false
LIMIT 1;

-- name: GetFileShareByKey :one
SELECT * FROM file_shares
WHERE file_key = $1 
  AND owner_id = $2 
  AND shared_with_id = $3 
  AND is_deleted = false
LIMIT 1;

-- name: ListFileSharesByOwner :many
SELECT * FROM file_shares
WHERE owner_id = $1 AND is_deleted = false
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: ListFileSharesWithUser :many
SELECT * FROM file_shares
WHERE shared_with_id = $1 AND is_deleted = false
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: ListFileSharesForFile :many
SELECT * FROM file_shares
WHERE file_key = $1 AND owner_id = $2 AND is_deleted = false
ORDER BY created_at DESC;

-- name: UpdateFileSharePermission :one
UPDATE file_shares
SET permission = $2, updated_at = NOW()
WHERE id = $1 AND is_deleted = false
RETURNING *;

-- name: DeleteFileShare :exec
UPDATE file_shares
SET is_deleted = true, updated_at = NOW()
WHERE id = $1;

-- name: DeleteFileShareByKey :exec
UPDATE file_shares
SET is_deleted = true, updated_at = NOW()
WHERE file_key = $1 AND owner_id = $2 AND shared_with_id = $3;

-- name: CountFileSharesByOwner :one
SELECT COUNT(*) FROM file_shares
WHERE owner_id = $1 AND is_deleted = false;

-- name: CountFileSharesWithUser :one
SELECT COUNT(*) FROM file_shares
WHERE shared_with_id = $1 AND is_deleted = false;
