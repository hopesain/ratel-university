-- name: CreatePublisher :one
INSERT INTO publishers(name, city, country) 
VALUES(?, ?, ?) 
RETURNING *;

-- name: ListPublishers :many
SELECT * FROM publishers
ORDER BY updated_at DESC, id DESC;

-- name: GetPublisher :one
SELECT * FROM publishers
WHERE id = ?
LIMIT 1;

-- name: DeletePublisher :execrows
DELETE FROM publishers WHERE id = ?;
