-- name: CreateLecturer :one
INSERT INTO lecturers(staff_number, user_id, department_id, academic_rank, employment_type) 
VALUES(?, ?, ?, ?, ?)
RETURNING *;

-- name: ListLecturers :many
SELECT users.first_name, users.last_name, users.email, users.mobile_number, lecturers.*, departments.name AS department_name FROM lecturers
INNER JOIN users ON lecturers.user_id = users.id
INNER JOIN departments ON lecturers.department_id = departments.id 
ORDER BY lecturers.updated_at DESC, lecturers.id DESC;

-- name: ListLecturersByDepartment :many
SELECT users.first_name, users.last_name, users.email, users.mobile_number, lecturers.*, departments.name AS department_name FROM lecturers 
INNER JOIN users ON lecturers.user_id = users.id
INNER JOIN departments ON lecturers.department_id = departments.id 
WHERE lecturers.department_id = ?
ORDER BY lecturers.updated_at DESC, lecturers.id DESC;

-- name: GetLecturer :one
SELECT users.first_name, users.last_name, users.email, users.mobile_number, lecturers.*, departments.name AS department_name FROM lecturers 
INNER JOIN users ON lecturers.user_id = users.id
INNER JOIN departments ON lecturers.department_id = departments.id 
WHERE lecturers.id = ?
LIMIT 1;

-- name: GetLecturerByUserID :one
SELECT users.first_name, users.last_name, users.email, users.mobile_number, lecturers.*, departments.name AS department_name FROM lecturers 
INNER JOIN users ON lecturers.user_id = users.id
INNER JOIN departments ON lecturers.department_id = departments.id
WHERE lecturers.user_id = ?
LIMIT 1;

-- name: DeleteLecturer :exec
DELETE FROM lecturers WHERE id = ?;