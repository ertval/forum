# Forum - Modular Monolith Web Application Makefile
#
# This Makefile provides commands for building, testing, running, and deploying
# the forum application following hexagonal architecture principles.

# Variables
BINARY_NAME=forum
BUILD_DIR=bin
MAIN_PATH=cmd/forum/main.go
DOCKER_IMAGE=forum-app
VERSION?=$(shell git describe --tags --always --dirty="-dev")
COMMIT_HASH?=$(shell git rev-parse --short HEAD)
BUILD_TIME?=$(shell date -u +%Y-%m-%dT%H:%M:%SZ)

# Go parameters
GOCMD=go
GOMOD=$(GOCMD) mod
GOBUILD=$(GOCMD) build
GOTEST=$(GOCMD) test
GOCLEAN=$(GOCMD) clean
GOGET=$(GOCMD) get
GOLIST=$(GOCMD) list
GOVET=$(GOCMD) vet
GOFMT=gofmt
GOLANGCI_LINT=$(shell which golangci-lint)
BINARY=$(BUILD_DIR)/$(BINARY_NAME)

# Docker parameters
DOCKER=docker
DOCKER_COMPOSE=docker-compose

# Default target
.PHONY: help
help:  ## Display this help message
	@echo "Forum Makefile - Available commands:"
	@echo ""
	@grep -E '^[a-zA-Z_0-9%-]+:.*?## .*$$' $(word 1,$(MAKEFILE_LIST)) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

# Build targets
.PHONY: build
build:  ## Build the application binary
	@echo "Building $(BINARY_NAME)..."
	CGO_ENABLED=1 $(GOBUILD) -o $(BINARY) $(MAIN_PATH)
	@echo "Build complete: $(BINARY)"

.PHONY: build-linux
build-linux:  ## Build for Linux AMD64
	@echo "Building $(BINARY_NAME) for Linux AMD64..."
	CGO_ENABLED=1 GOOS=linux GOARCH=amd64 $(GOBUILD) -o $(BINARY)-linux-amd64 $(MAIN_PATH)
	@echo "Build complete: $(BINARY)-linux-amd64"

.PHONY: build-darwin
build-darwin:  ## Build for macOS AMD64
	@echo "Building $(BINARY_NAME) for macOS AMD64..."
	CGO_ENABLED=1 GOOS=darwin GOARCH=amd64 $(GOBUILD) -o $(BINARY)-darwin-amd64 $(MAIN_PATH)
	@echo "Build complete: $(BINARY)-darwin-amd64"

.PHONY: build-windows
build-windows:  ## Build for Windows AMD64
	@echo "Building $(BINARY_NAME) for Windows AMD64..."
	CGO_ENABLED=1 GOOS=windows GOARCH=amd64 $(GOBUILD) -o $(BINARY)-windows-amd64.exe $(MAIN_PATH)
	@echo "Build complete: $(BINARY)-windows-amd64.exe"

.PHONY: build-all
build-all: build-linux build-darwin build-windows  ## Build for all platforms

# Run targets
.PHONY: run
run:  ## Run the application directly
	@echo "Running $(BINARY_NAME)..."
	CGO_ENABLED=1 $(GOCMD) run $(MAIN_PATH)

.PHONY: run-background
run-background:  ## Run the application in the background
	@echo "Running $(BINARY_NAME) in background..."
	CGO_ENABLED=1 $(GOCMD) run $(MAIN_PATH) &
	@echo "Application started in background"

# Test targets
.PHONY: test
test:  ## Run all tests
	@echo "Running tests..."
	$(GOTEST) -v ./...

.PHONY: test-race
test-race:  ## Run tests with race detection
	@echo "Running tests with race detection..."
	$(GOTEST) -race -v ./...

.PHONY: test-coverage
test-coverage:  ## Run tests with coverage
	@echo "Running tests with coverage..."
	$(GOTEST) -v -coverprofile=coverage.out ./...
	@echo "Coverage report saved to coverage.out"

.PHONY: test-coverage-html
test-coverage-html: test-coverage  ## Run tests with coverage and open HTML report
	@echo "Opening coverage report in browser..."
	$(GOCMD) tool cover -html=coverage.out

.PHONY: bench
bench:  ## Run benchmarks
	@echo "Running benchmarks..."
	$(GOTEST) -bench=. -v ./...

# Lint and format targets
.PHONY: fmt
fmt:  ## Format Go source code
	@echo "Formatting Go source code..."
	$(GOFMT) -s -w .
	@echo "Formatting complete"

.PHONY: vet
vet:  ## Vet Go source code
	@echo "Vetting Go source code..."
	$(GOVET) ./...
	@echo "Vetting complete"

.PHONY: lint
lint:  ## Lint Go source code (requires golangci-lint)
	@echo "Linting Go source code..."
ifeq (,$(GOLANGCI_LINT))
	@echo "golangci-lint is not installed. Installing..."
	$(GOGET) -u github.com/golangci/golangci-lint/cmd/golangci-lint
endif
	golangci-lint run
	@echo "Linting complete"

.PHONY: check
check: fmt vet lint  ## Run all code quality checks

# Dependency management
.PHONY: deps
deps:  ## Download dependencies
	@echo "Downloading dependencies..."
	$(GOMOD) download
	@echo "Dependencies downloaded"

.PHONY: tidy
tidy:  ## Tidy Go modules
	@echo "Tidying Go modules..."
	$(GOMOD) tidy
	@echo "Go modules tidied"

.PHONY: deps-upgrade
deps-upgrade:  ## Upgrade dependencies to latest patch versions
	@echo "Upgrading dependencies to latest patch versions..."
	$(GOMOD) tidy
	$(GOMOD) download
	@echo "Dependencies upgraded"

.PHONY: deps-upgrade-all
deps-upgrade-all:  ## Upgrade dependencies to latest versions
	@echo "Upgrading dependencies to latest versions..."
	$(GOMOD) get -u ./...
	$(GOMOD) tidy
	@echo "Dependencies upgraded to latest versions"

# Docker targets
.PHONY: docker-build
docker-build:  ## Build Docker image
	@echo "Building Docker image..."
	$(DOCKER) build -t $(DOCKER_IMAGE):$(VERSION) .
	@echo "Docker image built: $(DOCKER_IMAGE):$(VERSION)"

.PHONY: docker-run
docker-run:  ## Run application in Docker
	@echo "Running application in Docker..."
	$(DOCKER) run -p 8080:8080 $(DOCKER_IMAGE):$(VERSION)

.PHONY: docker-up
docker-up:  ## Start services with Docker Compose
	@echo "Starting services with Docker Compose..."
	$(DOCKER_COMPOSE) up --build

.PHONY: docker-down
docker-down:  ## Stop services with Docker Compose
	@echo "Stopping services with Docker Compose..."
	$(DOCKER_COMPOSE) down

.PHONY: docker-clean
docker-clean:  ## Remove Docker images and volumes
	@echo "Removing Docker images and volumes..."
	$(DOCKER_COMPOSE) down --rmi all --volumes --remove-orphans

# Database targets
.PHONY: db-migrate
db-migrate:  ## Run database migrations
	@echo "Running database migrations..."
	$(GOCMD) run cmd/migrate/main.go
	@echo "Database migrations complete"

.PHONY: db-rollback
db-rollback:  ## Rollback database migrations
	@echo "Rolling back database migrations..."
	@echo "Rollback functionality to be implemented based on your migration framework"
	# Add migration rollback command specific to your migration framework

# Clean targets
.PHONY: clean
clean:  ## Clean build artifacts
	@echo "Cleaning build artifacts..."
	rm -rf $(BUILD_DIR)
	@echo "Build artifacts cleaned"

.PHONY: clean-all
clean-all: clean  ## Clean everything including test cache and dependencies
	@echo "Cleaning everything..."
	$(GOCLEAN) -cache -modcache -testcache
	rm -rf $(BUILD_DIR)
	@echo "All cleaned"

# Install target
.PHONY: install
install: build  ## Install the binary to GOBIN or ~/go/bin
	@echo "Installing $(BINARY) to GOPATH..."
	$(GOBUILD) -o $(GOBIN) $(MAIN_PATH)
	@echo "Installed to $(GOBIN)/$(BINARY_NAME)" 2>/dev/null || echo "Installed to $$HOME/go/bin/$(BINARY_NAME)"

# Generate targets
.PHONY: generate
generate:  ## Run go generate
	@echo "Running go generate..."
	$(GOCMD) generate ./...
	@echo "Generation complete"

# Run specific module tests
.PHONY: test-auth
test-auth:  ## Test auth module
	@echo "Testing auth module..."
	$(GOTEST) -v ./internal/modules/auth/...

.PHONY: test-user
test-user:  ## Test user module
	@echo "Testing user module..."
	$(GOTEST) -v ./internal/modules/user/...

.PHONY: test-post
test-post:  ## Test post module
	@echo "Testing post module..."
	$(GOTEST) -v ./internal/modules/post/...

.PHONY: test-comment
test-comment:  ## Test comment module
	@echo "Testing comment module..."
	$(GOTEST) -v ./internal/modules/comment/...

.PHONY: test-reaction
test-reaction:  ## Test reaction module
	@echo "Testing reaction module..."
	$(GOTEST) -v ./internal/modules/reaction/...

.PHONY: test-moderation
test-moderation:  ## Test moderation module
	@echo "Testing moderation module..."
	$(GOTEST) -v ./internal/modules/moderation/...

.PHONY: test-notification
test-notification:  ## Test notification module
	@echo "Testing notification module..."
	$(GOTEST) -v ./internal/modules/notification/...

# Security
.PHONY: security-scan
security-scan:  ## Run security scan (requires gosec)
	@echo "Running security scan..."
	@if command -v gosec &> /dev/null; then \
		gosec ./... ; \
	else \
		@echo "gosec is not installed. Installing..." ; \
		$(GOGET) -u github.com/securego/gosec/v2/cmd/gosec ; \
		gosec ./... ; \
	fi

.PHONY: vulnerability-scan
vulnerability-scan:  ## Scan for vulnerabilities in dependencies
	@echo "Scanning for vulnerabilities in dependencies..."
	$(GOCMD) vuln ./...
	@echo "Vulnerability scan complete"

# Documentation
.PHONY: docs
docs:  ## Generate documentation
	@echo "Generating documentation..."
	$(GOCMD) doc -all .
	@echo "Documentation generated"