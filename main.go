package main

import (
	"embed"
	"log/slog"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/hopesain/ratel-university/internal/config"
	"github.com/hopesain/ratel-university/internal/database/dbsqlc"
	"github.com/hopesain/ratel-university/internal/departments"
	"github.com/hopesain/ratel-university/internal/faculties"
	"github.com/hopesain/ratel-university/internal/publishers"
	"github.com/hopesain/ratel-university/internal/users"
	"github.com/pressly/goose/v3"

	_ "github.com/mattn/go-sqlite3"
)

//go:embed db/migrations/*.sql
var DatabaseMigrations embed.FS

func main() {
	slog.Info("Welcome to Ratel University")
	slog.Info("The university where AURA is guaranteed")

	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	slog.SetDefault(logger)

	db, err := config.NewSQLiteDatabase("./app.db")
	if err != nil {
		slog.Error("failed to initiate the database", "error", err)
		os.Exit(1)
	}
	slog.Info("Database initialized")

	defer db.Close()

	goose.SetBaseFS(DatabaseMigrations)

	if err := goose.SetDialect("sqlite3"); err != nil {
		slog.Error("failed to set dialect", "error", err)
		os.Exit(1)
	}

	if err := goose.Up(db, "db/migrations"); err != nil {
		slog.Error("failed to run migrations", "error", err)
		os.Exit(1)
	}

	router := gin.Default()

	queries := dbsqlc.New(db)

	usersService := users.NewUsersServices(queries)
	usersHandler := users.NewUsersHandler(usersService)
	router.POST("/users", usersHandler.CreateUserHandler)
	router.GET("/users", usersHandler.ListUsersHandler)
	router.GET("/users/:id", usersHandler.GetUserHandler)
	router.PATCH("/users/:id", users.UpdateUserHandler)
	router.DELETE("/users/:id", users.DeleteUserHandler)
	router.POST("/users/bulk", users.BulkCreateUsersHandler)
	router.DELETE("/users/bulk", users.BulkDeleteUsersHandler)

	facultiesService := faculties.NewFacultiesService(queries)
	facultiesHandler := faculties.NewFacultiesHandler(facultiesService)
	router.POST("/faculties", facultiesHandler.CreateFacultyHandler)
	router.GET("/faculties", facultiesHandler.ListFacultiesHandler)
	router.GET("/faculties/:id", facultiesHandler.GetFacultyHandler)
	router.DELETE("/faculties/:id", facultiesHandler.DeleteFacultyHandler)

	departmentsService := departments.NewDepartmentsService(queries)
	departmentsHandler := departments.NewDepartmentsHandler(departmentsService)
	router.POST("/departments", departmentsHandler.CreateDepartmentHandler)
	router.GET("/departments", departmentsHandler.ListDepartmentsHandler)
	router.GET("/departments/:id", departmentsHandler.GetDepartmentHandler)
	router.DELETE("/departments/:id", departmentsHandler.DeleteDepartmentHandler)

	publishersService := publishers.NewPublishersService(queries)
	publishersHandler := publishers.NewPublishersHandler(publishersService)
	router.POST("/publishers", publishersHandler.CreatePublisherHandler)
	router.GET("/publishers", publishersHandler.ListPublishersHandler)
	router.GET("/publishers/:id", publishersHandler.GetPublisherHandler)
	router.DELETE("/publishers/:id", publishersHandler.DeletePublisherHandler)

	router.Run()

}
