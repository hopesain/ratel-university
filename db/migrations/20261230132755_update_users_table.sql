-- +goose Up
CREATE TABLE users_new (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    first_name TEXT NOT NULL,
    last_name TEXT NOT NULL,
    username TEXT NOT NULL UNIQUE,
    email TEXT NOT NULL UNIQUE,
    password TEXT NOT NULL,
    mobile_number TEXT NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE CHECK (is_active IN (0, 1)),
    last_login_at TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TEXT NOT NULL DEFAULT ''
);

INSERT INTO users_new (id, first_name, last_name, username, email, password,
                       mobile_number, is_active, last_login_at, created_at, updated_at, deleted_at)
SELECT id, first_name, last_name, username,
       COALESCE(email, ''),
       password, mobile_number, is_active,
       COALESCE(last_login_at, ''),
       created_at, updated_at,
       COALESCE(deleted_at, '')
FROM users;

DROP TABLE users;
ALTER TABLE users_new RENAME TO users;

-- +goose Down
CREATE TABLE users_old (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    first_name TEXT NOT NULL,
    last_name TEXT NOT NULL,
    username TEXT NOT NULL UNIQUE,
    email TEXT UNIQUE,
    password TEXT NOT NULL,
    mobile_number TEXT NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE CHECK (is_active IN (0, 1)),
    last_login_at TEXT,
    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TEXT
);

INSERT INTO users_old (id, first_name, last_name, username, email, password,
                       mobile_number, is_active, last_login_at, created_at, updated_at, deleted_at)
SELECT id, first_name, last_name, username, email, password,
       mobile_number, is_active, last_login_at, created_at, updated_at, deleted_at
FROM users;

DROP TABLE users;
ALTER TABLE users_old RENAME TO users;