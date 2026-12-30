package users

import "github.com/hopesain/ratel-university/internal/database/dbsqlc"

type User struct {
	ID           int    `json:"id"`
	FirstName    string `json:"first_name"`
	LastName     string `json:"last_name"`
	Username     string `json:"username"`
	Email        string `json:"email"`
	Password     string `json:"-"`
	MobileNumber string `json:"mobile_number"`
	IsActive     bool   `json:"is_active"`
	LastLoginAt  string `json:"last_login_at"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
	DeletedAt    string `json:"deleted_at"`
}

func ToUser(dbUser dbsqlc.User) User {
	return User{
		ID:           int(dbUser.ID),
		FirstName:    dbUser.FirstName,
		LastName:     dbUser.LastName,
		Username:     dbUser.Username,
		Email:        dbUser.Email,
		Password:     "",
		MobileNumber: dbUser.MobileNumber,
		IsActive:     dbUser.IsActive,
		LastLoginAt:  dbUser.LastLoginAt,
		CreatedAt:    dbUser.CreatedAt,
		UpdatedAt:    dbUser.UpdatedAt,
		DeletedAt:    dbUser.DeletedAt,
	}
}

type CreateUserRequest struct {
	FirstName    string `json:"first_name" binding:"required,min=2"`
	LastName     string `json:"last_name" binding:"required,min=2"`
	Username     string `json:"username" binding:"required,min=2"`
	Email        string `json:"email" binding:"required,email"`
	Password     string `json:"password" binding:"required,min=6"`
	MobileNumber string `json:"mobile_number" binding:"required"`
}

type CreateUserResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    User   `json:"data"`
}

type ListUsersResponse struct {
	Success          bool   `json:"success"`
	Message          string `json:"message"`
	DeveloperMessage string `json:"developer_message"`
	Data             []User `json:"data"`
}

type GetUserResponse struct {
	Success          bool   `json:"success"`
	Message          string `json:"message"`
	DeveloperMessage string `json:"developer_message"`
	Data             User   `json:"data"`
}

type UpdateUserRequest struct{}

type UpdateUserResponse struct{}

type DeleteUserResponse struct {
	Success          bool   `json:"success"`
	Message          string `json:"message"`
	DeveloperMessage string `json:"developer_message"`
}

// Bulk Actions are on hold.
type BulkCreateUsersRequest struct{}

type BulkCreateUsersResponse struct{}

type BulkDeleteUsersRequest struct{}

type BulkDeleteUsersResponse struct{}
