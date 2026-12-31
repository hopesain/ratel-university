-- name: CreateFaculty :one
INSERT INTO faculties(name) VALUES(?) RETURNING *;

-- name: ListFaculties :many
SELECT * FROM faculties ORDER BY created_at DESC, id DESC;

-- name: GetFaculty :one
SELECT * FROM faculties WHERE id = ? LIMIT 1;

-- name: DeleteFaculty :exec
DELETE FROM faculties WHERE id = ?;

