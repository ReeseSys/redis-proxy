# ==========================================
# Redis Proxy Makefile
# ==========================================

.PHONY: help build run test clean docker-build docker-push docker-run dev

# 项目配置
PROJECT_NAME := redis-proxy
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "v1.0.0")
BUILD_TIME := $(shell date -u '+%Y-%m-%d_%H:%M:%S')
GO_VERSION := $(shell go version | awk '{print $$3}')

# Docker 配置
DOCKER_IMAGE := $(PROJECT_NAME)
DOCKER_TAG := $(VERSION)
PLATFORMS := linux/amd64,linux/arm64,linux/arm/v7

# Go 编译参数
LDFLAGS := -ldflags "-X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME)"

# 颜色输出
BLUE := \033[0;34m
GREEN := \033[0;32m
YELLOW := \033[1;33m
RED := \033[0;31m
NC := \033[0m # No Color

# ==========================================
# 帮助信息
# ==========================================

help: ## 显示帮助信息
	@echo "$(BLUE)Redis Proxy - Makefile 命令$(NC)"
	@echo ""
	@echo "$(GREEN)可用命令:$(NC)"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  $(YELLOW)%-20s$(NC) %s\n", $$1, $$2}'
	@echo ""
	@echo "$(GREEN)Docker 命令:$(NC)"
	@grep -E '^docker-[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  $(YELLOW)%-20s$(NC) %s\n", $$1, $$2}'

# ==========================================
# 开发命令
# ==========================================

build: ## 编译项目
	@echo "$(BLUE)编译项目...$(NC)"
	go build $(LDFLAGS) -o $(PROJECT_NAME) .
	@echo "$(GREEN)✓ 编译完成: $(PROJECT_NAME)$(NC)"

run: ## 运行项目
	@echo "$(BLUE)运行项目...$(NC)"
	go run $(LDFLAGS) .

dev: ## 开发模式运行 (使用 .env 配置)
	@echo "$(BLUE)开发模式启动...$(NC)"
	@if [ ! -f .env ]; then \
		echo "$(YELLOW)⚠ 未找到 .env 文件，从 .env.example 复制...$(NC)"; \
		cp .env.example .env; \
	fi
	go run $(LDFLAGS) .

test: ## 运行测试
	@echo "$(BLUE)运行测试...$(NC)"
	go test -v -cover ./...

test-coverage: ## 生成测试覆盖率报告
	@echo "$(BLUE)生成测试覆盖率报告...$(NC)"
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "$(GREEN)✓ 覆盖率报告已生成: coverage.html$(NC)"

lint: ## 代码检查
	@echo "$(BLUE)运行代码检查...$(NC)"
	@if command -v golangci-lint > /dev/null; then \
		golangci-lint run ./...; \
	else \
		echo "$(YELLOW)⚠ golangci-lint 未安装，使用 go vet$(NC)"; \
		go vet ./...; \
	fi

fmt: ## 格式化代码
	@echo "$(BLUE)格式化代码...$(NC)"
	go fmt ./...
	@if command -v goimports > /dev/null; then \
		goimports -w .; \
	fi
	@echo "$(GREEN)✓ 代码格式化完成$(NC)"

clean: ## 清理构建文件
	@echo "$(BLUE)清理构建文件...$(NC)"
	rm -f $(PROJECT_NAME)
	rm -f coverage.out coverage.html
	rm -rf dist/
	@echo "$(GREEN)✓ 清理完成$(NC)"

deps: ## 下载依赖
	@echo "$(BLUE)下载依赖...$(NC)"
	go mod download
	go mod tidy
	@echo "$(GREEN)✓ 依赖下载完成$(NC)"

# ==========================================
# Docker 命令
# ==========================================

docker-build: ## 本地构建 Docker 镜像
	@echo "$(BLUE)构建 Docker 镜像...$(NC)"
	@if [ -f .env.docker.local ]; then \
		export $$(cat .env.docker.local | grep -v '^#' | xargs) && ./docker-build.sh; \
	elif [ -f .env.docker ]; then \
		export $$(cat .env.docker | grep -v '^#' | xargs) && ./docker-build.sh; \
	else \
		./docker-build.sh; \
	fi
	@echo "$(GREEN)✓ Docker 镜像构建完成$(NC)"

docker-build-push: ## 构建并推送到 Docker Hub
	@echo "$(BLUE)构建并推送 Docker 镜像到 Docker Hub...$(NC)"
	@if [ -f .env.docker.local ]; then \
		echo "$(BLUE)加载配置文件 .env.docker.local...$(NC)"; \
		export $$(cat .env.docker.local | grep -v '^#' | xargs) && ./docker-build.sh --push --version $(VERSION); \
	elif [ -f .env.docker ]; then \
		echo "$(YELLOW)⚠ 未找到 .env.docker.local，使用 .env.docker$(NC)"; \
		echo "$(YELLOW)⚠ 建议复制 .env.docker 为 .env.docker.local 并填入真实配置$(NC)"; \
		export $$(cat .env.docker | grep -v '^#' | xargs) && ./docker-build.sh --push --version $(VERSION); \
	else \
		echo "$(RED)✗ 未找到配置文件$(NC)"; \
		echo "$(YELLOW)请先创建配置文件:$(NC)"; \
		echo "  cp .env.docker .env.docker.local"; \
		echo "  vim .env.docker.local"; \
		exit 1; \
	fi
	@echo "$(GREEN)✓ Docker 镜像已推送到 Docker Hub$(NC)"

docker-run: ## 运行 Docker 容器
	@echo "$(BLUE)运行 Docker 容器...$(NC)"
	docker run -d \
		--name $(PROJECT_NAME) \
		-p 16379:16379 \
		-e REDIS_HOST=host.docker.internal \
		-e REDIS_PORT=6379 \
		-e REDIS_PASSWORD=password \
		-e REDIS_DB=0 \
		$(DOCKER_IMAGE):$(DOCKER_TAG)
	@echo "$(GREEN)✓ 容器已启动$(NC)"

docker-stop: ## 停止 Docker 容器
	@echo "$(BLUE)停止 Docker 容器...$(NC)"
	docker stop $(PROJECT_NAME) || true
	docker rm $(PROJECT_NAME) || true
	@echo "$(GREEN)✓ 容器已停止$(NC)"

docker-logs: ## 查看 Docker 容器日志
	docker logs -f $(PROJECT_NAME)

docker-shell: ## 进入 Docker 容器
	docker exec -it $(PROJECT_NAME) /bin/sh

docker-clean: ## 清理 Docker 镜像
	@echo "$(BLUE)清理 Docker 镜像...$(NC)"
	docker rmi $(DOCKER_IMAGE):$(DOCKER_TAG) || true
	@echo "$(GREEN)✓ Docker 镜像已清理$(NC)"

# ==========================================
# 发布命令
# ==========================================

release: clean test build ## 发布版本 (编译、测试、构建)
	@echo "$(GREEN)✓ 发布准备完成$(NC)"
	@echo "$(YELLOW)版本: $(VERSION)$(NC)"
	@echo "$(YELLOW)构建时间: $(BUILD_TIME)$(NC)"

release-docker: release docker-build-push ## 发布 Docker 镜像到 Docker Hub
	@echo "$(GREEN)✓ Docker 镜像已发布到 Docker Hub$(NC)"

# ==========================================
# 安装命令
# ==========================================

install: build ## 安装到系统
	@echo "$(BLUE)安装到系统...$(NC)"
	sudo cp $(PROJECT_NAME) /usr/local/bin/
	@echo "$(GREEN)✓ 安装完成: /usr/local/bin/$(PROJECT_NAME)$(NC)"

uninstall: ## 从系统卸载
	@echo "$(BLUE)从系统卸载...$(NC)"
	sudo rm -f /usr/local/bin/$(PROJECT_NAME)
	@echo "$(GREEN)✓ 卸载完成$(NC)"

# ==========================================
# 信息命令
# ==========================================

info: ## 显示项目信息
	@echo "$(BLUE)项目信息$(NC)"
	@echo "  项目名称: $(PROJECT_NAME)"
	@echo "  版本号: $(VERSION)"
	@echo "  构建时间: $(BUILD_TIME)"
	@echo "  Go 版本: $(GO_VERSION)"
	@echo "  Docker 镜像: $(DOCKER_IMAGE):$(DOCKER_TAG)"
	@echo "  支持平台: $(PLATFORMS)"

version: ## 显示版本号
	@echo $(VERSION)

# ==========================================
# 默认目标
# ==========================================

.DEFAULT_GOAL := help

