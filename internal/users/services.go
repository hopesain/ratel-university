package users

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/hopesain/ratel-university/internal/database"
	"github.com/hopesain/ratel-university/internal/database/dbsqlc"
	"github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"
)

type UsersService struct {
	queries *dbsqlc.Queries
}

func NewUsersServices(queries *dbsqlc.Queries) *UsersService {
	return &UsersService{
		queries: queries,
	}
}

func (u *UsersService) CreateUserService(ctx context.Context, data CreateUserRequest) (dbsqlc.User, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(data.Password), bcrypt.DefaultCost)
	if err != nil {
		return dbsqlc.User{}, err
	}

	email := data.Email

	params := dbsqlc.CreateUserParams{
		FirstName:    data.FirstName,
		LastName:     data.LastName,
		Username:     data.Username,
		Email:        &email,
		Password:     string(hashedPassword),
		MobileNumber: data.MobileNumber,
	}

	user, err := u.queries.CreateUser(ctx, params)
	if err != nil {
		var sqlError sqlite3.Error

		if errors.As(err, &sqlError) {
			switch sqlError.ExtendedCode {

			case sqlite3.ErrConstraintUnique, sqlite3.ErrConstraintPrimaryKey:

				field := database.UniqueField(sqlError.Error())

				message := fmt.Sprintf("%s already taken", field)

				return dbsqlc.User{}, &database.SqliteError{
					StatusCode: http.StatusConflict,
					Message:    message,
					Field:      field,
					Err:        err,
				}

			case sqlite3.ErrConstraintNotNull:
				return dbsqlc.User{}, &database.SqliteError{
					StatusCode: http.StatusBadRequest,
					Message:    "missing required field",
					Err:        err,
				}
			}
		}

		return dbsqlc.User{}, err

	}

	return user, nil
}

func ListUsersService() ListUsersResponse {
	return ListUsersResponse{
		Success:          true,
		Status:           http.StatusOK,
		Message:          "Users retrieved successfully",
		DeveloperMessage: "ListUsersService executed successfully",
		Data: []User{
			{
				ID:        1,
				FirstName: "John",
				LastName:  "Banda",
				Username:  "johnbanda",
				Email:     "john.banda@example.com",
				IsActive:  true,
				CreatedAt: "2026-01-15T08:00:00Z",
			},
			{
				ID:        2,
				FirstName: "Mary",
				LastName:  "Phiri",
				Username:  "maryphiri",
				Email:     "mary.phiri@example.com",
				IsActive:  true,
				CreatedAt: "2026-02-10T09:00:00Z",
			},
		},
	}

}

func GetUserService() GetUserResponse {
	return GetUserResponse{
		Success:          true,
		Status:           http.StatusOK,
		Message:          "User retrieved successfully",
		DeveloperMessage: "User retrieved successfully",
		Data: User{
			ID:           1,
			FirstName:    "John",
			LastName:     "Banda",
			Username:     "johnbanda",
			Email:        "john.banda@example.com",
			Password:     "",
			MobileNumber: "+265991234567",
			IsActive:     true,
			LastLoginAt:  "2026-12-27T14:30:00Z",
			CreatedAt:    "2026-01-15T08:00:00Z",
			UpdatedAt:    "2026-12-27T14:30:00Z",
			DeletedAt:    "",
		},
	}

}

func UpdateUserService() {

}

func DeleteUserService() {

}

func BulkCreateUsersService() {

}

func BulkDeleteUsersService() {

}
