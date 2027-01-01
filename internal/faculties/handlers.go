package faculties

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/hopesain/ratel-university/internal/database"
)

type FacultiesHandler struct {
	facultiesService *FacultiesService
}

func NewFacultiesHandler(facultiesService *FacultiesService) *FacultiesHandler {
	return &FacultiesHandler{
		facultiesService: facultiesService,
	}
}

type Error struct {
	Success          bool   `json:"success"`
	Message          string `json:"message"`
	DeveloperMessage string `json:"developer_message"`
}

func (f *FacultiesHandler) CreateFacultyHandler(ctx *gin.Context) {
	var request CreateFacultyRequest

	if err := ctx.ShouldBindJSON(&request); err != nil {
		developerMessage := err.Error()
		ctx.JSON(http.StatusBadRequest, Error{
			Success:          false,
			Message:          "invalid request",
			DeveloperMessage: developerMessage,
		})
		return
	}

	faculty, err := f.facultiesService.CreateFacultyService(ctx, request)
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
			Message:          "failed to create faculty",
			DeveloperMessage: err.Error(),
		})
		return
	}

	response := CreateFacultyResponse{
		Success:          true,
		Message:          "faculty created successfully",
		DeveloperMessage: "faculty created successfully",
		Data: Faculty{
			ID:        int(faculty.ID),
			Name:      faculty.Name,
			CreatedAt: faculty.CreatedAt,
			UpdatedAt: faculty.UpdatedAt,
		},
	}

	ctx.JSON(http.StatusCreated, response)
}

func (f *FacultiesHandler) ListFacultiesHandler(ctx *gin.Context) {
	faculties, err := f.facultiesService.ListFacultiesService(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, Error{
			Success:          false,
			Message:          "failed to retrieve faculties",
			DeveloperMessage: err.Error(),
		})
		return
	}

	response := ListFacultiesResponse{
		Success:          true,
		Message:          "faculties retrieved successfully",
		DeveloperMessage: "faculties retrieved successfully",
		Data:             faculties,
	}

	ctx.JSON(http.StatusOK, response)
}

func (f *FacultiesHandler) GetFacultyHandler(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, Error{
			Success:          false,
			Message:          "failed to retrieve the faculty",
			DeveloperMessage: err.Error(),
		})
		return
	}

	if id <= 0 {
		ctx.JSON(http.StatusBadRequest, Error{
			Success:          false,
			Message:          "faculty id cannot be negative or zero",
			DeveloperMessage: "faculty id cannot be negative or zero",
		})

		return
	}

	faculty, err := f.facultiesService.GetFacultyService(ctx, id)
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
			Message:          "failed to retrieve faculty",
			DeveloperMessage: err.Error(),
		})
		return
	}

	response := GetFacultyResponse{
		Success:          true,
		Message:          "faculty retrieved successfully",
		DeveloperMessage: "faculty retrieved successfully",
		Data:             faculty,
	}

	ctx.JSON(http.StatusOK, response)
}

func (f *FacultiesHandler) DeleteFacultyHandler(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, Error{
			Success:          false,
			Message:          "failed to retrieve the faculty",
			DeveloperMessage: err.Error(),
		})
		return
	}

	if id <= 0 {
		ctx.JSON(http.StatusBadRequest, Error{
			Success:          false,
			Message:          "faculty id cannot be negative or zero",
			DeveloperMessage: "faculty id cannot be negative or zero",
		})

		return
	}

	err = f.facultiesService.DeleteFacultyService(ctx, id)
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
			Message:          "failed to delete faculty",
			DeveloperMessage: err.Error(),
		})
		return
	}

	response := Error{
		Success:          true,
		Message:          "faculty deleted successfully",
		DeveloperMessage: "faculty deleted successfully",
	}

	ctx.JSON(http.StatusOK, response)

}
