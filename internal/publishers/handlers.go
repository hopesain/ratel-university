package publishers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/hopesain/ratel-university/internal/database"
)

type PublishersHandler struct {
	publishersService *PublishersService
}

func NewPublishersHandler(publishersService *PublishersService) *PublishersHandler {
	return &PublishersHandler{
		publishersService: publishersService,
	}
}

type Error struct {
	Success          bool   `json:"success"`
	Message          string `json:"message"`
	DeveloperMessage string `json:"developer_message"`
}

func (p *PublishersHandler) CreatePublisherHandler(ctx *gin.Context) {
	var request CreatePublisherRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		developerMessage := err.Error()
		ctx.JSON(http.StatusBadRequest, Error{
			Success:          false,
			Message:          "invalid request",
			DeveloperMessage: developerMessage,
		})
		return
	}

	publisher, err := p.publishersService.CreatePublisherService(ctx, request)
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
			Message:          "failed to create publisher",
			DeveloperMessage: err.Error(),
		})
		return
	}

	response := CreatePublisherResponse{
		Success:          true,
		Message:          "publisher created successfully",
		DeveloperMessage: "publisher created successfully",
		Data:             publisher,
	}

	ctx.JSON(http.StatusCreated, response)

}

func (p *PublishersHandler) ListPublishersHandler(ctx *gin.Context) {
	publishers, err := p.publishersService.ListPublishersService(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, Error{
			Success:          false,
			Message:          "failed to retrieve publishers",
			DeveloperMessage: err.Error(),
		})
		return
	}

	response := ListPublishersResponse{
		Success:          true,
		Message:          "publishers retrieved successfully",
		DeveloperMessage: "publishers retrieved successfully",
		Data:             publishers,
	}

	ctx.JSON(http.StatusOK, response)

}

func (p *PublishersHandler) GetPublisherHandler(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, Error{
			Success:          false,
			Message:          "failed to retrieve the publisher",
			DeveloperMessage: err.Error(),
		})
		return
	}

	if id <= 0 {
		ctx.JSON(http.StatusBadRequest, Error{
			Success:          false,
			Message:          "publisher id cannot be negative or zero",
			DeveloperMessage: "publisher id cannot be negative or zero",
		})

		return
	}

	publisher, err := p.publishersService.GetPublisherService(ctx, id)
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
			Message:          "failed to retrieve publisher",
			DeveloperMessage: err.Error(),
		})
		return
	}

	response := GetPublisherResponse{
		Success:          true,
		Message:          "publisher retrieved successfully",
		DeveloperMessage: "publisher retrieved successfully",
		Data:             publisher,
	}

	ctx.JSON(http.StatusOK, response)

}

func (p *PublishersHandler) DeletePublisherHandler(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, Error{
			Success:          false,
			Message:          "failed to retrieve the publisher",
			DeveloperMessage: err.Error(),
		})
		return
	}

	if id <= 0 {
		ctx.JSON(http.StatusBadRequest, Error{
			Success:          false,
			Message:          "publisher id cannot be negative or zero",
			DeveloperMessage: "publisher id cannot be negative or zero",
		})

		return
	}

	rows, err := p.publishersService.DeletePublisherService(ctx, id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, Error{
			Success:          false,
			Message:          "failed to retrieve publisher",
			DeveloperMessage: err.Error(),
		})
		return
	}

	if rows == 0 {
		ctx.JSON(http.StatusNotFound, Error{
			Success:          false,
			Message:          "publisher not found",
			DeveloperMessage: "publisher not found",
		})
		return
	}

	ctx.JSON(http.StatusOK, Error{
		Success:          true,
		Message:          "publisher deleted successfully",
		DeveloperMessage: "publisher deleted successfully",
	})

}
