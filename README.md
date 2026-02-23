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
1. Install dependencies: go mod tidy
2. Run the application: go run cmd/main.go


