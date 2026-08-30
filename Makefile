# ==========================================
# Redis Proxy Makefile
# ==========================================

.PHONY: help build run test clean docker-build docker-push docker-run dev

# Project Configuration
PROJECT_NAME := redis-proxy
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "v1.0.0")
BUILD_TIME := $(shell date -u '+%Y-%m-%d_%H:%M:%S')
GO_VERSION := $(shell go version | awk '{print $$3}')

# Docker Configuration
DOCKER_IMAGE := $(PROJECT_NAME)
DOCKER_TAG := $(VERSION)
PLATFORMS := linux/amd64,linux/arm64,linux/arm/v7

# Go Build Flags
LDFLAGS := -ldflags "-X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME)"

# Color Output
BLUE := \033[0;34m
GREEN := \033[0;32m
YELLOW := \033[1;33m
RED := \033[0;31m
NC := \033[0m # No Color

# ==========================================
# Help Information
# ==========================================

help: ## Show help message
	@echo "$(BLUE)Redis Proxy - Makefile Commands$(NC)"
	@echo ""
	@echo "$(GREEN)Available commands:$(NC)"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  $(YELLOW)%-20s$(NC) %s\n", $$1, $$2}'
	@echo ""
	@echo "$(GREEN)Docker commands:$(NC)"
	@grep -E '^docker-[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  $(YELLOW)%-20s$(NC) %s\n", $$1, $$2}'

# ==========================================
# Development Commands
# ==========================================

build: ## Build project
	@echo "$(BLUE)Building project...$(NC)"
	go build $(LDFLAGS) -o $(PROJECT_NAME) .
	@echo "$(GREEN)✓ Build complete: $(PROJECT_NAME)$(NC)"

run: ## Run project
	@echo "$(BLUE)Running project...$(NC)"
	go run $(LDFLAGS) .

dev: ## Run in development mode (using .env config)
	@echo "$(BLUE)Starting in development mode...$(NC)"
	@if [ ! -f .env ]; then \
		echo "$(YELLOW)⚠ .env file not found, copying from .env.example...$(NC)"; \
		cp .env.example .env; \
	fi
	go run $(LDFLAGS) .

test: ## Run tests
	@echo "$(BLUE)Running tests...$(NC)"
	go test -v -cover ./...

test-coverage: ## Generate test coverage report
	@echo "$(BLUE)Generating test coverage report...$(NC)"
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "$(GREEN)✓ Coverage report generated: coverage.html$(NC)"

lint: ## Code linting
	@echo "$(BLUE)Running code linting...$(NC)"
	@if command -v golangci-lint > /dev/null; then \
		golangci-lint run ./...; \
	else \
		echo "$(YELLOW)⚠ golangci-lint not installed, falling back to go vet$(NC)"; \
		go vet ./...; \
	fi

fmt: ## Format code
	@echo "$(BLUE)Formatting code...$(NC)"
	go fmt ./...
	@if command -v goimports > /dev/null; then \
		goimports -w .; \
	fi
	@echo "$(GREEN)✓ Code formatting complete$(NC)"

clean: ## Clean build artifacts
	@echo "$(BLUE)Cleaning build artifacts...$(NC)"
	rm -f $(PROJECT_NAME)
	rm -f coverage.out coverage.html
	rm -rf dist/
	@echo "$(GREEN)✓ Clean complete$(NC)"

deps: ## Download dependencies
	@echo "$(BLUE)Downloading dependencies...$(NC)"
	go mod download
	go mod tidy
	@echo "$(GREEN)✓ Dependency download complete$(NC)"

# ==========================================
# Docker Commands
# ==========================================

docker-build: ## Build Docker image locally
	@echo "$(BLUE)Building Docker image...$(NC)"
	@if [ -f .env.docker.local ]; then \
		export $$(cat .env.docker.local | grep -v '^#' | xargs) && ./docker-build.sh; \
	elif [ -f .env.docker ]; then \
		export $$(cat .env.docker | grep -v '^#' | xargs) && ./docker-build.sh; \
	else \
		./docker-build.sh; \
	fi
	@echo "$(GREEN)✓ Docker image build complete$(NC)"

docker-build-push: ## Build and push Docker image to Docker Hub
	@echo "$(BLUE)Building and pushing Docker image to Docker Hub...$(NC)"
	@if [ -f .env.docker.local ]; then \
		echo "$(BLUE)Loading configuration file .env.docker.local...$(NC)"; \
		export $$(cat .env.docker.local | grep -v '^#' | xargs) && ./docker-build.sh --push --version $(VERSION); \
	elif [ -f .env.docker ]; then \
		echo "$(YELLOW)⚠ .env.docker.local not found, using .env.docker$(NC)"; \
		echo "$(YELLOW)⚠ Recommendation: copy .env.docker to .env.docker.local and fill in real values$(NC)"; \
		export $$(cat .env.docker | grep -v '^#' | xargs) && ./docker-build.sh --push --version $(VERSION); \
	else \
		echo "$(RED)✗ Configuration file not found$(NC)"; \
		echo "$(YELLOW)Please create a configuration file first:$(NC)"; \
		echo "  cp .env.docker .env.docker.local"; \
		echo "  vim .env.docker.local"; \
		exit 1; \
	fi
	@echo "$(GREEN)✓ Docker image pushed to Docker Hub$(NC)"

docker-run: ## Run Docker container
	@echo "$(BLUE)Running Docker container...$(NC)"
	docker run -d \
		--name $(PROJECT_NAME) \
		-p 16379:16379 \
		-e REDIS_HOST=host.docker.internal \
		-e REDIS_PORT=6379 \
		-e REDIS_PASSWORD=password \
		-e REDIS_DB=0 \
		$(DOCKER_IMAGE):$(DOCKER_TAG)
	@echo "$(GREEN)✓ Container started$(NC)"

docker-stop: ## Stop Docker container
	@echo "$(BLUE)Stopping Docker container...$(NC)"
	docker stop $(PROJECT_NAME) || true
	docker rm $(PROJECT_NAME) || true
	@echo "$(GREEN)✓ Container stopped$(NC)"

docker-logs: ## View Docker container logs
	docker logs -f $(PROJECT_NAME)

docker-shell: ## Enter Docker container shell
	docker exec -it $(PROJECT_NAME) /bin/sh

docker-clean: ## Clean Docker images
	@echo "$(BLUE)Cleaning Docker images...$(NC)"
	docker rmi $(DOCKER_IMAGE):$(DOCKER_TAG) || true
	@echo "$(GREEN)✓ Docker images cleaned$(NC)"

# ==========================================
# Release Commands
# ==========================================

release: clean test build ## Prepare release (clean, test, build)
	@echo "$(GREEN)✓ Release preparation complete$(NC)"
	@echo "$(YELLOW)Version: $(VERSION)$(NC)"
	@echo "$(YELLOW)Build Time: $(BUILD_TIME)$(NC)"

release-docker: release docker-build-push ## Release Docker image to Docker Hub
	@echo "$(GREEN)✓ Docker image released to Docker Hub$(NC)"

# ==========================================
# Installation Commands
# ==========================================

install: build ## Install to system
	@echo "$(BLUE)Installing to system...$(NC)"
	sudo cp $(PROJECT_NAME) /usr/local/bin/
	@echo "$(GREEN)✓ Installation complete: /usr/local/bin/$(PROJECT_NAME)$(NC)"

uninstall: ## Uninstall from system
	@echo "$(BLUE)Uninstalling from system...$(NC)"
	sudo rm -f /usr/local/bin/$(PROJECT_NAME)
	@echo "$(GREEN)✓ Uninstall complete$(NC)"

# ==========================================
# Info Commands
# ==========================================

info: ## Display project info
	@echo "$(BLUE)Project Information$(NC)"
	@echo "  Project Name: $(PROJECT_NAME)"
	@echo "  Version: $(VERSION)"
	@echo "  Build Time: $(BUILD_TIME)"
	@echo "  Go Version: $(GO_VERSION)"
	@echo "  Docker Image: $(DOCKER_IMAGE):$(DOCKER_TAG)"
	@echo "  Supported Platforms: $(PLATFORMS)"

version: ## Display version
	@echo $(VERSION)

# ==========================================
# Default Target
# ==========================================

.DEFAULT_GOAL := help

