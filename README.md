# User Management API

A RESTful API built with Go, GoFiber, PostgreSQL, and SQLC for managing users with date of birth and calculated age.

## 🚀 Features

- ✅ CRUD operations for users
- ✅ Dynamic age calculation from date of birth
- ✅ Input validation using go-playground/validator
- ✅ Structured logging with Uber Zap
- ✅ Request ID middleware for request tracking
- ✅ Request duration logging
- ✅ Pagination support for listing users
- ✅ Docker support
- ✅ Unit tests for age calculation

## 📋 Prerequisites

- Go 1.21 or higher
- PostgreSQL 12 or higher
- Docker and Docker Compose (optional, for containerized setup)

## 🛠️ Setup

### Option 1: Using Docker Compose (Recommended)

1. Clone the repository
2. Run the application:
   ```bash
   docker-compose up -d
   ```

This will start:
- PostgreSQL database on port 5432
- API server on port 8080

### Option 2: Local Development

1. Install dependencies:
   ```bash
   go mod download
   ```

2. Set up PostgreSQL database and create the database:
   ```sql
   CREATE DATABASE usersdb;
   ```

3. Run database migrations:
   ```bash
   # Install goose (migration tool) if not already installed
   go install github.com/pressly/goose/v3/cmd/goose@latest
   
   # Run migrations
   goose -dir db/migrations postgres "host=localhost port=5432 user=postgres password=postgres dbname=usersdb sslmode=disable" up
   ```

4. Generate SQLC code:
   ```bash
   sqlc generate
   ```

5. Set environment variables (or use defaults):
   ```bash
   export DB_HOST=localhost
   export DB_PORT=5432
   export DB_USER=postgres
   export DB_PASSWORD=postgres
   export DB_NAME=usersdb
   export DB_SSLMODE=disable
   export SERVER_PORT=8080
   export SERVER_HOST=0.0.0.0
   ```

6. Run the server:
   ```bash
   go run cmd/server/main.go
   ```

## 📡 API Endpoints

### Create User
**POST** `/users`

Request:
```json
{
  "name": "Alice",
  "dob": "1990-05-10"
}
```

Response:
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10"
}
```

### Get User by ID
**GET** `/users/:id`

Response:
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10",
  "age": 34
}
```

### Update User
**PUT** `/users/:id`

Request:
```json
{
  "name": "Alice Updated",
  "dob": "1991-03-15"
}
```

Response:
```json
{
  "id": 1,
  "name": "Alice Updated",
  "dob": "1991-03-15"
}
```

### Delete User
**DELETE** `/users/:id`

Response: `204 No Content`

### List All Users
**GET** `/users`

Response (without pagination):
```json
[
  {
    "id": 1,
    "name": "Alice",
    "dob": "1990-05-10",
    "age": 34
  }
]
```

Response (with pagination):
```json
{
  "users": [
    {
      "id": 1,
      "name": "Alice",
      "dob": "1990-05-10",
      "age": 34
    }
  ],
  "total": 1,
  "page": 1,
  "page_size": 10,
  "total_pages": 1
}
```

Query Parameters:
- `page` (optional): Page number (default: 1)
- `page_size` (optional): Items per page (default: 10, max: 100)

## 🧪 Testing

Run unit tests:
```bash
go test ./internal/models/...
```

Run all tests:
```bash
go test ./...
```

## 📁 Project Structure

```
/cmd/server/main.go          # Application entry point
/config/                     # Configuration management
/db/
  /migrations/              # Database migrations
  /query/                   # SQL queries for SQLC
  /sqlc/                    # Generated SQLC code
/internal/
  /handler/                 # HTTP handlers
  /repository/              # Data access layer
  /service/                 # Business logic
  /routes/                  # Route definitions
  /middleware/              # HTTP middleware
  /models/                  # Domain models
  /logger/                  # Logger setup
```

## 🔧 Tech Stack

- **GoFiber**: Web framework
- **PostgreSQL**: Database
- **SQLC**: Type-safe SQL code generation
- **Uber Zap**: Structured logging
- **go-playground/validator**: Input validation

## 📝 Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `SERVER_PORT` | Server port | `8080` |
| `SERVER_HOST` | Server host | `0.0.0.0` |
| `DB_HOST` | Database host | `localhost` |
| `DB_PORT` | Database port | `5432` |
| `DB_USER` | Database user | `postgres` |
| `DB_PASSWORD` | Database password | `postgres` |
| `DB_NAME` | Database name | `usersdb` |
| `DB_SSLMODE` | SSL mode | `disable` |

## 🐳 Docker

Build the Docker image:
```bash
docker build -t users-api .
```

Run with Docker Compose:
```bash
docker-compose up -d
```

Stop services:
```bash
docker-compose down
```

## 📄 License

MIT

