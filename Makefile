.PHONY: all build run test clean docker-build docker-run help

# Variables
BINARY_NAME=tictactoe-server
DOCKER_IMAGE=tictactoe-server
PORT=8080

all: test build

# Build the application
build:
	@echo "Building..."
	@go build -o $(BINARY_NAME) .
	@echo "Build complete!"

# Run the application
run:
	@echo "Running application..."
	@go run .

# Run tests
test:
	@echo "Running tests..."
	@go test -v -race -coverprofile=coverage.txt ./...
	@echo "Tests complete!"

# Run tests with coverage report
coverage:
	@echo "Running tests with coverage..."
	@go test -v -race -coverprofile=coverage.txt ./...
	@go tool cover -html=coverage.txt -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@go clean
	@rm -f $(BINARY_NAME)
	@rm -f coverage.txt coverage.html
	@echo "Clean complete!"

# Install dependencies
deps:
	@echo "Installing dependencies..."
	@go mod download
	@go mod tidy
	@echo "Dependencies installed!"

# Format code
fmt:
	@echo "Formatting code..."
	@go fmt ./...
	@echo "Formatting complete!"

# Run linter
lint:
	@echo "Running linter..."
	@golangci-lint run
	@echo "Linting complete!"

# Build Docker image
docker-build:
	@echo "Building Docker image..."
	@docker build -t $(DOCKER_IMAGE):latest .
	@echo "Docker build complete!"

# Run with Docker
docker-run:
	@echo "Running with Docker..."
	@docker run -p $(PORT):$(PORT) --name $(BINARY_NAME) $(DOCKER_IMAGE):latest

# Run with Docker Compose
docker-compose-up:
	@echo "Starting with Docker Compose..."
	@docker-compose up -d
	@echo "Application started!"

# Stop Docker Compose
docker-compose-down:
	@echo "Stopping Docker Compose..."
	@docker-compose down
	@echo "Application stopped!"

# Development mode with hot reload (requires air)
dev:
	@echo "Starting development mode..."
	@air

# Help
help:
	@echo "Available targets:"
	@echo "  make build           - Build the application"
	@echo "  make run             - Run the application"
	@echo "  make test            - Run tests"
	@echo "  make coverage        - Run tests with coverage report"
	@echo "  make clean           - Clean build artifacts"
	@echo "  make deps            - Install dependencies"
	@echo "  make fmt             - Format code"
	@echo "  make lint            - Run linter"
	@echo "  make docker-build    - Build Docker image"
	@echo "  make docker-run      - Run with Docker"
	@echo "  make docker-compose-up   - Start with Docker Compose"
	@echo "  make docker-compose-down - Stop Docker Compose"
	@echo "  make dev             - Start development mode with hot reload"
	@echo "  make help            - Show this help message"
