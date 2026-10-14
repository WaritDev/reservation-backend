-- name: CreateRoomType :one
INSERT INTO room_types (capacity, hourly_rate)
VALUES ($1, $2)
RETURNING *;

-- name: ListRoomTypes :many
SELECT * FROM room_types
ORDER BY capacity ASC;

-- name: GetRoomTypeByID :one
SELECT * FROM room_types
WHERE id = $1;

-- name: CreateRoom :one
INSERT INTO rooms (room_type_id, room_number, status)
VALUES ($1, $2, $3)
RETURNING *;

-- name: ListRooms :many
SELECT * FROM rooms
ORDER BY room_number ASC;

-- name: ListRoomsByRoomType :many
SELECT * FROM rooms
WHERE room_type_id = $1
  AND status = 'AVAILABLE'
ORDER BY room_number ASC;

-- name: GetFreeRoomsForSlot :many
SELECT r.id AS room_id, r.room_number, rt.capacity, rt.hourly_rate
FROM rooms r
JOIN room_types rt ON r.room_type_id = rt.id
WHERE r.status = 'AVAILABLE'
  AND r.id NOT IN (
      SELECT res.room_id
      FROM reservations res
      WHERE res.reservation_date = sqlc.arg(reservation_date)::date
        AND res.time_slot_id = sqlc.arg(time_slot_id)::uuid
        AND res.status IN ('CONFIRMED', 'CHECKED_IN')
  )
ORDER BY r.room_number ASC;
