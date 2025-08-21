# Go Gin Auth API Makefile
# Author: Generated for go-gin-auth-api project
# Description: Complete Makefile for development, testing, and deployment

# Variables
BINARY_NAME=go-gin-auth-api
MAIN_PATH=./cmd/server/main.go
BUILD_DIR=./build
DOCKER_IMAGE=go-gin-auth-api
DOCKER_TAG=latest

# Environment variables (can be overridden)
DB_URL ?= root:root@tcp(localhost:3306)/auth_db?charset=utf8mb4&parseTime=True&loc=Local
JWT_SECRET ?= your-super-secret-jwt-key-change-in-production
SMTP_HOST ?= smtp.gmail.com
SMTP_PORT ?= 587
SMTP_USER ?= your-email@gmail.com
SMTP_PASS ?= your-app-password
APP_PORT ?= :8080

# Colors for output
RED=\033[0;31m
GREEN=\033[0;32m
YELLOW=\033[1;33m
BLUE=\033[0;34m
NC=\033[0m # No Color

.PHONY: help install clean build run dev test lint format security deps-check swagger db-setup db-migrate db-seed docker-build docker-run docker-stop

## Help
help: ## Show this help message
	@echo '${BLUE}Go Gin Auth API - Available commands:${NC}'
	@echo ''
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "${GREEN}%-20s${NC} %s\n", $$1, $$2}'

## Development Commands
install: ## Install dependencies
	@echo '${YELLOW}Installing Go dependencies...${NC}'
	go mod download
	go mod tidy
	@echo '${GREEN}Dependencies installed successfully!${NC}'

clean: ## Clean build artifacts and cache
	@echo '${YELLOW}Cleaning build artifacts...${NC}'
	go clean
	rm -rf $(BUILD_DIR)
	go clean -modcache
	@echo '${GREEN}Clean completed!${NC}'

build: ## Build the application
	@echo '${YELLOW}Building application...${NC}'
	mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PATH)
	@echo '${GREEN}Build completed: $(BUILD_DIR)/$(BINARY_NAME)${NC}'

run: ## Run the application with environment variables
	@echo '${YELLOW}Starting Go Gin Auth API server...${NC}'
	@export DB_URL="$(DB_URL)" && \
	export JWT_SECRET="$(JWT_SECRET)" && \
	export SMTP_HOST="$(SMTP_HOST)" && \
	export SMTP_PORT="$(SMTP_PORT)" && \
	export SMTP_USER="$(SMTP_USER)" && \
	export SMTP_PASS="$(SMTP_PASS)" && \
	export APP_PORT="$(APP_PORT)" && \
	go run $(MAIN_PATH)

dev: ## Run in development mode with hot reload (requires air)
	@echo '${YELLOW}Starting development server with hot reload...${NC}'
	@if command -v air > /dev/null; then \
		export DB_URL="$(DB_URL)" && \
		export JWT_SECRET="$(JWT_SECRET)" && \
		export SMTP_HOST="$(SMTP_HOST)" && \
		export SMTP_PORT="$(SMTP_PORT)" && \
		export SMTP_USER="$(SMTP_USER)" && \
		export SMTP_PASS="$(SMTP_PASS)" && \
		export APP_PORT="$(APP_PORT)" && \
		air; \
	else \
		echo '${RED}air not found. Installing...${NC}'; \
		go install github.com/cosmtrek/air@latest; \
		$(MAKE) dev; \
	fi

## Testing Commands
test: ## Run all tests
	@echo '${YELLOW}Running tests...${NC}'
	go test -v ./...
	@echo '${GREEN}Tests completed!${NC}'

test-coverage: ## Run tests with coverage report
	@echo '${YELLOW}Running tests with coverage...${NC}'
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo '${GREEN}Coverage report generated: coverage.html${NC}'

benchmark: ## Run benchmark tests
	@echo '${YELLOW}Running benchmark tests...${NC}'
	go test -bench=. -benchmem ./...

## Code Quality Commands
lint: ## Run linter (requires golangci-lint)
	@echo '${YELLOW}Running linter...${NC}'
	@if command -v golangci-lint > /dev/null; then \
		golangci-lint run; \
	else \
		echo '${RED}golangci-lint not found. Installing...${NC}'; \
		go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest; \
		golangci-lint run; \
	fi
	@echo '${GREEN}Linting completed!${NC}'

format: ## Format code using gofmt and goimports
	@echo '${YELLOW}Formatting code...${NC}'
	go fmt ./...
	@if command -v goimports > /dev/null; then \
		goimports -w .; \
	else \
		echo '${YELLOW}goimports not found. Installing...${NC}'; \
		go install golang.org/x/tools/cmd/goimports@latest; \
		goimports -w .; \
	fi
	@echo '${GREEN}Code formatted!${NC}'

security: ## Run security checks (requires gosec)
	@echo '${YELLOW}Running security checks...${NC}'
	@if command -v gosec > /dev/null; then \
		gosec ./...; \
	else \
		echo '${RED}gosec not found. Installing...${NC}'; \
		go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest; \
		gosec ./...; \
	fi
	@echo '${GREEN}Security check completed!${NC}'

deps-check: ## Check for outdated dependencies
	@echo '${YELLOW}Checking dependencies...${NC}'
	go list -u -m all
	@echo '${GREEN}Dependencies check completed!${NC}'

## Documentation Commands
swagger: ## Generate Swagger documentation (requires swag)
	@echo '${YELLOW}Generating Swagger documentation...${NC}'
	@if command -v swag > /dev/null; then \
		swag init -g $(MAIN_PATH) -o ./docs; \
	else \
		echo '${RED}swag not found. Installing...${NC}'; \
		go install github.com/swaggo/swag/cmd/swag@latest; \
		swag init -g $(MAIN_PATH) -o ./docs; \
	fi
	@echo '${GREEN}Swagger docs generated! Available at: http://localhost:8080/swagger/index.html${NC}'

## Database Commands
db-setup: ## Setup database (create database if not exists)
	@echo '${YELLOW}Setting up database...${NC}'
	@mysql -u root -proot -e "CREATE DATABASE IF NOT EXISTS auth_db;" || echo '${RED}Failed to create database. Make sure MySQL is running and credentials are correct.${NC}'
	@echo '${GREEN}Database setup completed!${NC}'

db-migrate: ## Run database migrations (auto-migrate via GORM)
	@echo '${YELLOW}Running database migrations...${NC}'
	@export DB_URL="$(DB_URL)" && \
	export JWT_SECRET="$(JWT_SECRET)" && \
	echo 'Migrations will run automatically when server starts. Use "make run" to trigger auto-migration.'
	@echo '${GREEN}Note: GORM AutoMigrate runs when the server starts.${NC}'

db-reset: ## Reset database (drop and recreate)
	@echo '${YELLOW}Resetting database...${NC}'
	@read -p "Are you sure you want to reset the database? This will DELETE ALL DATA! (y/N): " confirm && \
	if [ "$$confirm" = "y" ] || [ "$$confirm" = "Y" ]; then \
		mysql -u root -proot -e "DROP DATABASE IF EXISTS auth_db; CREATE DATABASE auth_db;" && \
		echo '${GREEN}Database reset completed!${NC}'; \
	else \
		echo '${YELLOW}Database reset cancelled.${NC}'; \
	fi

db-status: ## Check database connection and tables
	@echo '${YELLOW}Checking database status...${NC}'
	@mysql -u root -proot -D auth_db -e "SHOW TABLES;" 2>/dev/null || echo '${RED}Cannot connect to database or database is empty.${NC}'

## Docker Commands
docker-build: ## Build Docker image
	@echo '${YELLOW}Building Docker image...${NC}'
	docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) .
	@echo '${GREEN}Docker image built: $(DOCKER_IMAGE):$(DOCKER_TAG)${NC}'

docker-run: ## Run application in Docker container
	@echo '${YELLOW}Running Docker container...${NC}'
	docker run -d \
		--name $(BINARY_NAME) \
		-p 8080:8080 \
		-e DB_URL="$(DB_URL)" \
		-e JWT_SECRET="$(JWT_SECRET)" \
		-e SMTP_HOST="$(SMTP_HOST)" \
		-e SMTP_PORT="$(SMTP_PORT)" \
		-e SMTP_USER="$(SMTP_USER)" \
		-e SMTP_PASS="$(SMTP_PASS)" \
		-e APP_PORT="$(APP_PORT)" \
		$(DOCKER_IMAGE):$(DOCKER_TAG)
	@echo '${GREEN}Docker container started!${NC}'

docker-stop: ## Stop Docker container
	@echo '${YELLOW}Stopping Docker container...${NC}'
	docker stop $(BINARY_NAME) || true
	docker rm $(BINARY_NAME) || true
	@echo '${GREEN}Docker container stopped!${NC}'

docker-logs: ## Show Docker container logs
	docker logs -f $(BINARY_NAME)

## Production Commands
build-prod: ## Build for production (optimized)
	@echo '${YELLOW}Building for production...${NC}'
	mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -ldflags '-extldflags "-static"' -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PATH)
	@echo '${GREEN}Production build completed!${NC}'

deploy: build-prod ## Deploy to production (placeholder)
	@echo '${YELLOW}Deploying to production...${NC}'
	@echo '${BLUE}Add your deployment commands here${NC}'
	@echo '${GREEN}Deployment completed!${NC}'

## Utility Commands
check-env: ## Check environment variables
	@echo '${YELLOW}Checking environment variables...${NC}'
	@echo 'DB_URL: $(DB_URL)'
	@echo 'JWT_SECRET: $(JWT_SECRET)'
	@echo 'SMTP_HOST: $(SMTP_HOST)'
	@echo 'SMTP_PORT: $(SMTP_PORT)'
	@echo 'SMTP_USER: $(SMTP_USER)'
	@echo 'SMTP_PASS: $(SMTP_PASS)'
	@echo 'APP_PORT: $(APP_PORT)'

server-info: ## Show server information
	@echo '${BLUE}=== Go Gin Auth API Server Information ===${NC}'
	@echo 'Server URL: http://localhost:8080'
	@echo 'Swagger UI: http://localhost:8080/swagger/index.html'
	@echo 'API Base: http://localhost:8080/api/v1'
	@echo ''
	@echo '${GREEN}Available Endpoints:${NC}'
	@echo '- POST /api/v1/auth/register      - Register user'
	@echo '- POST /api/v1/auth/login         - Login user'
	@echo '- POST /api/v1/auth/refresh       - Refresh token'
	@echo '- POST /api/v1/auth/forgot-password - Forgot password'
	@echo '- POST /api/v1/auth/reset-password  - Reset password'
	@echo '- GET  /api/v1/users/profile      - Get profile (auth)'
	@echo '- PUT  /api/v1/users/profile      - Update profile (auth)'
	@echo '- PUT  /api/v1/users/change-password - Change password (auth)'
	@echo '- POST /api/v1/users/logout       - Logout (auth)'
	@echo '- GET  /api/v1/users/             - List users (admin)'
	@echo '- DELETE /api/v1/users/:id        - Delete user (admin)'

install-tools: ## Install development tools
	@echo '${YELLOW}Installing development tools...${NC}'
	go install github.com/cosmtrek/air@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install golang.org/x/tools/cmd/goimports@latest
	go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest
	go install github.com/swaggo/swag/cmd/swag@latest
	@echo '${GREEN}Development tools installed!${NC}'

full-setup: install install-tools db-setup swagger ## Complete setup for new developers
	@echo '${GREEN}=== Full setup completed! ===${NC}'
	@echo '${BLUE}You can now run: make run${NC}'

# Default target
all: clean install build test ## Clean, install, build and test

.DEFAULT_GOAL := help
