-- name: CreateDayOrder :one
INSERT INTO day_orders (name) VALUES ($1) RETURNING *;

-- name: GetDayOrder :one
SELECT * FROM day_orders WHERE id = $1 AND is_deleted = false LIMIT 1;

-- name: GetDayOrderByName :one
SELECT * FROM day_orders WHERE name = $1 AND is_deleted = false LIMIT 1;

-- name: ListDayOrders :many
SELECT * FROM day_orders
WHERE is_deleted = false
ORDER BY name
LIMIT $1 OFFSET $2;

-- name: UpdateDayOrder :one
UPDATE day_orders
SET name = $2
WHERE id = $1 AND is_deleted = false
RETURNING *;

-- name: DeleteDayOrder :exec
UPDATE day_orders
SET is_deleted = true
WHERE id = $1;

-- name: CountDayOrders :one
SELECT COUNT(*) FROM day_orders WHERE is_deleted = false;
