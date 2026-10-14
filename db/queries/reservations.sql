-- name: CreateReservation :one
INSERT INTO reservations (
    customer_id, 
    staff_id, 
    room_id, 
    time_slot_id, 
    reservation_date, 
    status, 
    total_price,
    original_reservation_id
)
VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8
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
