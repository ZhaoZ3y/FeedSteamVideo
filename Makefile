# Makefile for FeedStream Video Project

.PHONY: help build run clean test lint fmt gen-proto migrate docker-build docker-run docker-compose

# 变量定义
SERVICES := user-service video-service feed-service comment-service interaction-service search-service notification-service
DOCKER_REGISTRY := feedvideo
VERSION := latest
CONFIG_FILE := configs/config.yaml

help:
	@echo "FeedStream Video - Available commands:"
	@echo "  make gen-proto          - Generate gRPC code from Proto files"
	@echo "  make build              - Build all services"
	@echo "  make build-service      - Build specific service (e.g., make build-service SERVICE=user-service)"
	@echo "  make run-user-service   - Run user service"
	@echo "  make run-video-service  - Run video service"
	@echo "  make run-feed-service   - Run feed service"
	@echo "  make test               - Run tests"
	@echo "  make lint               - Run linter"
	@echo "  make fmt                - Format code"
	@echo "  make clean              - Clean build artifacts"
	@echo "  make docker-build       - Build all Docker images"
	@echo "  make docker-compose     - Start services with Docker Compose"
	@echo "  make migrate            - Run database migrations"

# 生成 Proto 代码
gen-proto:
	@echo "Generating gRPC code from Proto files..."
	@protoc --go_out=. --go-grpc_out=. proto/*.proto
	@echo "Proto code generated successfully"

# 编译所有服务
build: $(addprefix build-,$(SERVICES))

build-%:
	@echo "Building $*..."
	@go build -o bin/$* ./cmd/$*
	@echo "$* built successfully"

# 运行服务
run-%:
	@echo "Running $*..."
	@./bin/$* -config $(CONFIG_FILE)

# 测试
test:
	@echo "Running tests..."
	@go test -v -race -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out

# 代码检查
lint:
	@echo "Running linter..."
	@go vet ./...
	@which golangci-lint > /dev/null || go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@golangci-lint run ./...

# 代码格式化
fmt:
	@echo "Formatting code..."
	@go fmt ./...
	@gofmt -s -w .

# 清理构建文件
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf bin/
	@go clean
	@echo "Cleaned successfully"

# Docker 构建
docker-build: $(addprefix docker-build-,$(SERVICES))

docker-build-%:
	@echo "Building Docker image for $*..."
	@docker build -f deployments/docker/Dockerfile.$* -t $(DOCKER_REGISTRY)/$*:$(VERSION) .

# Docker Compose
docker-compose:
	@echo "Starting services with Docker Compose..."
	@docker-compose -f deployments/docker-compose.yml up -d

docker-compose-down:
	@echo "Stopping services..."
	@docker-compose -f deployments/docker-compose.yml down

# 数据库迁移（需要实现 migration 工具）
migrate:
	@echo "Running database migrations..."
	@go run ./cmd/migration/main.go

# 依赖下载
deps:
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy

# 开发环境
dev: gen-proto build

# 生产构建
prod: clean fmt lint test build docker-build

.DEFAULT_GOAL := help
