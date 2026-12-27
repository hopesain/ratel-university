package main

import (
	"embed"
	"fmt"
	"log/slog"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/hopesain/ratel-university/internal/config"
	"github.com/pressly/goose/v3"

	_ "github.com/mattn/go-sqlite3"
)

//go:embed db/migrations/*.sql
var DatabaseMigrations embed.FS

func main() {
	fmt.Println("Welcome to Ratel University")
	fmt.Println("The university where AURA is guaranteed.")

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

	router.GET("pong", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{
			"message": "pong",
		})
	})

	router.Run()

}
