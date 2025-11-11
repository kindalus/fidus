# Fidus - Bank Transfer Validation System
# Go Makefile

# Variables
BINARY_NAME=fidus
GO=go
GOFLAGS=-v
LDFLAGS=-ldflags "-s -w"

# Docker variables
DOCKER_USERNAME=zafircoao
DOCKER_IMAGE=fidus
APP_VERSION=$(shell git describe --tags --abbrev=0 2>/dev/null || echo "latest")
APP_PORT=8080
DOCKER_FULL_IMAGE=$(DOCKER_USERNAME)/$(DOCKER_IMAGE)
DOCKER_TAG=latest

# Default target
.PHONY: all
all: build

# Build the binary
.PHONY: build
build:
	@echo "Building $(BINARY_NAME)..."
	$(GO) build $(GOFLAGS) -o $(BINARY_NAME) .
	@echo "Build complete: ./$(BINARY_NAME)"

# Build with optimizations (smaller binary)
.PHONY: build-release
build-release:
	@echo "Building optimized release binary..."
	$(GO) build $(LDFLAGS) -o $(BINARY_NAME) .
	@echo "Release build complete: ./$(BINARY_NAME)"

# Run tests
.PHONY: test
test:
	@echo "Running tests..."
	$(GO) test -v ./...

# Run tests with coverage
.PHONY: test-coverage
test-coverage:
	@echo "Running tests with coverage..."
	$(GO) test -v -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

# Run the CLI
.PHONY: run
run:
	@if [ -z "$(PDF)" ]; then \
		echo "Usage: make run PDF=<path_to_pdf>"; \
		exit 1; \
	fi
	./$(BINARY_NAME) $(PDF)

# Run the HTTP server
.PHONY: server
server: build
	@echo "Starting HTTP server on port $(PORT)..."
	./$(BINARY_NAME) --server --port $(or $(PORT),8080)

# Clean build artifacts
.PHONY: clean
clean:
	@echo "Cleaning build artifacts..."
	rm -f $(BINARY_NAME)
	rm -f coverage.out coverage.html
	rm -f telemetry.log
	@echo "Clean complete"

# Format code
.PHONY: fmt
fmt:
	@echo "Formatting code..."
	$(GO) fmt ./...

# Run linter
.PHONY: lint
lint:
	@echo "Running linter..."
	@which golangci-lint > /dev/null || (echo "golangci-lint not installed. Run: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest" && exit 1)
	golangci-lint run ./...

# Vet code
.PHONY: vet
vet:
	@echo "Running go vet..."
	$(GO) vet ./...

# Download dependencies
.PHONY: deps
deps:
	@echo "Downloading dependencies..."
	$(GO) mod download
	$(GO) mod tidy

# Cross-compilation targets
.PHONY: build-linux
build-linux:
	@echo "Building for Linux (amd64)..."
	GOOS=linux GOARCH=amd64 $(GO) build $(LDFLAGS) -o $(BINARY_NAME)-linux-amd64 .

.PHONY: build-windows
build-windows:
	@echo "Building for Windows (amd64)..."
	GOOS=windows GOARCH=amd64 $(GO) build $(LDFLAGS) -o $(BINARY_NAME)-windows-amd64.exe .

.PHONY: build-macos
build-macos:
	@echo "Building for macOS (Intel)..."
	GOOS=darwin GOARCH=amd64 $(GO) build $(LDFLAGS) -o $(BINARY_NAME)-darwin-amd64 .
	@echo "Building for macOS (Apple Silicon)..."
	GOOS=darwin GOARCH=arm64 $(GO) build $(LDFLAGS) -o $(BINARY_NAME)-darwin-arm64 .

.PHONY: build-all
build-all: build-linux build-windows build-macos
	@echo "All platform builds complete"

# Docker targets
# Build Docker image for local testing
.PHONY: docker-build
docker-build:
	@echo "Building Docker image for local testing..."
	docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) .
	@echo "✓ Built: $(DOCKER_IMAGE):$(DOCKER_TAG)"

# Build Docker image for production (with version tags)
.PHONY: docker-build-prod
docker-build-prod:
	@echo "Building production Docker image..."
	@echo "⚠️  Note: Ensure you are logged in to Docker Hub (docker login)"
	docker build \
		--build-arg VERSION=$(APP_VERSION) \
		-t $(DOCKER_FULL_IMAGE):$(APP_VERSION) \
		-t $(DOCKER_FULL_IMAGE):latest \
		.
	@echo "✓ Built: $(DOCKER_FULL_IMAGE):$(APP_VERSION)"
	@echo "✓ Built: $(DOCKER_FULL_IMAGE):latest"

# Push Docker image to registry
.PHONY: docker-push
docker-push:
	@echo "Pushing Docker images to registry..."
	@echo "⚠️  Note: This will fail if you are not logged in to Docker Hub"
	docker push $(DOCKER_FULL_IMAGE):$(APP_VERSION)
	docker push $(DOCKER_FULL_IMAGE):latest
	@echo "✓ Pushed: $(DOCKER_FULL_IMAGE):$(APP_VERSION)"
	@echo "✓ Pushed: $(DOCKER_FULL_IMAGE):latest"

# Build and push Docker image (complete release)
.PHONY: docker-release
docker-release: docker-build-prod docker-push
	@echo "✓ Docker release complete!"
	@echo "  Image: $(DOCKER_FULL_IMAGE):$(APP_VERSION)"
	@echo "  Image: $(DOCKER_FULL_IMAGE):latest"

# Run Docker container locally
.PHONY: docker-run
docker-run:
	@echo "Running Docker container..."
	docker run -p $(APP_PORT):$(APP_PORT) $(DOCKER_IMAGE):$(DOCKER_TAG)

# Install binary to GOPATH/bin
.PHONY: install
install:
	@echo "Installing $(BINARY_NAME)..."
	$(GO) install .

# Uninstall binary from GOPATH/bin
.PHONY: uninstall
uninstall:
	@echo "Uninstalling $(BINARY_NAME)..."
	rm -f $(GOPATH)/bin/$(BINARY_NAME)

# Check if required tools are installed
.PHONY: check-deps
check-deps:
	@echo "Checking system dependencies..."
	@which pdftotext > /dev/null && echo "✓ pdftotext installed" || echo "✗ pdftotext not installed (brew install poppler / apt install poppler-utils)"
	@which go > /dev/null && echo "✓ go installed ($(shell go version))" || echo "✗ go not installed"

# Display help
.PHONY: help
help:
	@echo "Fidus - Bank Transfer Validation System"
	@echo ""
	@echo "Current version: $(APP_VERSION) (from git tag)"
	@echo ""
	@echo "Available targets:"
	@echo "  build              - Build the binary"
	@echo "  build-release      - Build optimized release binary"
	@echo "  test               - Run tests"
	@echo "  test-coverage      - Run tests with coverage report"
	@echo "  run                - Run CLI (use: make run PDF=file.pdf)"
	@echo "  server             - Run HTTP server (use: make server PORT=8080)"
	@echo "  clean              - Remove build artifacts"
	@echo "  fmt                - Format code"
	@echo "  lint               - Run linter"
	@echo "  vet                - Run go vet"
	@echo "  deps               - Download and tidy dependencies"
	@echo "  build-linux        - Cross-compile for Linux"
	@echo "  build-windows      - Cross-compile for Windows"
	@echo "  build-macos        - Cross-compile for macOS"
	@echo "  build-all          - Cross-compile for all platforms"
	@echo "  docker-build       - Build Docker image for local testing"
	@echo "  docker-build-prod  - Build production Docker image with version tags"
	@echo "  docker-push        - Push Docker image to registry (requires docker login)"
	@echo "  docker-release     - Build and push Docker image (complete release)"
	@echo "  docker-run         - Run Docker container locally"
	@echo "  install            - Install binary to GOPATH/bin"
	@echo "  uninstall          - Remove binary from GOPATH/bin"
	@echo "  check-deps         - Check system dependencies"
	@echo "  help               - Display this help message"
	@echo ""
	@echo "Versioning:"
	@echo "  Image version is determined from git tags (e.g., v1.0.0)"
	@echo "  Create a tag: git tag v1.0.0 && git push origin v1.0.0"
	@echo "  No tag defaults to 'latest'"
