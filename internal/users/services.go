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

	params := dbsqlc.CreateUserParams{
		FirstName:    data.FirstName,
		LastName:     data.LastName,
		Username:     data.Username,
		Email:        data.Email,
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

func (u *UsersService) ListUsersService(ctx context.Context) ([]User, error) {
	dbUsers, err := u.queries.ListUsers(ctx)
	if err != nil {
		return nil, err
	}

	users := make([]User, 0, len(dbUsers))
	for _, dbUser := range dbUsers {
		users = append(users, ToUser(dbUser))
	}

	return users, nil
}

func GetUserService() GetUserResponse {
	return GetUserResponse{
		Success:          true,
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
