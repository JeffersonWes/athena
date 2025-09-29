-- name: CreatePeriod :one
INSERT INTO periods (section_id, day_order_id, period_number, subject_id, start_time, end_time) 
VALUES ($1, $2, $3, $4, $5, $6) RETURNING *;

-- name: GetPeriod :one
SELECT * FROM periods WHERE id = $1 AND is_deleted = false LIMIT 1;

-- name: ListPeriods :many
SELECT * FROM periods
WHERE is_deleted = false
ORDER BY section_id, day_order_id, period_number
LIMIT $1 OFFSET $2;

-- name: GetScheduleByDayOrder :many
SELECT p.*, s.name as subject_name, s.code as subject_code
FROM periods p
JOIN subjects s ON p.subject_id = s.id
WHERE p.section_id = $1 AND p.day_order_id = $2 AND p.is_deleted = false AND s.is_deleted = false
ORDER BY p.period_number;

-- name: ListPeriodsBySection :many
SELECT * FROM periods
WHERE section_id = $1 AND is_deleted = false
ORDER BY day_order_id, period_number
LIMIT $2 OFFSET $3;

-- name: GetPeriodForUpdate :one
SELECT * FROM periods 
WHERE id = $1 AND is_deleted = false
FOR UPDATE;

-- name: UpdatePeriod :one
UPDATE periods
SET section_id = $2, day_order_id = $3, period_number = $4, subject_id = $5, start_time = $6, end_time = $7
WHERE id = $1 AND is_deleted = false
RETURNING *;

-- name: DeletePeriod :exec
UPDATE periods
SET is_deleted = true
WHERE id = $1;

-- name: CountPeriods :one
SELECT COUNT(*) FROM periods WHERE is_deleted = false;
