-- name: CreateSubject :one
INSERT INTO subjects (name, code, department_id, year, semester, credits) 
VALUES ($1, $2, $3::uuid, $4, $5, $6) RETURNING *;

-- name: GetSubject :one
SELECT * FROM subjects WHERE id = $1::uuid AND is_deleted = false LIMIT 1;

-- name: GetSubjectByCode :one
SELECT * FROM subjects WHERE code = $1 AND is_deleted = false LIMIT 1;

-- name: ListSubjects :many
SELECT * FROM subjects
WHERE is_deleted = false
ORDER BY department_id, year, semester, name
LIMIT $1 OFFSET $2;

-- name: ListSubjectsByDepartment :many
SELECT * FROM subjects
WHERE department_id = $1::uuid AND is_deleted = false
ORDER BY year, semester, name
LIMIT $2 OFFSET $3;

-- name: ListSubjectsByYear :many
SELECT * FROM subjects
WHERE year = $1 AND is_deleted = false
ORDER BY department_id, semester, name
LIMIT $2 OFFSET $3;

-- name: UpdateSubject :one
UPDATE subjects
SET name = $2, code = $3, department_id = $4::uuid, year = $5, semester = $6, credits = $7
WHERE id = $1::uuid AND is_deleted = false
RETURNING *;

-- name: DeleteSubject :exec
UPDATE subjects
SET is_deleted = true
WHERE id = $1::uuid;

-- name: CountSubjects :one
SELECT COUNT(*) FROM subjects WHERE is_deleted = false;
