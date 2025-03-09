# GophKeeper Makefile

# Build variables
BINARY_NAME_SERVER=gophkeeper-server
BINARY_NAME_CLIENT=gophkeeper
BUILD_DIR=bin
VERSION?=dev
BUILD_TIME=$(shell date -u '+%Y-%m-%d_%H:%M:%S')
GIT_COMMIT=$(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")

# Go build flags
LDFLAGS=-ldflags "-X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME) -X main.GitCommit=$(GIT_COMMIT)"

# Default target
.PHONY: all
all: clean build

# Clean build directory
.PHONY: clean
clean:
	rm -rf $(BUILD_DIR)
	mkdir -p $(BUILD_DIR)

# Build server
.PHONY: build-server
build-server:
	go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME_SERVER) cmd/server/main.go

# Build client
.PHONY: build-client
build-client:
	go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME_CLIENT) cmd/client/main.go

# Build both server and client
.PHONY: build
build: build-server build-client

# Cross-platform builds
.PHONY: build-all
build-all: clean
	# Linux
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME_SERVER)-linux-amd64 cmd/server/main.go
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME_CLIENT)-linux-amd64 cmd/client/main.go
	
	# Windows
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME_SERVER)-windows-amd64.exe cmd/server/main.go
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME_CLIENT)-windows-amd64.exe cmd/client/main.go
	
	# macOS
	GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME_SERVER)-darwin-amd64 cmd/server/main.go
	GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME_CLIENT)-darwin-amd64 cmd/client/main.go
	
	# macOS ARM64
	GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME_SERVER)-darwin-arm64 cmd/server/main.go
	GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME_CLIENT)-darwin-arm64 cmd/client/main.go

# Run tests
.PHONY: test
test:
	go test -v -race -coverprofile=coverage.out ./...

# Run tests with coverage report
.PHONY: test-coverage
test-coverage: test
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run linter
.PHONY: lint
lint:
	golangci-lint run

# Format code
.PHONY: fmt
fmt:
	go fmt ./...

# Tidy dependencies
.PHONY: tidy
tidy:
	go mod tidy

# Run server in development mode
.PHONY: run-server
run-server:
	go run cmd/server/main.go

# Install dependencies
.PHONY: deps
deps:
	go mod download

# Generate documentation
.PHONY: docs
docs:
	godoc -http=:6060

# Database migrations
.PHONY: migrate-up
migrate-up:
	@echo "Running database migrations..."
	go run cmd/migrate/main.go up

.PHONY: migrate-down
migrate-down:
	@echo "Rolling back database migrations..."
	go run cmd/migrate/main.go down

# Docker targets
.PHONY: docker-build
docker-build:
	docker build -t gophkeeper-server -f docker/Dockerfile.server .
	docker build -t gophkeeper-client -f docker/Dockerfile.client .

.PHONY: docker-run
docker-run:
	docker-compose up -d

.PHONY: docker-stop
docker-stop:
	docker-compose down

# Help
.PHONY: help
help:
	@echo "Available targets:"
	@echo "  all          - Clean and build everything"
	@echo "  clean        - Clean build directory"
	@echo "  build        - Build server and client"
	@echo "  build-server - Build server only"
	@echo "  build-client - Build client only"
	@echo "  build-all    - Cross-platform builds"
	@echo "  test         - Run tests"
	@echo "  test-coverage- Run tests with coverage"
	@echo "  lint         - Run linter"
	@echo "  fmt          - Format code"
	@echo "  tidy         - Tidy dependencies"
	@echo "  run-server   - Run server in development"
	@echo "  deps         - Install dependencies"
	@echo "  docs         - Generate documentation"
	@echo "  migrate-up   - Run database migrations"
	@echo "  migrate-down - Rollback migrations"
	@echo "  docker-build - Build Docker images"
	@echo "  docker-run   - Run with Docker Compose"
	@echo "  docker-stop  - Stop Docker containers"
