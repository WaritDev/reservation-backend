-- name: InsertOperatingHour :one
INSERT INTO operating_hours (day_of_week, open_time, close_time, is_closed)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetOperatingHoursByDate :one
SELECT day_of_week, open_time, close_time, is_closed
FROM operating_hours
WHERE day_of_week = EXTRACT(DOW FROM sqlc.arg(target_date)::date)::int;

-- name: ListOperatingHours :many
SELECT * FROM operating_hours
ORDER BY day_of_week ASC;
