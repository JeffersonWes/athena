-- name: CreateLeaveRequest :one
INSERT INTO leave_requests (student_id, tutor_id, parent_contact, reason, document_url, status, start_date, end_date) 
VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING *;

-- name: GetLeaveRequest :one
SELECT * FROM leave_requests WHERE id = $1 AND is_deleted = false LIMIT 1;

-- name: ListLeaveRequests :many
SELECT * FROM leave_requests
WHERE is_deleted = false
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: ListLeaveRequestsByStudent :many
SELECT * FROM leave_requests
WHERE student_id = $1 AND is_deleted = false
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: ListLeaveRequestsByStatus :many
SELECT * FROM leave_requests
WHERE status = $1 AND is_deleted = false
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: ListLeaveRequestsByTutor :many
SELECT * FROM leave_requests
WHERE tutor_id = $1 AND status = 'pending' AND is_deleted = false
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: UpdateLeaveRequestStatus :one
UPDATE leave_requests
SET status = $2
WHERE id = $1 AND is_deleted = false
RETURNING *;

-- name: UpdateLeaveRequest :one
UPDATE leave_requests
SET tutor_id = $2, parent_contact = $3, reason = $4, document_url = $5, status = $6, start_date = $7, end_date = $8, updated_at = NOW()
WHERE id = $1 AND is_deleted = false
RETURNING *;

-- name: DeleteLeaveRequest :exec
UPDATE leave_requests
SET is_deleted = true, updated_at = NOW()
WHERE id = $1;

-- name: CountLeaveRequests :one
SELECT COUNT(*) FROM leave_requests WHERE is_deleted = false;
