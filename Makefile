# Makefile for Insider Project

.PHONY: help build run test clean docker-build docker-up docker-down migrate

# Default target
help:
	@echo "Available targets:"
	@echo "  build         - Build the application"
	@echo "  run           - Run the application locally"
	@echo "  test          - Run tests"
	@echo "  clean         - Clean build artifacts"
	@echo "  docker-build  - Build Docker image"
	@echo "  docker-up     - Start all services with Docker Compose"
	@echo "  docker-down   - Stop all services"
	@echo "  migrate       - Run database migrations"
	@echo "  dev           - Start development environment"

# Build the application
build:
	go build -o bin/insider-project main.go

# Run the application
run:
	go run main.go

# Run tests
test:
	go test -v ./...

# Run tests with coverage
test-coverage:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Clean build artifacts
clean:
	rm -rf bin/
	rm -f coverage.out coverage.html

# Build Docker image
docker-build:
	docker build -t insider-project .

# Start all services with Docker Compose
docker-up:
	docker-compose up -d

# Stop all services
docker-down:
	docker-compose down

# View logs
logs:
	docker-compose logs -f

# Run database migrations
migrate:
	go run main.go migrate

# Development environment
dev: docker-up
	@echo "Development environment started!"
	@echo "API: http://localhost:8080"
	@echo "Grafana: http://localhost:3000 (admin/admin)"
	@echo "Prometheus: http://localhost:9090"

# Format code
fmt:
	go fmt ./...

# Lint code
lint:
	golangci-lint run

# Install dependencies
deps:
	go mod download
	go mod tidy

# Generate mocks (if using mockgen)
mocks:
	mockgen -source=internal/repository/interfaces.go -destination=internal/mocks/repository_mocks.go

# Security scan
security:
	gosec ./...

# Benchmark tests
benchmark:
	go test -bench=. -benchmem ./...
