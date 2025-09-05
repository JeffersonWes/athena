-- name: CreatePeriod :one
INSERT INTO periods (section_id, day_order_id, period_number, subject_id, teacher_id, venue) 
VALUES ($1, $2, $3, $4, $5, $6) RETURNING *;

-- name: GetPeriod :one
SELECT * FROM periods WHERE id = $1 LIMIT 1;

-- name: ListPeriods :many
SELECT * FROM periods
ORDER BY section_id, day_order_id, period_number
LIMIT $1 OFFSET $2;

-- name: GetScheduleByDayOrder :many
SELECT p.*, s.name as subject_name, s.code as subject_code, u.full_name as teacher_name
FROM periods p
JOIN subjects s ON p.subject_id = s.id
JOIN users u ON p.teacher_id = u.id
WHERE p.section_id = $1 AND p.day_order_id = $2
ORDER BY p.period_number;

-- name: ListPeriodsBySection :many
SELECT * FROM periods
WHERE section_id = $1
ORDER BY day_order_id, period_number
LIMIT $2 OFFSET $3;

-- name: ListPeriodsByTeacher :many
SELECT * FROM periods
WHERE teacher_id = $1
ORDER BY day_order_id, period_number
LIMIT $2 OFFSET $3;

-- name: GetPeriodForUpdate :one
SELECT * FROM periods 
WHERE id = $1 
FOR UPDATE;

-- name: UpdatePeriod :one
UPDATE periods
SET section_id = $2, day_order_id = $3, period_number = $4, subject_id = $5, teacher_id = $6, venue = $7
WHERE id = $1
RETURNING *;

-- name: DeletePeriod :exec
DELETE FROM periods WHERE id = $1;

-- name: CountPeriods :one
SELECT COUNT(*) FROM periods;
