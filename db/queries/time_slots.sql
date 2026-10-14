-- name: InsertTimeSlot :one
INSERT INTO time_slots (start_time, end_time)
VALUES ($1, $2)
RETURNING *;

-- name: ListAvailableTimeSlotsByDate :many
SELECT ts.id, ts.start_time, ts.end_time
FROM time_slots ts
JOIN operating_hours oh 
  ON oh.day_of_week = EXTRACT(DOW FROM sqlc.arg(target_date)::date)::int
WHERE oh.is_closed = FALSE
  AND ts.start_time >= oh.open_time
  AND ts.end_time <= oh.close_time
ORDER BY ts.start_time;

-- name: ListAllTimeSlots :many
SELECT * FROM time_slots
ORDER BY start_time ASC;
