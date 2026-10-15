-- name: CreateReservation :one
INSERT INTO reservations (
    customer_id, 
    staff_id, 
    room_id, 
    time_slot_id, 
    reservation_date, 
    status, 
    total_price,
    original_reservation_id,
    delete_after
)
VALUES (
    sqlc.arg(customer_id),
    sqlc.arg(staff_id),
    sqlc.arg(room_id),
    sqlc.arg(time_slot_id),
    sqlc.arg(reservation_date),
    sqlc.arg(status),
    sqlc.arg(total_price),
    sqlc.arg(original_reservation_id),
    COALESCE(sqlc.narg(delete_after)::date, sqlc.arg(reservation_date)::date + INTERVAL '5 years')
)
RETURNING *;

-- name: GetReservationByID :one
SELECT * FROM reservations
WHERE id = $1;

-- name: ListReservations :many
SELECT * FROM reservations
ORDER BY reservation_date DESC;

-- name: ListReservationsByDate :many
SELECT * FROM reservations
WHERE reservation_date = $1
ORDER BY id ASC;

-- name: UpdateReservationStatus :one
UPDATE reservations
SET status = $2
WHERE id = $1
RETURNING *;

-- name: CancelReservation :one
UPDATE reservations
SET status = 'CANCELLED'
WHERE id = $1
RETURNING *;
