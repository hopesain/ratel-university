package departments

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/hopesain/ratel-university/internal/database"
	"github.com/hopesain/ratel-university/internal/database/dbsqlc"
	"github.com/mattn/go-sqlite3"
)

type DepartmentsService struct {
	queries dbsqlc.Queries
}

func NewDepartmentsService(queries *dbsqlc.Queries) *DepartmentsService {
	return &DepartmentsService{
		queries: *queries,
	}
}

func (d *DepartmentsService) CreateDepartmentService(ctx context.Context, data CreateDepartmentRequest) (dbsqlc.Department, error) {
	dbDepartment, err := d.queries.CreateDepartment(ctx, dbsqlc.CreateDepartmentParams{
		Name:      data.Name,
		FacultyID: data.FacultyID,
	})
	if err != nil {
		var sqlError sqlite3.Error

		if errors.As(err, &sqlError) {
			switch sqlError.ExtendedCode {

			case sqlite3.ErrConstraintUnique, sqlite3.ErrConstraintPrimaryKey:

				field := database.UniqueField(sqlError.Error())

				message := fmt.Sprintf("%s already taken", field)

				return dbsqlc.Department{}, &database.SqliteError{
					StatusCode: http.StatusConflict,
					Message:    message,
					Field:      field,
					Err:        err,
				}

			case sqlite3.ErrConstraintNotNull:
				return dbsqlc.Department{}, &database.SqliteError{
					StatusCode: http.StatusBadRequest,
					Message:    "missing required field",
					Err:        err,
				}
			}
		}

		return dbsqlc.Department{}, err
	}

	return dbDepartment, nil
}

// func (d *DepartmentsService) ListDepartmentsService(ctx context.Context)

// func (d *DepartmentsService) ListDepartmentsByFacultyService(ctx context.Context, facultyID int64)

// func (d *DepartmentsService) GetDepartmentService(ctx context.Context, id int64)

// func (d *DepartmentsService) DeleteDepartmentService(ctx context.Context, id int64)
