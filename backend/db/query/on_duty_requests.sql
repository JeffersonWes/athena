-- name: CreateOnDutyRequest :one
INSERT INTO on_duty_requests (student_id, tutor_id, hod_id, document_url, reason, status, start_date, end_date) 
VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING *;

-- name: GetOnDutyRequest :one
SELECT * FROM on_duty_requests WHERE id = $1 AND is_deleted = false LIMIT 1;

-- name: ListOnDutyRequests :many
SELECT * FROM on_duty_requests
WHERE is_deleted = false
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: ListOnDutyRequestsByStudent :many
SELECT * FROM on_duty_requests
WHERE student_id = $1 AND is_deleted = false
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: ListOnDutyRequestsByStatus :many
SELECT * FROM on_duty_requests
WHERE status = $1 AND is_deleted = false
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: ListOnDutyRequestsByTutor :many
SELECT * FROM on_duty_requests
WHERE tutor_id = $1 AND status = 'pending' AND is_deleted = false
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: ListOnDutyRequestsByHOD :many
SELECT * FROM on_duty_requests
WHERE hod_id = $1 AND status = 'tutor_approved' AND is_deleted = false
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CheckDailyOnDutyLimit :one
SELECT COUNT(*) FROM on_duty_requests
WHERE student_id = $1 AND created_at::date = CURRENT_DATE AND is_deleted = false;

-- name: UpdateOnDutyRequestStatus :one
UPDATE on_duty_requests
SET status = $2
WHERE id = $1 AND is_deleted = false
RETURNING *;

-- name: UpdateOnDutyRequest :one
UPDATE on_duty_requests
SET tutor_id = $2, hod_id = $3, document_url = $4, reason = $5, status = $6, start_date = $7, end_date = $8, updated_at = NOW()
WHERE id = $1 AND is_deleted = false
RETURNING *;

-- name: DeleteOnDutyRequest :exec
UPDATE on_duty_requests
SET is_deleted = true, updated_at = NOW()
WHERE id = $1;

-- name: CountOnDutyRequests :one
SELECT COUNT(*) FROM on_duty_requests WHERE is_deleted = false;
