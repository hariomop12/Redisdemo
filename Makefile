.PHONY: help build run test clean dev docker-build docker-run migrate fmt lint test-connections

# Default target when running just 'make'
help: ## 📚 Show this help message
	@echo '🚀 Available commands:'
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: ## 🔨 Build the application
	@echo '🔨 Building application...'
	@go build -o bin/server ./cmd/server/main.go
	@echo '✅ Build complete!'

run: build ## ▶️ Run the application
	@echo '▶️ Running application...'
	@./bin/server

dev: ## 🔄 Run the application with hot reload (requires air)
	@echo '🔄 Starting development server with hot reload...'
	@if command -v air > /dev/null; then \
		air; \
	else \
		echo '❌ air is not installed. Install it with: go install github.com/cosmtrek/air@latest'; \
		exit 1; \
	fi

test: ## 🧪 Run tests
	@echo '🧪 Running tests...'
	@go test -v ./...

clean: ## 🧹 Clean build artifacts
	@echo '🧹 Cleaning build artifacts...'
	@rm -rf bin/
	@echo '✅ Cleaned!'

docker-build: ## 🐳 Build Docker image
	@echo '🐳 Building Docker image...'
	@docker build -t redis-app:latest -f docker/Dockerfile .
	@echo '✅ Docker image built!'

docker-run: ## 🐋 Run Docker container
	@echo '🐋 Running Docker container...'
	@docker run -p 8080:8080 --env-file .env redis-app:latest

migrate: ## 📊 Run database migrations
	@echo '📊 Running database migrations...'
	@if command -v dbmate > /dev/null; then \
		dbmate up; \
	else \
		echo '❌ dbmate is not installed. Install it with: go install github.com/amacneil/dbmate@latest'; \
		exit 1; \
	fi

fmt: ## 🧼 Format code
	@echo '🧼 Formatting code...'
	@go fmt ./...
	@echo '✅ Formatting complete!'

lint: ## 🔍 Lint code
	@echo '🔍 Linting code...'
	@if command -v golangci-lint > /dev/null; then \
		golangci-lint run; \
	else \
		echo '❌ golangci-lint is not installed. Install it from https://golangci-lint.run/usage/install/'; \
		exit 1; \
	fi

test-connections: ## 🔌 Test database connections
	@echo '🔌 Testing database connections...'
	@./scripts/test_connections.sh
