package departments

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/hopesain/ratel-university/internal/database"
	"github.com/hopesain/ratel-university/internal/faculties"
)

type DepartmentsHandler struct {
	departmentsService DepartmentsService
}

func NewDepartmentsHandler(departmentsService *DepartmentsService) *DepartmentsHandler {
	return &DepartmentsHandler{
		departmentsService: *departmentsService,
	}
}

type Error struct {
	Success          bool   `json:"success"`
	Message          string `json:"message"`
	DeveloperMessage string `json:"developer_message"`
}

func (d *DepartmentsHandler) CreateDepartmentHandler(ctx *gin.Context) {
	var request CreateDepartmentRequest

	if err := ctx.ShouldBindJSON(&request); err != nil {
		developerMessage := err.Error()
		ctx.JSON(http.StatusBadRequest, Error{
			Success:          false,
			Message:          "invalid request",
			DeveloperMessage: developerMessage,
		})
		return
	}

	department, err := d.departmentsService.CreateDepartmentService(ctx, request)
	if err != nil {
		var sqliteErr *database.SqliteError
		if errors.As(err, &sqliteErr) {
			ctx.JSON(sqliteErr.StatusCode, Error{
				Success:          false,
				Message:          sqliteErr.Message,
				DeveloperMessage: sqliteErr.Err.Error(),
			})
			return
		}

		ctx.JSON(http.StatusInternalServerError, Error{
			Success:          false,
			Message:          "failed to create department",
			DeveloperMessage: err.Error(),
		})
		return
	}

	response := CreateDepartmentResponse{
		Success:          true,
		Message:          "department created successfully",
		DeveloperMessage: "department created successfully",
		Data: Department{
			ID:   int(department.ID),
			Name: department.Name,
			Faculty: faculties.Faculty{
				ID: int(department.FacultyID),
			},
			CreatedAt: department.CreatedAt,
			UpdatedAt: department.UpdatedAt,
		},
	}

	ctx.JSON(http.StatusCreated, response)

}

// func (d *DepartmentsHandler) ListDepartmentsHandler(ctx *gin.Context) {}

// func (d *DepartmentsHandler) GetDepartmentHandler(ctx *gin.Context)

// func (d *DepartmentsHandler) DeleteDepartmentHandler(ctx *gin.Context)
