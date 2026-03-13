.PHONY: help build run test clean install-deps lint fmt

# Default target
help:
	@echo "Available targets:"
	@echo "  make build       - Build the application"
	@echo "  make run         - Run the application"
	@echo "  make test        - Run all tests"
	@echo "  make test-repo   - Run repository tests"
	@echo "  make test-svc    - Run service tests"
	@echo "  make clean       - Clean build artifacts"
	@echo "  make install-deps - Install dependencies"
	@echo "  make lint        - Run linter"
	@echo "  make fmt         - Format code"
	@echo "  make dev         - Run in development mode with hot reload"

# Build the application
build:
	@echo "Building application..."
	go build -o ./bin/app ./cmd/fiber/main.go
	@echo "Build complete: ./bin/app"

# Run the application
run: build
	@echo "Starting application..."
	./bin/app

# Run all tests
test:
	@echo "Running tests..."
	go test -v ./...

# Run repository tests
test-repo:
	@echo "Running repository tests..."
	go test -v ./tests/repositories/...

# Run service tests
test-svc:
	@echo "Running service tests..."
	go test -v ./tests/service/...

# Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -rf ./bin
	go clean

# Install dependencies
install-deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

# Run linter (requires golangci-lint)
lint:
	@echo "Running linter..."
	golangci-lint run ./...

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Run with air for hot reload (requires air: go install github.com/cosmtrek/air@latest)
dev:
	@echo "Running in development mode..."
	air

# Generate mocks
generate-mocks:
	@echo "Generating mocks..."
	go generate ./...

# View help information
.DEFAULT_GOAL := help

mockservice:
	@echo "Generating data mocks..."
	mockgen -package=mock_services -source=data_provider/repositories/interface.go -destination=mocks/repositories_mock.go
	@echo "Generating gorm mocks..."
	mockgen -package=mock_services -source=pkg/databases/gorm/gorm.go -destination=mocks/gorm_mock.go
