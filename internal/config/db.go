package config

import (
	"database/sql"
	"time"
)

func NewSQLiteDatabase(databasePath string) (*sql.DB, error) {
	// Connection string with configuration options
	// _journal_mode=WAL enables Write-Ahead Logging for better concurrency
	// _busy_timeout=5000 waits up to 5 seconds when database is locked
	// _synchronous=NORMAL balances safety and performance
	// _cache_size=-64000 sets 64MB cache (negative = KB)
	// _foreign_keys=ON enables foreign key constraint enforcement
	dsn := databasePath + "?_journal_mode=WAL&_busy_timeout=5000&_synchronous=NORMAL&_cache_size=-64000&_foreign_keys=ON"

	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, err
	}

	// Configure connection pool settings
	// SQLite works best with limited connections due to file locking
	db.SetMaxOpenConns(1) // SQLite supports only one writer at a time
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(time.Hour)

	// Verify connection works
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}
