# Ratel (Honey Badger) University

An experimental environment for exploring how artificial intelligence can be applied in academia and research institutions.

> This repository is organically written with love and care by Hope Sain.

## Prerequisites

Make sure the following tools are installed on your machine:

1. **Go:** v1.26.5 or higher.
2. **Goose:** For database migrations.
3. **SQLc:** For generating type-safe Go code from SQL queries.
4. **SQLite:** The database engine used by this project.

## Migrations & Queries

### Database Migrations

We use [Goose](https://github.com/pressly/goose) to manage database migrations.

To create a new migration, run the following command from the project root:

```bash
goose -dir db/migrations create create_users sql
```

This generates a new SQL migration file in `db/migrations`.

- Add your schema changes to the generated migration file.
- Every migration must contain both `Up` and `Down` sections.
- **Migration files are immutable once applied.** If an existing table or its structure needs to change, create a new migration instead of modifying an existing one.
- All pending migrations are automatically applied when the application starts.

### SQL Queries

All SQL queries should be written in `db/queries`.

We follow the following naming conventions when defining SQL queries:

| Query name | Purpose |
|---|---|
| `ListUsers` | Retrieve all users or records from a table. |
| `GetUser` | Retrieve a single record. |
| `CreateUser` | Create a new record. |
| `UpdateUser` | Update an existing record. |
| `DeleteUser` | Delete a record. |

The conventions for filtering, bulk creation and bulk deletion are yet to be established as the project evolves.

### Code Generation

After creating or modifying SQL queries, run the following command from the project root:

```bash
sqlc generate
```

This generates the corresponding type-safe Go code based on the queries and database schema definitions.

## Useful Links

- [Goose Documentation](https://github.com/pressly/goose)
- [OneUptime: SQLite and Go](https://oneuptime.com/blog/post/2026-02-02-sqlite-go/view)
- [Goose and SQLc](https://pressly.github.io/goose/blog/2024/goose-sqlc/)
- [SQLite Data Types](https://www.sqlite.org/datatype3.html)
- [Database Migrations in Go: A Beginner's Guide](https://hemanth101.medium.com/database-migrations-in-go-a-beginners-guide-to-goose-and-postgresql-0663de57aa7d)
- [SQLite Documentation from Coddy Docs](https://coddy.tech/docs/sqlite)