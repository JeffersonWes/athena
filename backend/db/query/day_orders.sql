-- name: CreateDayOrder :one
INSERT INTO day_orders (order_number, name) VALUES ($1, $2) RETURNING *;

-- name: GetDayOrder :one
SELECT * FROM day_orders WHERE id = $1 LIMIT 1;

-- name: GetDayOrderByOrderNumber :one
SELECT * FROM day_orders WHERE order_number = $1 LIMIT 1;

-- name: ListDayOrders :many
SELECT * FROM day_orders
ORDER BY order_number;

-- name: UpdateDayOrder :one
UPDATE day_orders
SET order_number = $2, name = $3, updated_at = now()
WHERE id = $1
RETURNING *;

-- name: DeleteDayOrder :exec
DELETE FROM day_orders WHERE id = $1;

-- name: CountDayOrders :one
SELECT COUNT(*) FROM day_orders;
