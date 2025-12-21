.PHONY: build test lint clean install fmt vet dev help

# Binary name
BINARY_NAME=narvana
BUILD_DIR=bin

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOTEST=$(GOCMD) test
GOMOD=$(GOCMD) mod
GOFMT=$(GOCMD) fmt
GOVET=$(GOCMD) vet

# Build flags
LDFLAGS=-ldflags "-s -w"

# Default target
all: build

# Build the binary
build:
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/narvana

# Run tests
test:
	$(GOTEST) -v -race ./...

test-property:
	$(GOTEST) -v -run Property ./...

# Run tests with coverage
test-coverage:
	$(GOTEST) -v -race -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html

# Run linter (requires golangci-lint)
lint:
	golangci-lint run ./...

# Format code
fmt:
	$(GOFMT) ./...

# Run go vet
vet:
	$(GOVET) ./...

# Clean build artifacts
clean:
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html

# Install the binary
install: build
	@mkdir -p ~/.local/bin
	cp $(BUILD_DIR)/$(BINARY_NAME) ~/.local/bin/
	@echo "Installed to ~/.local/bin/$(BINARY_NAME)"
	@echo "Make sure ~/.local/bin is in your PATH"

# Download dependencies
deps:
	$(GOMOD) download

# Tidy dependencies
tidy:
	$(GOMOD) tidy

# Development - run TUI dashboard
dev: build
	@echo "Starting Narvana CLI..."
	@export NARVANA_API_URL="$${NARVANA_API_URL:-http://localhost:8080}"; \
	./$(BUILD_DIR)/$(BINARY_NAME) apps

# Help
help:
	@echo "Narvana CLI"
	@echo ""
	@echo "Build & Install:"
	@echo "  make build       - Build the CLI binary"
	@echo "  make install     - Install to ~/.local/bin"
	@echo ""
	@echo "Development:"
	@echo "  make dev         - Build and run TUI dashboard"
	@echo ""
	@echo "Environment variables:"
	@echo "  NARVANA_API_URL  - API server URL (default: http://localhost:8080)"
	@echo ""
	@echo "Test:"
	@echo "  make test        - Run all tests"
	@echo "  make lint        - Run linter"
