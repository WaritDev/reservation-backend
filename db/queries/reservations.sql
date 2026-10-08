-- name: AllocateRoom :one
SELECT r.id 
FROM rooms r
JOIN room_types rt ON r.room_type_id = rt.id
WHERE r.shop_id = current_setting('app.current_shop_id')::uuid
  AND r.room_type_id = $1
  AND r.is_active = TRUE
  AND NOT EXISTS (
    SELECT 1 FROM reservations res
    WHERE res.room_id = r.id
      AND res.slot_range && tsrange(sqlc.arg(start_time)::timestamptz, sqlc.arg(end_time)::timestamptz + (rt.turnaround_minutes || ' minutes')::interval, '[)')
      AND res.status IN ('locked', 'confirmed', 'in_session')
  )
ORDER BY r.sort_order ASC
FOR UPDATE OF r SKIP LOCKED
LIMIT 1;

-- name: CreateReservation :one
INSERT INTO reservations (
    shop_id,
    room_id,
    customer_id,
    status,
    slot_range,
    booked_start_time,
    booked_end_time,
    deposit_amount_satang
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8
)
RETURNING *;

-- name: GetReservationByID :one
SELECT * FROM reservations
WHERE id = $1;

-- name: ListReservationsByShop :many
SELECT * FROM reservations
ORDER BY booked_start_time DESC;

-- name: UpdateReservationStatus :one
UPDATE reservations
SET status = $2
WHERE id = $1
RETURNING *;
