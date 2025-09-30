-- name: CreateFile :one
INSERT INTO files (
    original_name,
    file_key,
    file_type,
    file_size,
    uploaded_by_id,
    uploaded_by_name,
    visibility,
    category,
    section_id,
    department_id,
    description
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
) RETURNING *;

-- name: GetFile :one
SELECT * FROM files
WHERE id = $1 AND is_deleted = false
LIMIT 1;

-- name: GetFileByKey :one
SELECT * FROM files
WHERE file_key = $1 AND is_deleted = false
LIMIT 1;

-- name: ListFiles :many
SELECT * FROM files
WHERE uploaded_by_id = $1 AND is_deleted = false
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: ListFilesByCategory :many
SELECT * FROM files
WHERE uploaded_by_id = $1 AND category = $2 AND is_deleted = false
ORDER BY created_at DESC
LIMIT $3 OFFSET $4;

-- name: ListAllFiles :many
SELECT * FROM files
WHERE is_deleted = false
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: ListSharedFiles :many
SELECT f.* FROM files f
INNER JOIN file_shares fs ON f.file_key = fs.file_key
WHERE fs.shared_with_id = $1 AND f.is_deleted = false AND fs.is_deleted = false
ORDER BY f.created_at DESC
LIMIT $2 OFFSET $3;

-- name: ListPublicFiles :many
SELECT * FROM files
WHERE visibility = 'public' AND is_deleted = false
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: ListSectionFiles :many
SELECT * FROM files
WHERE section_id = $1 AND visibility IN ('public', 'section') AND is_deleted = false
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: ListDepartmentFiles :many
SELECT * FROM files
WHERE department_id = $1 AND visibility IN ('public', 'department') AND is_deleted = false
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: SearchFiles :many
SELECT * FROM files
WHERE is_deleted = false
  AND ($1::text IS NULL OR to_tsvector('english', original_name || ' ' || COALESCE(description, '')) @@ plainto_tsquery('english', $1))
  AND ($2::text IS NULL OR file_type ILIKE '%' || $2 || '%')
  AND ($3::text IS NULL OR visibility = $3)
  AND ($4::uuid IS NULL OR section_id = $4)
  AND ($5::uuid IS NULL OR department_id = $5)
  AND ($6::text IS NULL OR category = $6)
ORDER BY created_at DESC
LIMIT $7 OFFSET $8;

-- name: UpdateFile :one
UPDATE files
SET 
    original_name = COALESCE($2, original_name),
    visibility = COALESCE($3, visibility),
    section_id = COALESCE($4, section_id),
    department_id = COALESCE($5, department_id),
    description = COALESCE($6, description),
    updated_at = NOW()
WHERE id = $1 AND is_deleted = false
RETURNING *;

-- name: DeleteFile :exec
UPDATE files
SET is_deleted = true, updated_at = NOW()
WHERE id = $1;

-- name: DeleteFileByKey :exec
UPDATE files
SET is_deleted = true, updated_at = NOW()
WHERE file_key = $1;

-- name: CountFilesByUser :one
SELECT COUNT(*) FROM files
WHERE uploaded_by_id = $1 AND is_deleted = false;

-- name: CountFilesByCategory :one
SELECT COUNT(*) FROM files
WHERE uploaded_by_id = $1 AND category = $2 AND is_deleted = false;

-- name: GetTotalFileSizeByUser :one
SELECT COALESCE(SUM(file_size), 0) FROM files
WHERE uploaded_by_id = $1 AND is_deleted = false;

-- name: GetFileStats :one
SELECT 
    COUNT(*) as total_files,
    COALESCE(SUM(file_size), 0) as total_size,
    COUNT(DISTINCT uploaded_by_id) as unique_uploaders
FROM files
WHERE is_deleted = false;
