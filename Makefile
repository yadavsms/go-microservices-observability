# Go Microservices Observability - Makefile
# This Makefile provides common development tasks

.PHONY: help deps build test lint clean docker-build docker-up docker-down logs setup-hooks

# Default target
help: ## Show this help message
	@echo "Go Microservices Observability - Available Commands:"
	@echo ""
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z_-]+:.*?##/ { printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2 }' $(MAKEFILE_LIST)
	@echo ""

# Variables
SERVICES := api-gateway auth-service order-service payment-service
GO_VERSION := 1.25
DOCKER_COMPOSE := docker-compose
GOLANGCI_LINT := golangci-lint

# Development Setup
deps: ## Install Go dependencies for all services
	@echo "Installing dependencies for all services..."
	@for service in $(SERVICES); do \
		echo "Installing deps for $$service..."; \
		cd $$service && go mod download && go mod tidy && cd ..; \
	done
	@cd shared && go mod download && go mod tidy && cd ..
	@echo "✅ Dependencies installed successfully"

setup-hooks: ## Setup git pre-commit hooks
	@echo "Setting up git hooks..."
	@cp scripts/pre-commit .git/hooks/pre-commit
	@chmod +x .git/hooks/pre-commit
	@echo "✅ Git hooks setup complete"

# Build Commands
build: ## Build all services
	@echo "Building all services..."
	@for service in $(SERVICES); do \
		echo "Building $$service..."; \
		cd $$service && go build -o bin/$$service . && cd ..; \
	done
	@echo "✅ All services built successfully"

build-service: ## Build specific service (usage: make build-service SERVICE=auth-service)
	@if [ -z "$(SERVICE)" ]; then \
		echo "❌ Please specify SERVICE (e.g., make build-service SERVICE=auth-service)"; \
		exit 1; \
	fi
	@echo "Building $(SERVICE)..."
	@cd $(SERVICE) && go build -o bin/$(SERVICE) .
	@echo "✅ $(SERVICE) built successfully"

# Testing
test: ## Run tests for all services
	@echo "Running tests for all services..."
	@for service in $(SERVICES); do \
		echo "Testing $$service..."; \
		cd $$service && go test -v -race ./... && cd ..; \
	done
	@cd shared && go test -v -race ./... && cd ..
	@echo "✅ All tests passed"

test-service: ## Run tests for specific service (usage: make test-service SERVICE=auth-service)
	@if [ -z "$(SERVICE)" ]; then \
		echo "❌ Please specify SERVICE (e.g., make test-service SERVICE=auth-service)"; \
		exit 1; \
	fi
	@echo "Testing $(SERVICE)..."
	@cd $(SERVICE) && go test -v -race ./...
	@echo "✅ $(SERVICE) tests passed"

test-coverage: ## Run tests with coverage for all services
	@echo "Running tests with coverage..."
	@for service in $(SERVICES); do \
		echo "Testing $$service with coverage..."; \
		cd $$service && go test -v -race -coverprofile=coverage.out ./... && \
		go tool cover -html=coverage.out -o coverage.html && cd ..; \
	done
	@echo "✅ Coverage reports generated (coverage.html in each service directory)"

test-integration: ## Run integration tests
	@echo "Running integration tests..."
	@cd tests && go test -v -tags=integration ./...
	@echo "✅ Integration tests passed"

benchmark: ## Run benchmark tests
	@echo "Running benchmark tests..."
	@for service in $(SERVICES); do \
		echo "Benchmarking $$service..."; \
		cd $$service && go test -bench=. -benchmem ./... && cd ..; \
	done

# Code Quality
lint: ## Run linter for all services
	@echo "Running linter for all services..."
	@for service in $(SERVICES); do \
		echo "Linting $$service..."; \
		cd $$service && $(GOLANGCI_LINT) run && cd ..; \
	done
	@cd shared && $(GOLANGCI_LINT) run && cd ..
	@echo "✅ Linting completed"

lint-fix: ## Run linter with auto-fix for all services
	@echo "Running linter with auto-fix..."
	@for service in $(SERVICES); do \
		echo "Linting and fixing $$service..."; \
		cd $$service && $(GOLANGCI_LINT) run --fix && cd ..; \
	done
	@cd shared && $(GOLANGCI_LINT) run --fix && cd ..
	@echo "✅ Linting and fixing completed"

format: ## Format code for all services
	@echo "Formatting code..."
	@for service in $(SERVICES); do \
		echo "Formatting $$service..."; \
		cd $$service && gofmt -w . && goimports -w . && cd ..; \
	done
	@cd shared && gofmt -w . && goimports -w . && cd ..
	@echo "✅ Code formatting completed"

security-scan: ## Run security scan using gosec
	@echo "Running security scan..."
	@for service in $(SERVICES); do \
		echo "Scanning $$service..."; \
		cd $$service && gosec ./... && cd ..; \
	done
	@echo "✅ Security scan completed"

# Docker Commands
docker-build: ## Build Docker images for all services
	@echo "Building Docker images..."
	@$(DOCKER_COMPOSE) build
	@echo "✅ Docker images built successfully"

docker-build-service: ## Build Docker image for specific service (usage: make docker-build-service SERVICE=auth-service)
	@if [ -z "$(SERVICE)" ]; then \
		echo "❌ Please specify SERVICE (e.g., make docker-build-service SERVICE=auth-service)"; \
		exit 1; \
	fi
	@echo "Building Docker image for $(SERVICE)..."
	@$(DOCKER_COMPOSE) build $(SERVICE)
	@echo "✅ $(SERVICE) Docker image built successfully"

docker-up: ## Start all services with Docker Compose
	@echo "Starting all services..."
	@$(DOCKER_COMPOSE) up -d
	@echo "✅ All services started"
	@echo "🌐 API Gateway: http://localhost:8080"
	@echo "🔍 Jaeger UI: http://localhost:16686"
	@echo "📊 Grafana: http://localhost:3000"
	@echo "📈 Prometheus: http://localhost:9090"

docker-up-build: ## Build and start all services
	@echo "Building and starting all services..."
	@$(DOCKER_COMPOSE) up --build -d
	@echo "✅ All services built and started"

docker-down: ## Stop all services
	@echo "Stopping all services..."
	@$(DOCKER_COMPOSE) down
	@echo "✅ All services stopped"

docker-down-volumes: ## Stop all services and remove volumes
	@echo "Stopping all services and removing volumes..."
	@$(DOCKER_COMPOSE) down -v
	@echo "✅ All services stopped and volumes removed"

docker-restart: ## Restart all services
	@echo "Restarting all services..."
	@$(DOCKER_COMPOSE) restart
	@echo "✅ All services restarted"

docker-restart-service: ## Restart specific service (usage: make docker-restart-service SERVICE=auth-service)
	@if [ -z "$(SERVICE)" ]; then \
		echo "❌ Please specify SERVICE (e.g., make docker-restart-service SERVICE=auth-service)"; \
		exit 1; \
	fi
	@echo "Restarting $(SERVICE)..."
	@$(DOCKER_COMPOSE) restart $(SERVICE)
	@echo "✅ $(SERVICE) restarted"

# Logging and Monitoring
logs: ## Show logs for all services
	@$(DOCKER_COMPOSE) logs -f

logs-service: ## Show logs for specific service (usage: make logs-service SERVICE=auth-service)
	@if [ -z "$(SERVICE)" ]; then \
		echo "❌ Please specify SERVICE (e.g., make logs-service SERVICE=auth-service)"; \
		exit 1; \
	fi
	@$(DOCKER_COMPOSE) logs -f $(SERVICE)

status: ## Show status of all services
	@$(DOCKER_COMPOSE) ps

health-check: ## Check health of all services
	@echo "Checking service health..."
	@curl -f http://localhost:8080/health || echo "❌ API Gateway unhealthy"
	@curl -f http://localhost:8081/health || echo "❌ Auth Service unhealthy"
	@curl -f http://localhost:8082/health || echo "❌ Order Service unhealthy"
	@curl -f http://localhost:8083/health || echo "❌ Payment Service unhealthy"
	@echo "✅ Health check completed"

# Development
dev: ## Start development environment with hot reloading
	@echo "Starting development environment..."
	@$(DOCKER_COMPOSE) up -d jaeger prometheus grafana loki promtail
	@echo "Infrastructure services started. Starting application services with hot reload..."
	@make dev-services

dev-services: ## Start all services with hot reloading (requires air)
	@echo "Starting services with hot reloading..."
	@for service in $(SERVICES); do \
		echo "Starting $$service with hot reload..."; \
		cd $$service && air & cd ..; \
	done
	@echo "✅ All services started with hot reloading"

dev-service: ## Start specific service with hot reloading (usage: make dev-service SERVICE=auth-service)
	@if [ -z "$(SERVICE)" ]; then \
		echo "❌ Please specify SERVICE (e.g., make dev-service SERVICE=auth-service)"; \
		exit 1; \
	fi
	@echo "Starting $(SERVICE) with hot reloading..."
	@cd $(SERVICE) && air

# Database
db-migrate: ## Run database migrations
	@echo "Running database migrations..."
	@for service in $(SERVICES); do \
		if [ -d "$$service/migrations" ]; then \
			echo "Running migrations for $$service..."; \
			cd $$service && migrate -path migrations -database "$(DATABASE_URL)" up && cd ..; \
		fi; \
	done
	@echo "✅ Database migrations completed"

db-rollback: ## Rollback database migrations
	@echo "Rolling back database migrations..."
	@for service in $(SERVICES); do \
		if [ -d "$$service/migrations" ]; then \
			echo "Rolling back migrations for $$service..."; \
			cd $$service && migrate -path migrations -database "$(DATABASE_URL)" down 1 && cd ..; \
		fi; \
	done
	@echo "✅ Database rollback completed"

# Load Testing
load-test: ## Run load tests
	@echo "Running load tests..."
	@if [ -f "scripts/load-test.sh" ]; then \
		./scripts/load-test.sh; \
	else \
		echo "❌ Load test script not found"; \
	fi

# API Testing
api-test: ## Run API tests
	@echo "Running API tests..."
	@if [ -f "scripts/api-test.sh" ]; then \
		./scripts/api-test.sh; \
	else \
		echo "❌ API test script not found"; \
	fi

# Documentation
docs-serve: ## Serve documentation locally
	@echo "Starting documentation server..."
	@if command -v mkdocs >/dev/null 2>&1; then \
		mkdocs serve; \
	else \
		echo "❌ mkdocs not installed. Install with: pip install mkdocs"; \
	fi

docs-build: ## Build documentation
	@echo "Building documentation..."
	@if command -v mkdocs >/dev/null 2>&1; then \
		mkdocs build; \
	else \
		echo "❌ mkdocs not installed. Install with: pip install mkdocs"; \
	fi

# Cleanup
clean: ## Clean build artifacts and temporary files
	@echo "Cleaning build artifacts..."
	@for service in $(SERVICES); do \
		echo "Cleaning $$service..."; \
		cd $$service && rm -rf bin/ coverage.out coverage.html && cd ..; \
	done
	@rm -rf dist/ tmp/
	@echo "✅ Cleanup completed"

clean-docker: ## Remove Docker images and containers
	@echo "Cleaning Docker resources..."
	@$(DOCKER_COMPOSE) down --rmi all --volumes --remove-orphans
	@docker system prune -f
	@echo "✅ Docker cleanup completed"

# Release
release-build: ## Build release binaries for all platforms
	@echo "Building release binaries..."
	@mkdir -p dist
	@for service in $(SERVICES); do \
		echo "Building release binaries for $$service..."; \
		cd $$service && \
		GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o ../dist/$$service-linux-amd64 . && \
		GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o ../dist/$$service-darwin-amd64 . && \
		GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o ../dist/$$service-windows-amd64.exe . && \
		cd ..; \
	done
	@echo "✅ Release binaries built in dist/ directory"

# Utilities
install-tools: ## Install development tools
	@echo "Installing development tools..."
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@go install github.com/cosmtrek/air@latest
	@go install github.com/vektra/mockery/v2@latest
	@go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest
	@go install github.com/golang-migrate/migrate/v4/cmd/migrate@latest
	@echo "✅ Development tools installed"

version: ## Show version information
	@echo "Go Microservices Observability Platform"
	@echo "========================================"
	@echo "Go version: $(shell go version)"
	@echo "Docker version: $(shell docker --version)"
	@echo "Docker Compose version: $(shell docker-compose --version)"
	@echo "Services: $(SERVICES)"

# Quick commands for common workflows
quick-start: deps docker-up ## Quick start: install deps and start services
	@echo "🚀 Quick start completed!"
	@echo "🌐 API Gateway: http://localhost:8080"
	@echo "🔍 Jaeger UI: http://localhost:16686"
	@echo "📊 Grafana: http://localhost:3000"

full-test: lint test test-integration ## Run all tests and quality checks
	@echo "✅ All tests and quality checks passed!"

ci: deps lint test test-coverage ## CI pipeline: deps, lint, test, coverage
	@echo "✅ CI pipeline completed successfully!"

# Environment-specific commands
prod-build: ## Build production Docker images
	@echo "Building production Docker images..."
	@$(DOCKER_COMPOSE) -f docker-compose.prod.yml build
	@echo "✅ Production images built"

staging-deploy: ## Deploy to staging environment
	@echo "Deploying to staging..."
	@$(DOCKER_COMPOSE) -f docker-compose.staging.yml up -d
	@echo "✅ Deployed to staging"
