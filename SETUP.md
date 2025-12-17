# Setup Guide

## Quick Start with Docker (Recommended)

1. **Start the services:**
   ```bash
   docker-compose up -d
   ```

2. **Wait for database to be ready** (about 10-15 seconds)

3. **Run migrations:**
   ```bash
   # Inside the app container
   docker-compose exec app sh
   # Then run migrations (you'll need goose installed)
   ```

   Or run migrations from your host:
   ```bash
   # Install goose first
   go install github.com/pressly/goose/v3/cmd/goose@latest
   
   # Run migrations
   make migrate-up
   ```

4. **Generate SQLC code:**
   ```bash
   make sqlc
   # Or: sqlc generate
   ```

5. **Test the API:**
   ```bash
   curl http://localhost:8080/health
   ```

## Local Development Setup

### Prerequisites
- Go 1.21+
- PostgreSQL 12+
- SQLC installed: `go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest`
- Goose installed: `go install github.com/pressly/goose/v3/cmd/goose@latest`

### Steps

1. **Install dependencies:**
   ```bash
   go mod download
   ```

2. **Set up PostgreSQL:**
   ```sql
   CREATE DATABASE usersdb;
   ```

3. **Configure environment** (optional, defaults are provided):
   ```bash
   export DB_HOST=localhost
   export DB_PORT=5432
   export DB_USER=postgres
   export DB_PASSWORD=postgres
   export DB_NAME=usersdb
   export DB_SSLMODE=disable
   ```

4. **Run migrations:**
   ```bash
   make migrate-up
   ```

5. **Generate SQLC code:**
   ```bash
   make sqlc
   ```

6. **Run the server:**
   ```bash
   make run
   # Or: go run cmd/server/main.go
   ```

## Testing

Run tests:
```bash
make test
```

Run tests with coverage:
```bash
make test-coverage
```

## Common Commands

- `make build` - Build the application
- `make run` - Run the application
- `make test` - Run tests
- `make sqlc` - Generate SQLC code
- `make migrate-up` - Run database migrations
- `make migrate-down` - Rollback database migrations
- `make docker-up` - Start Docker containers
- `make docker-down` - Stop Docker containers
- `make clean` - Clean build artifacts

## Troubleshooting

### SQLC Generation Issues
If you get errors about missing SQLC generated code:
1. Make sure you've run `sqlc generate` or `make sqlc`
2. Check that `db/query/users.sql` exists
3. Verify `sqlc.yaml` configuration

### Database Connection Issues
1. Verify PostgreSQL is running: `pg_isready`
2. Check environment variables match your database setup
3. Ensure database exists: `psql -l | grep usersdb`

### Migration Issues
1. Make sure goose is installed: `which goose`
2. Verify database connection string is correct
3. Check migration files are in `db/migrations/`

