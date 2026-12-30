package database

type SqliteError struct {
	StatusCode     int    // StutusCode = 409
	Message        string // Email already taken or username already taken
	ErrDescription error  // UNIQUE constraint failed: users.username
}

func (s *SqliteError) Error() string {
	return s.Message
}

func (s *SqliteError) Unwrap() error {
	return s.ErrDescription
}
