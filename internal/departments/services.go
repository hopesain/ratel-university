package departments

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"

	"github.com/hopesain/ratel-university/internal/database"
	"github.com/hopesain/ratel-university/internal/database/dbsqlc"
	"github.com/hopesain/ratel-university/internal/faculties"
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

func (d *DepartmentsService) CreateDepartmentService(ctx context.Context, data CreateDepartmentRequest) (Department, error) {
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

				return Department{}, &database.SqliteError{
					StatusCode: http.StatusConflict,
					Message:    message,
					Field:      field,
					Err:        err,
				}

			case sqlite3.ErrConstraintNotNull:
				return Department{}, &database.SqliteError{
					StatusCode: http.StatusBadRequest,
					Message:    "missing required field",
					Err:        err,
				}
			}
		}

		return Department{}, err
	}

	department, err := d.GetDepartmentService(ctx, dbDepartment.ID)
	if err != nil {
		return Department{}, err
	}

	return department, nil
}

func (d *DepartmentsService) ListDepartmentsService(ctx context.Context) ([]Department, error) {
	dbDepartments, err := d.queries.ListDepartments(ctx)
	if err != nil {
		return nil, err
	}

	departments := make([]Department, 0, len(dbDepartments))
	for _, dbDepartment := range dbDepartments {
		departments = append(departments, Department{
			ID:   int(dbDepartment.ID),
			Name: dbDepartment.Name,
			Faculty: faculties.Faculty{
				ID:        int(dbDepartment.FacultyID),
				Name:      dbDepartment.FacultyName,
				CreatedAt: dbDepartment.FacultyCreatedAt,
				UpdatedAt: dbDepartment.FacultyUpdatedAt,
			},
			CreatedAt: dbDepartment.CreatedAt,
			UpdatedAt: dbDepartment.UpdatedAt,
		})
	}

	return departments, nil

}

func (d *DepartmentsService) ListDepartmentsByFacultyService(ctx context.Context, facultyID int64) ([]Department, error) {
	dbDepartments, err := d.queries.ListDepartmentsByFaculty(ctx, facultyID)
	if err != nil {
		return nil, err
	}

	departments := make([]Department, 0, len(dbDepartments))
	for _, dbDepartment := range dbDepartments {
		departments = append(departments, Department{
			ID:   int(dbDepartment.ID),
			Name: dbDepartment.Name,
			Faculty: faculties.Faculty{
				ID:        int(dbDepartment.FacultyID),
				Name:      dbDepartment.FacultyName,
				CreatedAt: dbDepartment.FacultyCreatedAt,
				UpdatedAt: dbDepartment.FacultyUpdatedAt,
			},
			CreatedAt: dbDepartment.CreatedAt,
			UpdatedAt: dbDepartment.UpdatedAt,
		})
	}

	return departments, nil
}

func (d *DepartmentsService) GetDepartmentService(ctx context.Context, id int64) (Department, error) {
	dbDepartment, err := d.queries.GetDepartment(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return Department{}, &database.SqliteError{
			StatusCode: http.StatusNotFound,
			Message:    "faculty not found",
			Err:        err,
		}
	}

	if err != nil {
		return Department{}, err
	}

	return Department{
		ID:   int(dbDepartment.ID),
		Name: dbDepartment.Name,
		Faculty: faculties.Faculty{
			ID:        int(dbDepartment.FacultyID),
			Name:      dbDepartment.FacultyName,
			CreatedAt: dbDepartment.FacultyCreatedAt,
			UpdatedAt: dbDepartment.FacultyUpdatedAt,
		},
		CreatedAt: dbDepartment.CreatedAt,
		UpdatedAt: dbDepartment.UpdatedAt,
	}, nil

}

func (d *DepartmentsService) DeleteDepartmentService(ctx context.Context, id int64) (int, error) {
	rows, err := d.queries.DeleteDepartment(ctx, id)
	if err != nil {
		return 0, err
	}

	return int(rows), nil
}
