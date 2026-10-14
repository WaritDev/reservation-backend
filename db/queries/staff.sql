-- name: CreateStaff :one
INSERT INTO staff (google_user_id, email, full_name, role)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetStaffByID :one
SELECT * FROM staff
WHERE id = $1;

-- name: GetStaffByGoogleUserID :one
SELECT * FROM staff
WHERE google_user_id = $1;

-- name: GetStaffByEmail :one
SELECT * FROM staff
WHERE email = $1;

-- name: ListStaff :many
SELECT * FROM staff
ORDER BY full_name ASC;
