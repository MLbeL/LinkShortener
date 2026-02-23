# LinkShortener

LinkShortener is a URL shortening service written in Go.

> This project was created for educational purposes. Currently, only a REST API is implemented.

## Features
- User registration and authentication
- URL shortening
- Redirecting via short links
- Link management (create, update, delete)
- Route protection using JWT

## Technology Stack
- Go (net/http)
- GORM (PostgreSQL)
- JWT for authentication

## Project Structure
- cmd/ — application entry point
- configs/ — application configuration
- internal/auth/ — authentication and registration logic
- internal/link/ — link processing
- internal/user/ — user management
- pkg/ — utility packages (middleware, jwt, db, request, response)
- migrations/ — database migrations

## Getting Started
1. Copy `.env-example` to `.env` in the project root.
2. Fill in your PostgreSQL credentials and JWT secret in `.env` (see variable descriptions below).
3. Install dependencies: `go mod tidy`
4. Run the application: `go run cmd/main.go`

### Environment Variables

Create a `.env` file in the project root based on `.env-example`:

- `DB_HOST`: Host address for your PostgreSQL database (e.g., `localhost`)
- `DB_USER`: Username for PostgreSQL (e.g., `postgres`)
- `DB_PASSWORD`: Password for PostgreSQL
- `DB_NAME`: Name of your PostgreSQL database
- `DB_PORT`: Port for PostgreSQL (default is usually `5432`)
- `DB_SSLMODE`: SSL mode for PostgreSQL (e.g., `disable` for local dev)
- `SECRET`: Secret key used for JWT token signing and validation

**Note:** Use your actual PostgreSQL credentials and database info. The `SECRET` should be a strong random string, as it is used for JWT authentication.


