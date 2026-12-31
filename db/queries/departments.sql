-- name: CreateDepartment :one
INSERT INTO departments(name, faculty_id) VALUES(?, ?) RETURNING *;

-- name: ListDepartments :many
SELECT departments.*, faculties.name AS faculty_name FROM departments 
INNER JOIN faculties ON departments.faculty_id = faculties.id 
ORDER BY departments.created_at DESC, departments.id DESC;

-- name: GetDepartment :one
SELECT departments.*, faculties.name AS faculty_name FROM departments
INNER JOIN faculties ON departments.faculty_id = faculties.id
WHERE departments.id = ? LIMIT 1;

-- name: DeleteDepartment :exec
DELETE FROM departments WHERE id = ?;

-- name: ListDepartmentsByFaculty :many
SELECT * FROM departments WHERE faculty_id = ? ORDER BY created_at DESC, id DESC;