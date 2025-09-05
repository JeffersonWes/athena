-- name: CreateFacultySubject :one
INSERT INTO faculty_subjects (subject_id, teacher_id, semester) 
VALUES ($1, $2, $3) RETURNING *;

-- name: GetFacultySubject :one
SELECT * FROM faculty_subjects WHERE id = $1 LIMIT 1;

-- name: ListFacultySubjects :many
SELECT * FROM faculty_subjects
ORDER BY semester, subject_id
LIMIT $1 OFFSET $2;

-- name: ListFacultySubjectsByTeacher :many
SELECT * FROM faculty_subjects
WHERE teacher_id = $1
ORDER BY semester, subject_id
LIMIT $2 OFFSET $3;

-- name: ListFacultySubjectsBySubject :many
SELECT * FROM faculty_subjects
WHERE subject_id = $1
ORDER BY semester, teacher_id
LIMIT $2 OFFSET $3;

-- name: GetFacultySubjectBySemester :many
SELECT * FROM faculty_subjects
WHERE semester = $1
ORDER BY subject_id, teacher_id
LIMIT $2 OFFSET $3;

-- name: UpdateFacultySubject :one
UPDATE faculty_subjects
SET subject_id = $2, teacher_id = $3, semester = $4
WHERE id = $1
RETURNING *;

-- name: DeleteFacultySubject :exec
DELETE FROM faculty_subjects WHERE id = $1;

-- name: CountFacultySubjects :one
SELECT COUNT(*) FROM faculty_subjects;
