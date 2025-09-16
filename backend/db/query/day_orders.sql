-- name: CreateDayOrder :one
INSERT INTO day_orders (name) VALUES ($1) RETURNING *;

-- name: GetDayOrder :one
SELECT * FROM day_orders WHERE id = $1 LIMIT 1;

-- name: GetDayOrderByName :one
SELECT * FROM day_orders WHERE name = $1 LIMIT 1;

-- name: ListDayOrders :many
SELECT * FROM day_orders
ORDER BY name
LIMIT $1 OFFSET $2;

-- name: UpdateDayOrder :one
UPDATE day_orders
SET name = $2
WHERE id = $1
RETURNING *;

-- name: DeleteDayOrder :exec
DELETE FROM day_orders WHERE id = $1;

-- name: CountDayOrders :one
SELECT COUNT(*) FROM day_orders;
