.PHONY: help build run test clean sqlc migrate-up migrate-down docker-up docker-down docker-build

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the application
	go build -o server ./cmd/server

run: ## Run the application
	go run cmd/server/main.go

test: ## Run tests
	go test -v ./...

test-coverage: ## Run tests with coverage
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out

sqlc: ## Generate SQLC code
	sqlc generate

migrate-up: ## Run database migrations up
	goose -dir db/migrations postgres "host=localhost port=5432 user=postgres password=postgres dbname=usersdb sslmode=disable" up

migrate-down: ## Run database migrations down
	goose -dir db/migrations postgres "host=localhost port=5432 user=postgres password=postgres dbname=usersdb sslmode=disable" down

docker-up: ## Start Docker containers
	docker-compose up -d

docker-down: ## Stop Docker containers
	docker-compose down

docker-build: ## Build Docker image
	docker-compose build

docker-logs: ## View Docker logs
	docker-compose logs -f

clean: ## Clean build artifacts
	rm -f server
	rm -f coverage.out

install-deps: ## Install required tools
	go install github.com/pressly/goose/v3/cmd/goose@latest
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest

setup: install-deps sqlc migrate-up ## Setup project (install deps, generate code, run migrations)

