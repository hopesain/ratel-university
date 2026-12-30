-- name: CreateUser :one
INSERT INTO users (first_name, last_name, username, email, password, mobile_number)
VALUES (?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: ListUsers :many
SELECT * FROM users ORDER BY username;

-- name: GetUser :one 
SELECT * FROM users WHERE id = ? LIMIT 1;

