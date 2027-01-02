package publishers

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

type PublishersService struct {
	queries *dbsqlc.Queries
}

func NewPublishersService(queries *dbsqlc.Queries) *PublishersService {
	return &PublishersService{
		queries: queries,
	}
}

func (p *PublishersService) CreatePublisherService(ctx context.Context, data CreatePublisherRequest) (Publisher, error) {
	dbPublisher, err := p.queries.CreatePublisher(ctx, dbsqlc.CreatePublisherParams{
		Name:    data.Name,
		City:    data.City,
		Country: data.Country,
	})
	if err != nil {
		var sqlError sqlite3.Error

		if errors.As(err, &sqlError) {
			switch sqlError.ExtendedCode {

			case sqlite3.ErrConstraintUnique, sqlite3.ErrConstraintPrimaryKey:

				field := database.UniqueField(sqlError.Error())

				message := fmt.Sprintf("%s already taken", field)

				return Publisher{}, &database.SqliteError{
					StatusCode: http.StatusConflict,
					Message:    message,
					Field:      field,
					Err:        err,
				}

			case sqlite3.ErrConstraintNotNull:
				return Publisher{}, &database.SqliteError{
					StatusCode: http.StatusBadRequest,
					Message:    "missing required field",
					Err:        err,
				}
			}
		}

		return Publisher{}, err

	}

	return Publisher{
		ID:        int(dbPublisher.ID),
		Name:      dbPublisher.Name,
		City:      dbPublisher.City,
		Country:   dbPublisher.Country,
		CreatedAt: dbPublisher.CreatedAt,
		UpdatedAt: dbPublisher.UpdatedAt,
	}, nil
}

func (p *PublishersService) ListPublishersService(ctx context.Context) ([]Publisher, error) {
	dbPublishers, err := p.queries.ListPublishers(ctx)
	if err != nil {
		return nil, err
	}

	publishers := make([]Publisher, 0, len(dbPublishers))
	for _, dbPublisher := range dbPublishers {
		publishers = append(publishers, Publisher{
			ID:        int(dbPublisher.ID),
			Name:      dbPublisher.Name,
			City:      dbPublisher.City,
			Country:   dbPublisher.Country,
			CreatedAt: dbPublisher.CreatedAt,
			UpdatedAt: dbPublisher.UpdatedAt,
		})
	}

	return publishers, nil

}

func (p *PublishersService) GetPublisherService(ctx context.Context, id int64) (Publisher, error) {
	dbPublisher, err := p.queries.GetPublisher(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return Publisher{}, &database.SqliteError{
			StatusCode: http.StatusNotFound,
			Message:    "publisher not found",
			Err:        err,
		}
	}

	if err != nil {
		return Publisher{}, err
	}

	return Publisher{
		ID:        int(dbPublisher.ID),
		Name:      dbPublisher.Name,
		City:      dbPublisher.City,
		Country:   dbPublisher.Country,
		CreatedAt: dbPublisher.CreatedAt,
		UpdatedAt: dbPublisher.UpdatedAt,
	}, nil
}

func (p *PublishersService) DeletePublisherService(ctx context.Context, id int64) (int, error) {
	rows, err := p.queries.DeletePublisher(ctx, id)
	if err != nil {
		return 0, err
	}

	return int(rows), nil
}
