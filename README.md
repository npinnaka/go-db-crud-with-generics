# Go DB CRUD with Generics

A RESTful API for managing users and orders, built with Go, PostgreSQL, `sqlc`, and a generic repository pattern.

## Features

- **Generic Repository**: Centralized CRUD logic using Go generics.
- **Store Layer**: Separated database interaction logic.
- **SQLC**: Type-safe database queries generated from SQL.
- **Migrations**: Database versioning with `golang-migrate`.
- **Validation**: Input validation using `go-playground/validator`.
- **Dockerized**: Easy setup with Docker and Docker Compose.
- **Testing**: Comprehensive unit tests for handlers, stores, and repository.

## Prerequisites

- Go 1.25+
- Docker and Docker Compose
- (Optional) `sqlc` for regenerating database code

## Getting Started

### 1. Setup Environment

Create a `.env` file in the root directory:

```env
DB_URL=postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable
PORT=8888
```

### 2. Start Database

Start the PostgreSQL database:

```bash
make db-up
```

### 3. Run Migrations

Apply the database migrations:

```bash
go run main.go -up
```

### 4. Run Locally

Run the application:

```bash
go run main.go
```

## API Documentation

The API supports CRUD operations for Users and Orders.

### Users
- `POST /users`: Create a new user.
- `GET /users?id={id}`: Get user by UUID.
- `GET /users/all`: List all users.
- `PUT /users`: Update user details.
- `DELETE /users?id={id}`: Delete user by UUID.

### Orders
- `POST /orders`: Create a new order for a user.
- `GET /orders?id={id}`: Get order by UUID.
- `GET /orders/all`: List all orders.
- `GET /orders/all?user_id={user_id}`: List orders for a specific user.
- `PUT /orders`: Update order details.
- `DELETE /orders?id={id}`: Delete order by UUID.

### Testing with .http file

You can use the `api.http` file with REST Client extensions in VS Code or JetBrains IDEs to test the endpoints.

## Development

### Makefile Commands

- `make db-up`: Start the database container.
- `make db-down`: Stop and remove the database container.
- `make build`: Build the application.
- `make test`: Run all tests.
- `make run`: Run the application.
- `make migrate-up`: Run up migrations.
- `make migrate-down`: Run down migrations.

### Project Structure

- `internal/db`: Generated SQLC code.
- `internal/handler`: HTTP handlers and request validation.
- `internal/repository`: Generic CRUD implementations.
- `internal/store`: Specialized store implementations for users and orders.
- `migrations`: SQL migration files.
- `queries`: SQL query definitions for SQLC.
