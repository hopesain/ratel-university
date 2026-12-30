package database

import (
	"database/sql"
	"errors"
	"fmt"
)

type ErrorKind string

const (
	ErrNotFound   ErrorKind = "not_found"
	ErrConstraint ErrorKind = "constraint"
	ErrConflict   ErrorKind = "conflict"
)

type DatabaseError struct {
	Kind  string
	Field string
	Error error
}

func MapDBError(err error) error {
	if err == nil {
		return err
	}

	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("%w: %v", ErrNotFound, err)
	}

	return nil
}
