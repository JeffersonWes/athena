-- name: CreateNotification :one
INSERT INTO notifications (
  user_id, title, message, type, priority, data
) VALUES (
  $1, $2, $3, $4, $5, $6
) RETURNING *;

-- name: GetNotification :one
SELECT * FROM notifications
WHERE id = $1 AND deleted_at IS NULL;

-- name: GetNotificationsByUser :many
SELECT * FROM notifications
WHERE user_id = $1 AND deleted_at IS NULL
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: GetUnreadNotifications :many
SELECT * FROM notifications
WHERE user_id = $1 AND is_read = false AND deleted_at IS NULL
ORDER BY created_at DESC;

-- name: GetNotificationsByType :many
SELECT * FROM notifications
WHERE user_id = $1 AND type = $2 AND deleted_at IS NULL
ORDER BY created_at DESC
LIMIT $3 OFFSET $4;

-- name: GetNotificationsByPriority :many
SELECT * FROM notifications
WHERE user_id = $1 AND priority = $2 AND deleted_at IS NULL
ORDER BY created_at DESC
LIMIT $3 OFFSET $4;

-- name: CountUnreadNotifications :one
SELECT COUNT(*) FROM notifications
WHERE user_id = $1 AND is_read = false AND deleted_at IS NULL;

-- name: CountNotificationsByType :one
SELECT COUNT(*) FROM notifications
WHERE user_id = $1 AND type = $2 AND deleted_at IS NULL;

-- name: MarkNotificationAsRead :one
UPDATE notifications
SET is_read = true, read_at = now(), updated_at = now()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING *;

-- name: MarkNotificationAsUnread :one
UPDATE notifications
SET is_read = false, read_at = NULL, updated_at = now()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING *;

-- name: MarkAllNotificationsAsRead :exec
UPDATE notifications
SET is_read = true, read_at = now(), updated_at = now()
WHERE user_id = $1 AND is_read = false AND deleted_at IS NULL;

-- name: ArchiveNotification :one
UPDATE notifications
SET is_archived = true, archived_at = now(), updated_at = now()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
RETURNING *;

-- name: BulkMarkAsRead :exec
UPDATE notifications
SET is_read = true, read_at = now(), updated_at = now()
WHERE id = ANY($1::uuid[]) AND user_id = $2 AND deleted_at IS NULL;

-- name: DeleteNotification :exec
UPDATE notifications
SET deleted_at = now(), updated_at = now()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL;

-- name: BulkDeleteNotifications :exec
UPDATE notifications
SET deleted_at = now(), updated_at = now()
WHERE id = ANY($1::uuid[]) AND user_id = $2 AND deleted_at IS NULL;

-- name: GetNotificationStats :one
SELECT 
  COUNT(*) as total,
  COUNT(*) FILTER (WHERE is_read = false) as unread,
  COUNT(*) FILTER (WHERE is_archived = true) as archived,
  COUNT(*) FILTER (WHERE type = 'substitution') as substitution_count,
  COUNT(*) FILTER (WHERE type = 'request') as request_count,
  COUNT(*) FILTER (WHERE priority = 'high') as high_priority,
  COUNT(*) FILTER (WHERE priority = 'urgent') as urgent_priority
FROM notifications
WHERE user_id = $1 AND deleted_at IS NULL;
