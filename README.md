# Backend Template

A Go backend starter template for building web APIs with Gin, GORM, and PostgreSQL.

This template is designed to help you bootstrap a production-ready backend service with:

- RESTful route structure for authentication, users, and posts
- Gin HTTP router for middleware, routing, and JSON handling
- GORM ORM support with automatic model migrations
- PostgreSQL database connectivity using DSN configuration
- Environment loading via `godotenv`
- Clean internal package separation for database, models, routes, handlers, and middleware

## Project Structure

- `cmd/server/main.go` — application entry point and server bootstrap
- `internal/database/database.go` — database connection and migrations
- `internal/models/models.go` — GORM model definitions (`User`, `Profile`, `Post`)
- `internal/routes/routes.go` — route registration
- `internal/routes/auth`, `internal/routes/posts`, `internal/routes/users` — API route modules
- `internal/handlers` — request handlers and business logic
- `internal/middleware` — request middleware
- `migrations/001_create_users.sql` — starter migration script

## Features

- Modular route registration under `/api`
- Auth and user management flow
- Post CRUD operations scaffolded
- GORM auto migrate support for SQL schema management
- Environment-driven configuration with sensible defaults

## Getting Started

1. Copy or clone this template into your own project.
2. Set up your environment variables:

```env
PORT=8080
DATABASE_DSN=host=localhost user=postgres password=postgres dbname=cryntra_dev port=5432 sslmode=disable TimeZone=UTC
```

3. Run the application:

```bash
cd cmd/server
go run .
```

4. Open your API at `http://localhost:8080`.

## Environment Variables

- `PORT` — HTTP server port (default: `8080`)
- `DATABASE_DSN` — PostgreSQL DSN string. If unset, the template defaults to a local Postgres connection:
  `host=localhost user=postgres password=postgres dbname=cryntra_dev port=5432 sslmode=disable TimeZone=UTC`

## Customize the Template

- Update models in `internal/models/models.go`
- Add new handlers in `internal/handlers`
- Extend routes in `internal/routes`
- Add middleware in `internal/middleware`
- Customize database configuration in `internal/database`

## Notes

This repository is built as a backend template and can be adapted for services that need API routing, authentication, data models, and database migrations.
