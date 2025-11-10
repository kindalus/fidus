# Fidus - Bank Transfer Validation System
# Go Makefile

# Variables
BINARY_NAME=fidus
GO=go
GOFLAGS=-v
LDFLAGS=-ldflags "-s -w"
DOCKER_IMAGE=fidus-validator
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
.PHONY: docker-build
docker-build:
	@echo "Building Docker image..."
	docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) .

.PHONY: docker-run
docker-run:
	@echo "Running Docker container..."
	docker run -p 8080:8080 $(DOCKER_IMAGE):$(DOCKER_TAG)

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
	@echo "  docker-build       - Build Docker image"
	@echo "  docker-run         - Run Docker container"
	@echo "  install            - Install binary to GOPATH/bin"
	@echo "  uninstall          - Remove binary from GOPATH/bin"
	@echo "  check-deps         - Check system dependencies"
	@echo "  help               - Display this help message"
