package users

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/hopesain/ratel-university/internal/database"
)

type UsersHandler struct {
	usersService *UsersService
}

func NewUsersHandler(usersService *UsersService) *UsersHandler {
	return &UsersHandler{
		usersService: usersService,
	}
}

type Error struct {
	Success          bool   `json:"success"`
	Message          string `json:"message"`
	DeveloperMessage string `json:"developer_message"`
}

func (u *UsersHandler) CreateUserHandler(ctx *gin.Context) {
	var request CreateUserRequest

	if err := ctx.ShouldBindJSON(&request); err != nil {
		developerMessage := err.Error()
		ctx.JSON(http.StatusBadRequest, Error{
			Success:          false,
			Message:          "invalid request",
			DeveloperMessage: developerMessage,
		})
		return
	}

	user, err := u.usersService.CreateUserService(ctx.Request.Context(), request)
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
			Message:          "failed to create user",
			DeveloperMessage: err.Error(),
		})
		return
	}

	response := CreateUserResponse{
		Success: true,
		Message: "user created successfully",
		Data: User{
			FirstName:    user.FirstName,
			LastName:     user.LastName,
			Username:     user.Username,
			Email:        user.Email,
			MobileNumber: user.MobileNumber,
			IsActive:     user.IsActive,
			LastLoginAt:  user.LastLoginAt,
			CreatedAt:    user.CreatedAt,
			UpdatedAt:    user.UpdatedAt,
			DeletedAt:    user.DeletedAt,
		},
	}

	ctx.JSON(http.StatusCreated, response)

}

func (u *UsersHandler) ListUsersHandler(ctx *gin.Context) {
	users, err := u.usersService.ListUsersService(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, Error{
			Success:          false,
			Message:          "failed to load users",
			DeveloperMessage: err.Error(),
		})
		return
	}

	response := ListUsersResponse{
		Success:          true,
		Message:          "users retrieved successfully",
		DeveloperMessage: "users retrieved successfully",
		Data:             users,
	}

	ctx.JSON(http.StatusOK, response)

}

func (u *UsersHandler) GetUserHandler(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	
	if err != nil {
		ctx.JSON(http.StatusBadRequest, Error{
			Success:          false,
			Message:          "failed to retrieve the user",
			DeveloperMessage: err.Error(),
		})
		return
	}

	if id <= 0 {
		ctx.JSON(http.StatusBadRequest, Error{
			Success:          false,
			Message:          "user id cannot be negative or zero",
			DeveloperMessage: "user id cannot be negative or zero",
		})

		return
	}

	user, err := u.usersService.GetUserService(ctx, id)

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
			Message:          "failed to create user",
			DeveloperMessage: err.Error(),
		})
		return

	}

	response := GetUserResponse{
		Success:          true,
		Message:          "user retrieved successfully",
		DeveloperMessage: "user retrieved successfully",
		Data:             user,
	}

	ctx.JSON(http.StatusOK, response)
}

func UpdateUserHandler(ctx *gin.Context) {
	id := ctx.Param("id")
	message := "Update user with ID: " + id
	ctx.String(http.StatusOK, message)
}

func DeleteUserHandler(ctx *gin.Context) {
	id := ctx.Param("id")
	message := "Delete user with ID: " + id
	ctx.String(http.StatusOK, message)
}

func BulkCreateUsersHandler(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"method": "Bulk create users handler",
	})
}

func BulkDeleteUsersHandler(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"method": "Bulk delete users handler",
	})
}
