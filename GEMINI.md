# GEMINI Project Analysis: Forum

## Project Overview

This project is a modular monolith web forum application written in Go. It follows the principles of Hexagonal Architecture (Ports and Adapters) to maintain a clean and testable codebase. The application is designed to be a modern web forum with features like authentication, posts, comments, reactions, and user profiles.

The project is in its early stages of development, with the basic structure and modules in place but most of the business logic yet to be implemented.

**Key Technologies:**

*   **Language:** Go
*   **Database:** SQLite
*   **Architecture:** Modular Monolith, Hexagonal Architecture
*   **Key Dependencies:**
    *   `github.com/gofrs/uuid/v5` for UUID generation.
    *   `github.com/mattn/go-sqlite3` for SQLite database driver.
    *   `golang.org/x/crypto` for password hashing.

## Building and Running

### Prerequisites

*   Go 1.24+
*   Docker & Docker Compose (for containerized deployment)
*   SQLite3

### Local Development

1.  **Install dependencies:**
    ```bash
    go mod download
    ```

2.  **Run the application:**
    ```bash
    go run cmd/forum/main.go
    ```

### Docker Deployment

1.  **Build and run with Docker Compose:**
    ```bash
    docker-compose up --build
    ```

### Testing

*   **Run all tests:**
    ```bash
    go test ./...
    ```

*   **Run tests with coverage:**
    ```bash
    go test -cover ./...
    ```

## Development Conventions

*   **Architecture:** The project strictly follows Hexagonal Architecture. Each module is divided into `domain`, `ports`, `application`, and `adapters` directories.
*   **Dependency Injection:** Manual dependency injection is used and is configured in the `cmd/forum/wire/` package.
*   **Database:** The project uses raw SQL with the `database/sql` package. No ORMs are used.
*   **Error Handling:** A two-layer error handling system is used, with domain-specific errors and platform-level errors.
*   **Code Style:** The project follows the guidelines from "Effective Go" and uses `gofmt` for formatting.
*   **Migrations:** Database migrations are managed through SQL files in the `migrations/` directory.
*   **Modularity:** The application is divided into modules, and communication between modules should only happen through service interfaces.
