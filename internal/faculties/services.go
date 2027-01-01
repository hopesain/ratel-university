package faculties

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"

	"github.com/hopesain/ratel-university/internal/database"
	"github.com/hopesain/ratel-university/internal/database/dbsqlc"
	"github.com/mattn/go-sqlite3"
)

type FacultiesService struct {
	queries *dbsqlc.Queries
}

func NewFacultiesService(queries *dbsqlc.Queries) *FacultiesService {
	return &FacultiesService{
		queries: queries,
	}
}

func (f *FacultiesService) CreateFacultyService(ctx context.Context, data CreateFacultyRequest) (dbsqlc.Faculty, error) {
	faculty, err := f.queries.CreateFaculty(ctx, data.Name)
	if err != nil {
		var sqlError sqlite3.Error

		if errors.As(err, &sqlError) {
			switch sqlError.ExtendedCode {

			case sqlite3.ErrConstraintUnique, sqlite3.ErrConstraintPrimaryKey:

				field := database.UniqueField(sqlError.Error())

				message := fmt.Sprintf("%s already taken", field)

				return dbsqlc.Faculty{}, &database.SqliteError{
					StatusCode: http.StatusConflict,
					Message:    message,
					Field:      field,
					Err:        err,
				}

			case sqlite3.ErrConstraintNotNull:
				return dbsqlc.Faculty{}, &database.SqliteError{
					StatusCode: http.StatusBadRequest,
					Message:    "missing required field",
					Err:        err,
				}
			}
		}

		return dbsqlc.Faculty{}, err

	}
	
	return faculty, nil
}

func (f *FacultiesService) ListFacultiesService(ctx context.Context) ([]Faculty, error) {
	dbFaculties, err := f.queries.ListFaculties(ctx)
	if err != nil {
		return nil, err
	}

	faculties := make([]Faculty, 0, len(dbFaculties))
	for _, dbFaculty := range dbFaculties {
		faculties = append(faculties, ToFaculty(dbFaculty))
	}

	return faculties, nil
}

func (f *FacultiesService) GetFacultyService(ctx context.Context, id int64) (Faculty, error) {
	dbFaculty, err := f.queries.GetFaculty(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return Faculty{}, &database.SqliteError{
			StatusCode: http.StatusNotFound,
			Message:    "faculty not found",
			Err:        err,
		}
	}

	if err != nil {
		return Faculty{}, err
	}

	return ToFaculty(dbFaculty), nil
}

func (f *FacultiesService) DeleteFacultyService(ctx context.Context, id int64) (bool, error) {
	err := f.queries.DeleteFaculty(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return false, &database.SqliteError{
			StatusCode: http.StatusNotFound,
			Message:    "faculty not found",
			Err:        err,
		}
	}

	if err != nil {
		return false, err
	}

	return true, nil
}
