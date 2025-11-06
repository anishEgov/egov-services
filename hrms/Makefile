.PHONY: help build run test clean docker migrate swagger deps fmt lint

# Variables
APP_NAME := egov-hrms
DOCKER_IMAGE := $(APP_NAME):latest
GO_FILES := $(shell find . -name '*.go' -type f)

help: ## Display this help screen
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

build: ## Build the application
	@echo "🔨 Building $(APP_NAME)..."
	@go build -o bin/$(APP_NAME) ./cmd/server

run: ## Run the application
	@echo "🚀 Running $(APP_NAME)..."
	@go run ./cmd/server/main.go

test: ## Run tests
	@echo "🧪 Running tests..."
	@go test -v -cover ./...

test-coverage: ## Run tests with coverage
	@echo "📊 Running tests with coverage..."
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "✅ Coverage report generated: coverage.html"

clean: ## Clean build artifacts
	@echo "🧹 Cleaning..."
	@rm -rf bin/
	@rm -f coverage.out coverage.html

deps: ## Download dependencies
	@echo "📦 Downloading dependencies..."
	@go mod download
	@go mod tidy

fmt: ## Format code
	@echo "✨ Formatting code..."
	@go fmt ./...
	@gofmt -s -w .

lint: ## Lint code
	@echo "🔍 Linting code..."
	@golangci-lint run || echo "Note: golangci-lint not installed. Run: curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(go env GOPATH)/bin"

docker-build: ## Build Docker image
	@echo "🐳 Building Docker image..."
	@docker build -f pkg/Dockerfile -t $(DOCKER_IMAGE) .

docker-run: ## Run Docker container
	@echo "🐳 Running Docker container..."
	@docker-compose up -d

docker-stop: ## Stop Docker containers
	@echo "🛑 Stopping Docker containers..."
	@docker-compose down

docker-logs: ## View Docker logs
	@docker-compose logs -f egov-hrms

migrate: ## Run database migrations
	@echo "🗄️  Running database migrations..."
	@chmod +x db/migrate.sh
	@./db/migrate.sh

swagger: ## Generate Swagger documentation
	@echo "📚 Generating Swagger documentation..."
	@swag init -g cmd/server/main.go -o docs || echo "Note: swag not installed. Run: go install github.com/swaggo/swag/cmd/swag@latest"

dev: ## Run in development mode
	@echo "🔧 Running in development mode..."
	@docker-compose up -d postgres kafka zookeeper
	@sleep 5
	@make migrate
	@make run

all: clean deps build test ## Build and test

.DEFAULT_GOAL := help
