-- name: CreateCustomer :one
INSERT INTO customers (line_user_id, full_name, phone)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetCustomerByID :one
SELECT * FROM customers
WHERE id = $1;

-- name: GetCustomerByLineUserID :one
SELECT * FROM customers
WHERE line_user_id = $1;

-- name: ListCustomers :many
SELECT * FROM customers
ORDER BY full_name ASC;
