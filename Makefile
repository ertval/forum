# Forum Application Makefile
# Builds, tests, and manages the forum application

# Variables
BINARY_NAME=forum
BINARY_PATH=bin/$(BINARY_NAME)
MAIN_PACKAGE=cmd/forum/main.go
CGO_ENABLED=1

# Detect OS and architecture
GOOS ?= $(shell go env GOOS)
GOARCH ?= $(shell go env GOARCH)

# Default target
.PHONY: help
help:  ## Display this help message
	@echo "Forum Application Makefile"
	@echo ""
	@grep -E '^[a-zA-Z_0-9%-]+:.*?## .*$$' $(word 1,$(MAKEFILE_LIST)) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "%-30s %s\n", $$1, $$2}'

.PHONY: build
build: ## Build the application binary
	@echo "Building $(BINARY_NAME) for $(GOOS)/$(GOARCH)..."
	@mkdir -p bin
	CGO_ENABLED=$(CGO_ENABLED) GOOS=$(GOOS) GOARCH=$(GOARCH) go build -o $(BINARY_PATH) $(MAIN_PACKAGE)
	@echo "Build completed: $(BINARY_PATH)"

.PHONY: install
install: build  ## Build and install the application
	@echo "Installing $(BINARY_NAME)..."
	CGO_ENABLED=$(CGO_ENABLED) go install $(MAIN_PACKAGE)
	@echo "Installation completed"

.PHONY: run
run: build  ## Build and run the application
	@echo "Running $(BINARY_NAME)..."
	./$(BINARY_PATH)

.PHONY: dev
dev:  ## Run the application directly with go run (for development)
	@echo "Running $(BINARY_NAME) in development mode..."
	CGO_ENABLED=$(CGO_ENABLED) go run $(MAIN_PACKAGE)

.PHONY: test
test:  ## Run all tests
	@echo "Running all tests..."
	CGO_ENABLED=$(CGO_ENABLED) go test -v ./...

.PHONY: test-unit
test-unit:  ## Run unit tests only
	@echo "Running unit tests..."
	CGO_ENABLED=$(CGO_ENABLED) go test -v ./internal/modules/... ./internal/platform/...

.PHONY: test-integration
test-integration:  ## Run integration tests
	@echo "Running integration tests..."
	CGO_ENABLED=$(CGO_ENABLED) go test -v ./tests/integration/...

.PHONY: test-race
test-race:  ## Run tests with race detection
	@echo "Running tests with race detection..."
	CGO_ENABLED=$(CGO_ENABLED) go test -race -v ./...

.PHONY: coverage
coverage:  ## Generate test coverage report
	@echo "Generating test coverage report..."
	CGO_ENABLED=$(CGO_ENABLED) go test -coverprofile=coverage.out ./...
	CGO_ENABLED=$(CGO_ENABLED) go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

.PHONY: clean
clean:  ## Clean build artifacts
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	rm -f coverage.out
	rm -f coverage.html
	go clean

.PHONY: fmt
fmt:  ## Format Go code
	@echo "Formatting Go code..."
	go fmt ./...

.PHONY: vet
vet:  ## Vet Go code for potential issues
	@echo "Vetting Go code..."
	go vet ./...

.PHONY: lint
lint:  ## Lint Go code (requires golangci-lint)
	@echo "Linting Go code..."
	golangci-lint run ./...

.PHONY: tidy
tidy:  ## Tidy Go modules
	@echo "Tidying Go modules..."
	go mod tidy

.PHONY: check
check: fmt vet  ## Check code formatting and vet issues

.PHONY: build-linux
build-linux:  ## Build for Linux AMD64
	@echo "Building $(BINARY_NAME) for Linux AMD64..."
	@mkdir -p bin
	CGO_ENABLED=$(CGO_ENABLED) GOOS=linux GOARCH=amd64 go build -a -ldflags="-s -w" -o bin/$(BINARY_NAME)-linux-amd64 $(MAIN_PACKAGE)
	@echo "Linux build completed: bin/$(BINARY_NAME)-linux-amd64"

.PHONY: build-docker
build-docker:  ## Build the Docker image
	@echo "Building Docker image..."
	docker build -t forum:latest .

.PHONY: docker-up
docker-up:  ## Start the application with Docker Compose
	@echo "Starting application with Docker Compose..."
	docker-compose up -d

.PHONY: docker-down
docker-down:  ## Stop the application with Docker Compose
	@echo "Stopping application with Docker Compose..."
	docker-compose down

.PHONY: migrations
migrations:  ## Run database migrations (requires the binary to be built)
	@echo "Note: Migrations are automatically run on application startup"
	@echo "To run migrations, start the application with 'make run' or 'make dev'"

.PHONY: reset-db
reset-db:  ## Reset the database (removes the database file)
	@echo "Resetting database..."
	rm -f forum.db
	@echo "Database reset complete. Restart the application to recreate it."

.PHONY: generate
generate:  ## Run go generate if any generators exist
	@echo "Running go generate..."
	go generate ./...