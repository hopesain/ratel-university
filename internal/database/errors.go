package database

import (
	"fmt"
	"strings"
)

type SqliteError struct {
	StatusCode int
	Message    string
	Field      string
	Err        error
}

func (s *SqliteError) Error() string {
	return fmt.Sprintf("%s: %v", s.Message, s.Err)
}

func (s *SqliteError) Unwrap() error {
	return s.Err
}

// This helper function is AI generated.
// UniqueField extracts "username" from
// "UNIQUE constraint failed: users.username" (handles multiple columns too).
func UniqueField(msg string) string {
	const prefix = "UNIQUE constraint failed: "

	i := strings.Index(msg, prefix)
	if i < 0 {
		return ""
	}

	// take only the first "table.column" pair; multi-column
	// constraints arrive comma-separated
	column := strings.TrimSpace(msg[i+len(prefix):])
	if comma := strings.Index(column, ","); comma >= 0 {
		column = column[:comma]
	}
	if dot := strings.LastIndex(column, "."); dot >= 0 {
		return column[dot+1:]
	}
	return column
}
