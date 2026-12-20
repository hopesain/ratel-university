package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/hopesain/ratel-university/internal/config"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	fmt.Println("Welcome to Ratel University")
	fmt.Println("The university where aura is guaranteed.")

	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	slog.SetDefault(logger)

	db, err := config.NewSQLiteDatabase("./app.db")
	if err != nil {
		slog.Error("failed to initiate the database", "error", err)
		os.Exit(1)
	}
	slog.Info("Database initialized")

	defer db.Close()
}
