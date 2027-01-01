-- name: CreateDepartment :one
INSERT INTO departments(name, faculty_id) VALUES(?, ?) RETURNING *;

-- name: ListDepartments :many
SELECT departments.*, faculties.name AS faculty_name, faculties.created_at AS faculty_created_at, faculties.updated_at AS faculty_updated_at
FROM departments
INNER JOIN faculties ON departments.faculty_id = faculties.id 
ORDER BY departments.created_at DESC, departments.id DESC;

-- name: ListDepartmentsByFaculty :many
SELECT departments.*, faculties.name AS faculty_name, faculties.created_at AS faculty_created_at, faculties.updated_at AS faculty_updated_at
FROM departments 
INNER JOIN faculties ON departments.faculty_id = faculties.id
WHERE departments.faculty_id = ? 
ORDER BY departments.created_at DESC, departments.id DESC;

-- name: GetDepartment :one
SELECT departments.*, faculties.name AS faculty_name, faculties.created_at AS faculty_created_at, faculties.updated_at AS faculty_updated_at
FROM departments
INNER JOIN faculties ON departments.faculty_id = faculties.id
WHERE departments.id = ? 
LIMIT 1;

-- name: DeleteDepartment :execrows
DELETE FROM departments WHERE id = ?;