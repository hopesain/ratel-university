package faculties

import "github.com/hopesain/ratel-university/internal/database/dbsqlc"

type Faculty struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

func ToFaculty(dbFaculty dbsqlc.Faculty) Faculty {
	return Faculty{
		ID: int(dbFaculty.ID),
		Name: dbFaculty.Name,
		CreatedAt: dbFaculty.CreatedAt,
		UpdatedAt: dbFaculty.UpdatedAt,
	}
}

type CreateFacultyRequest struct {
	Name string `json:"name" binding:"required"`
}

type CreateFacultyResponse struct {
	Success          bool    `json:"success"`
	Message          string  `json:"message"`
	DeveloperMessage string  `json:"developer_message"`
	Data             Faculty `json:"data"`
}

type ListFacultiesResponse struct {
	Success          bool      `json:"success"`
	Message          string    `json:"message"`
	DeveloperMessage string    `json:"developer_message"`
	Data             []Faculty `json:"data"`
}

type GetFacultyResponse struct {
	Success          bool    `json:"success"`
	Message          string  `json:"message"`
	DeveloperMessage string  `json:"developer_message"`
	Data             Faculty `json:"data"`
}

type DeleteFacultyResponse struct {
	Success          bool   `json:"success"`
	Message          string `json:"message"`
	DeveloperMessage string `json:"developer_message"`
}
