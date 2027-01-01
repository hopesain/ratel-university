package departments

import (
	"github.com/hopesain/ratel-university/internal/database/dbsqlc"
	"github.com/hopesain/ratel-university/internal/faculties"
)

type Department struct {
	ID        int               `json:"id"`
	Name      string            `json:"name"`
	Faculty   faculties.Faculty `json:"faculty"`
	CreatedAt string            `json:"created_at"`
	UpdatedAt string            `json:"updated_at"`
}

// For Mapping Purposes
type FacultyInformation struct {
	ID        int64
	Name      string
	CreatedAt string
	UpdatedAt string
}

func ToDepartment(dbDepartment dbsqlc.Department, facultyInformation FacultyInformation) Department {
	return Department{
		ID:   int(dbDepartment.ID),
		Name: dbDepartment.Name,
		Faculty: faculties.Faculty{
			ID:        int(dbDepartment.FacultyID),
			Name:      facultyInformation.Name,
			CreatedAt: facultyInformation.CreatedAt,
			UpdatedAt: facultyInformation.UpdatedAt,
		},
		CreatedAt: dbDepartment.CreatedAt,
		UpdatedAt: dbDepartment.UpdatedAt,
	}
}

type CreateDepartmentRequest struct {
	Name      string `json:"name" binding:"required"`
	FacultyID int64  `json:"faculty_id" binding:"required"`
}

type CreateDepartmentResponse struct {
	Success          bool       `json:"success"`
	Message          string     `json:"message"`
	DeveloperMessage string     `json:"developer_message"`
	Data             Department `json:"data"`
}

type ListDepartmentsResponse struct {
	Success          bool         `json:"success"`
	Message          string       `json:"message"`
	DeveloperMessage string       `json:"developer_message"`
	Data             []Department `json:"data"`
}

type GetDepartmentResponse struct {
	Success          bool       `json:"success"`
	Message          string     `json:"message"`
	DeveloperMessage string     `json:"developer_message"`
	Data             Department `json:"data"`
}

type DeleteFacultyResponse struct {
	Success          bool   `json:"success"`
	Message          string `json:"message"`
	DeveloperMessage string `json:"developer_message"`
}
