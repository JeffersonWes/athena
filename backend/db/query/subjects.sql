-- name: CreateSubject :one
INSERT INTO subjects (code, name, department_id, year) 
VALUES ($1, $2, $3, $4) RETURNING *;

-- name: GetSubject :one
SELECT * FROM subjects WHERE id = $1 LIMIT 1;

-- name: GetSubjectByCode :one
SELECT * FROM subjects WHERE code = $1 LIMIT 1;

-- name: ListSubjects :many
SELECT * FROM subjects
ORDER BY department_id, year, name
LIMIT $1 OFFSET $2;

-- name: ListSubjectsByDepartment :many
SELECT * FROM subjects
WHERE department_id = $1
ORDER BY year, name
LIMIT $2 OFFSET $3;

-- name: ListSubjectsByYear :many
SELECT * FROM subjects
WHERE year = $1
ORDER BY department_id, name
LIMIT $2 OFFSET $3;

-- name: UpdateSubject :one
UPDATE subjects
SET code = $2, name = $3, department_id = $4, year = $5
WHERE id = $1
RETURNING *;

-- name: DeleteSubject :exec
DELETE FROM subjects WHERE id = $1;

-- name: CountSubjects :one
SELECT COUNT(*) FROM subjects;
