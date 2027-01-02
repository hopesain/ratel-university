package departments

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/hopesain/ratel-university/internal/database"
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
		Data:             department,
	}

	ctx.JSON(http.StatusCreated, response)

}

func (d *DepartmentsHandler) ListDepartmentsHandler(ctx *gin.Context) {
	faculty_id := ctx.Query("faculty_id")
	if faculty_id != "" {
		facultyID, err := strconv.ParseInt(faculty_id, 10, 64)

		if err != nil {
			ctx.JSON(http.StatusBadRequest, Error{
				Success:          false,
				Message:          "failed to retrieve the department",
				DeveloperMessage: err.Error(),
			})
			return
		}

		if facultyID <= 0 {
			ctx.JSON(http.StatusBadRequest, Error{
				Success:          false,
				Message:          "department id cannot be negative or zero",
				DeveloperMessage: "department id cannot be negative or zero",
			})

			return
		}

		departments, err := d.departmentsService.ListDepartmentsByFacultyService(ctx, facultyID)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, Error{
				Success:          false,
				Message:          "failed to retrieve departments",
				DeveloperMessage: err.Error(),
			})
			return
		}

		response := ListDepartmentsResponse{
			Success:          true,
			Message:          "departments retrieved successfully",
			DeveloperMessage: "departments retrieved successfully",
			Data:             departments,
		}

		ctx.JSON(http.StatusOK, response)

		return
	}

	departments, err := d.departmentsService.ListDepartmentsService(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, Error{
			Success:          false,
			Message:          "failed to retrieve departments",
			DeveloperMessage: err.Error(),
		})
		return
	}

	response := ListDepartmentsResponse{
		Success:          true,
		Message:          "departments retrieved successfully",
		DeveloperMessage: "departments retrieved successfully",
		Data:             departments,
	}

	ctx.JSON(http.StatusOK, response)
}

func (d *DepartmentsHandler) GetDepartmentHandler(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, Error{
			Success:          false,
			Message:          "failed to retrieve the department",
			DeveloperMessage: err.Error(),
		})
		return
	}

	if id <= 0 {
		ctx.JSON(http.StatusBadRequest, Error{
			Success:          false,
			Message:          "department id cannot be negative or zero",
			DeveloperMessage: "department id cannot be negative or zero",
		})

		return
	}

	department, err := d.departmentsService.GetDepartmentService(ctx, id)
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
			Message:          "failed to retrieve department",
			DeveloperMessage: err.Error(),
		})
		return
	}

	response := GetDepartmentResponse{
		Success:          true,
		Message:          "department retrieved successfully",
		DeveloperMessage: "department retrieved successfully",
		Data:             department,
	}

	ctx.JSON(http.StatusOK, response)
}

func (d *DepartmentsHandler) DeleteDepartmentHandler(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, Error{
			Success:          false,
			Message:          "failed to retrieve the department",
			DeveloperMessage: err.Error(),
		})
		return
	}

	if id <= 0 {
		ctx.JSON(http.StatusBadRequest, Error{
			Success:          false,
			Message:          "department id cannot be negative or zero",
			DeveloperMessage: "department id cannot be negative or zero",
		})

		return
	}

	rows, err := d.departmentsService.DeleteDepartmentService(ctx, id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, Error{
			Success:          false,
			Message:          "failed to retrieve department",
			DeveloperMessage: err.Error(),
		})
		return
	}

	if rows == 0 {
		ctx.JSON(http.StatusNotFound, Error{
			Success:          false,
			Message:          "department not found",
			DeveloperMessage: "department not found",
		})
		return
	}

	ctx.JSON(http.StatusOK, Error{
		Success:          true,
		Message:          "department deleted successfully",
		DeveloperMessage: "department deleted successfully",
	})
}
