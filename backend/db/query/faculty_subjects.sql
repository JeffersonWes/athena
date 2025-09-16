-- name: CreateFacultySubject :one
INSERT INTO faculty_subjects (subject_id, faculty_id) 
VALUES ($1::uuid, $2::uuid) RETURNING *;

-- name: GetFacultySubject :one
SELECT * FROM faculty_subjects WHERE id = $1::uuid LIMIT 1;

-- name: ListFacultySubjects :many
SELECT * FROM faculty_subjects
ORDER BY subject_id
LIMIT $1 OFFSET $2;

-- name: ListFacultySubjectsByTeacher :many
SELECT * FROM faculty_subjects
WHERE faculty_id = $1::uuid
ORDER BY subject_id
LIMIT $2 OFFSET $3;

-- name: ListFacultySubjectsBySubject :many
SELECT * FROM faculty_subjects
WHERE subject_id = $1::uuid
ORDER BY faculty_id
LIMIT $2 OFFSET $3;

-- name: UpdateFacultySubject :one
UPDATE faculty_subjects
SET subject_id = $2::uuid, faculty_id = $3::uuid
WHERE id = $1::uuid
RETURNING *;

-- name: DeleteFacultySubject :exec
DELETE FROM faculty_subjects WHERE id = $1::uuid;

-- name: CountFacultySubjects :one
SELECT COUNT(*) FROM faculty_subjects;
