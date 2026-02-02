.PHONY: help deps build run test clean docker-build docker-up docker-down lint format

# Default target
help:
	@echo "LiveEvent Platform - Available Commands:"
	@echo ""
	@echo "  make deps           - Install dependencies for all services"
	@echo "  make build          - Build all services"
	@echo "  make run-all        - Run all services concurrently"
	@echo "  make test           - Run tests for all services"
	@echo "  make clean          - Clean build artifacts"
	@echo "  make lint           - Run linters on all services"
	@echo "  make format         - Format code for all services"
	@echo ""
	@echo "  Individual Services:"
	@echo "  make run-gateway    - Run API Gateway"
	@echo "  make run-ticketing  - Run Ticketing Service"
	@echo "  make run-user       - Run User Service"
	@echo "  make run-payment    - Run Payment Service"
	@echo "  make run-notification - Run Notification Service"
	@echo "  make run-analytics  - Run Analytics Service"
	@echo ""
	@echo "  Docker Commands:"
	@echo "  make docker-build   - Build Docker images"
	@echo "  make docker-up      - Start services with Docker Compose"
	@echo "  make docker-down    - Stop Docker Compose services"
	@echo "  make docker-logs    - View Docker Compose logs"
	@echo "  make docker-ps      - Show Docker container status"
	@echo "  make docker-restart - Restart all Docker services"
	@echo "  make docker-clean   - Stop and remove all containers and volumes"

# Install dependencies
deps:
	@echo "Installing dependencies for all services..."
	@cd shared && go mod download
	@cd services/api-gateway && go mod download
	@cd services/ticketing && go mod download
	@cd services/user && go mod download
	@cd services/payment && go mod download
	@cd services/notification && go mod download
	@cd services/analytics && go mod download
	@echo "Dependencies installed successfully"

# Build all services
build:
	@echo "Building all services..."
	@cd services/api-gateway && go build -o ../../bin/api-gateway ./cmd/server
	@cd services/ticketing && go build -o ../../bin/ticketing ./cmd/server
	@cd services/user && go build -o ../../bin/user ./cmd/server
	@cd services/payment && go build -o ../../bin/payment ./cmd/server
	@cd services/notification && go build -o ../../bin/notification ./cmd/server
	@cd services/analytics && go build -o ../../bin/analytics ./cmd/server
	@echo "Build completed successfully"

# Run all services concurrently
run-all:
	@echo "Starting all services..."
	@trap 'kill 0' EXIT; \
	cd services/api-gateway && go run ./cmd/server & \
	cd services/ticketing && go run ./cmd/server & \
	cd services/user && go run ./cmd/server & \
	cd services/payment && go run ./cmd/server & \
	cd services/notification && go run ./cmd/server & \
	cd services/analytics && go run ./cmd/server & \
	wait

# Run individual services
run-gateway:
	@echo "Starting API Gateway..."
	@cd services/api-gateway && go run ./cmd/server

run-ticketing:
	@echo "Starting Ticketing Service..."
	@cd services/ticketing && go run ./cmd/server

run-user:
	@echo "Starting User Service..."
	@cd services/user && go run ./cmd/server

run-payment:
	@echo "Starting Payment Service..."
	@cd services/payment && go run ./cmd/server

run-notification:
	@echo "Starting Notification Service..."
	@cd services/notification && go run ./cmd/server

run-analytics:
	@echo "Starting Analytics Service..."
	@cd services/analytics && go run ./cmd/server

# Run tests
test:
	@echo "Running tests for all services..."
	@cd shared && go test -v ./...
	@cd services/api-gateway && go test -v ./...
	@cd services/ticketing && go test -v ./...
	@cd services/user && go test -v ./...
	@cd services/payment && go test -v ./...
	@cd services/notification && go test -v ./...
	@cd services/analytics && go test -v ./...

# Test individual services
test-gateway:
	@cd services/api-gateway && go test -v ./...

test-ticketing:
	@cd services/ticketing && go test -v ./...

test-user:
	@cd services/user && go test -v ./...

test-payment:
	@cd services/payment && go test -v ./...

test-notification:
	@cd services/notification && go test -v ./...

test-analytics:
	@cd services/analytics && go test -v ./...

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf bin/
	@find . -name "*.test" -delete
	@find . -name "*.out" -delete
	@echo "Clean completed"

# Lint code
lint:
	@echo "Running linters..."
	@which golangci-lint > /dev/null || (echo "golangci-lint not installed. Run: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest" && exit 1)
	@cd shared && golangci-lint run
	@cd services/api-gateway && golangci-lint run
	@cd services/ticketing && golangci-lint run
	@cd services/user && golangci-lint run
	@cd services/payment && golangci-lint run
	@cd services/notification && golangci-lint run
	@cd services/analytics && golangci-lint run
	@echo "Linting completed"

# Format code
format:
	@echo "Formatting code..."
	@cd shared && go fmt ./...
	@cd services/api-gateway && go fmt ./...
	@cd services/ticketing && go fmt ./...
	@cd services/user && go fmt ./...
	@cd services/payment && go fmt ./...
	@cd services/notification && go fmt ./...
	@cd services/analytics && go fmt ./...
	@echo "Formatting completed"

# Docker commands
docker-build:
	@echo "Building Docker images..."
	@docker-compose build

docker-up:
	@echo "Starting services with Docker Compose..."
	@docker-compose up -d
	@echo ""
	@echo "Services started successfully!"
	@echo "API Gateway: http://localhost:8080"
	@echo "RabbitMQ Management UI: http://localhost:15672 (admin/admin123)"
	@echo ""
	@echo "Run 'make docker-logs' to view logs"
	@echo "Run 'make docker-ps' to check status"

docker-down:
	@echo "Stopping Docker Compose services..."
	@docker-compose down

docker-logs:
	@docker-compose logs -f

docker-ps:
	@docker-compose ps

docker-restart:
	@echo "Restarting all Docker services..."
	@docker-compose restart

docker-clean:
	@echo "WARNING: This will remove all containers, networks, and volumes!"
	@read -p "Are you sure? [y/N] " -n 1 -r; \
	echo; \
	if [[ $$REPLY =~ ^[Yy]$$ ]]; then \
		docker-compose down -v; \
		echo "Clean completed"; \
	else \
		echo "Cancelled"; \
	fi

# Docker service-specific commands
docker-restart-user:
	@docker-compose restart user-service

docker-restart-gateway:
	@docker-compose restart api-gateway

docker-rebuild-user:
	@echo "Rebuilding user service..."
	@docker-compose up -d --build user-service

docker-rebuild-gateway:
	@echo "Rebuilding API gateway..."
	@docker-compose up -d --build api-gateway

# Database commands via Docker
docker-db-shell:
	@docker-compose exec postgres psql -U postgres -d liveevent

docker-db-backup:
	@echo "Creating database backup..."
	@docker-compose exec postgres pg_dump -U postgres liveevent > backup_$$(date +%Y%m%d_%H%M%S).sql
	@echo "Backup created: backup_$$(date +%Y%m%d_%H%M%S).sql"

docker-db-restore:
	@echo "Restoring database from backup..."
	@test -f $(FILE) || (echo "Usage: make docker-db-restore FILE=backup.sql" && exit 1)
	@cat $(FILE) | docker-compose exec -T postgres psql -U postgres -d liveevent

# Redis commands via Docker
docker-redis-cli:
	@docker-compose exec redis redis-cli -a redis123
