# GEMINI Project Analysis: Forum

## Project Overview

This project is a modular monolith web forum built with Go. It follows the Hexagonal Architecture (Ports and Adapters) pattern, emphasizing clean, testable, and idiomatic Go code. The application is designed with a clear separation of concerns, with business logic (domain) kept independent of external technologies like the database or HTTP handlers.

The project is structured into modules, each with its own domain, ports, application, and adapters. The core modules include authentication, user management, posts, comments, and reactions. Optional modules for moderation and notifications are also planned.

The application uses SQLite as its database and the standard library for the HTTP server. Dependencies are minimal, and the project avoids using any large frameworks or ORMs, preferring explicit, idiomatic Go.

## Building and Running

The project uses a `Makefile` to streamline common development tasks.

### Key Commands:

*   **Build the application:**
    ```bash
    make build
    ```

*   **Run the application:**
    ```bash
    make run
    ```

*   **Run all tests:**
    ```bash
    make test
    ```

*   **Run tests with coverage:**
    ```bash
    make test-coverage
    ```

*   **Format the code:**
    ```bash
    make fmt
    ```

*   **Lint the code:**
    ```bash
    make lint
    ```

*   **Build and run with Docker:**
    ```bash
    make docker-up
    ```

## Development Conventions

The project adheres to a strict set of development conventions to maintain code quality and consistency.

### Architecture

*   **Hexagonal Architecture:** All modules follow the Ports and Adapters pattern, with a strict separation between the domain, application, and infrastructure layers.
*   **Modular Monolith:** The application is structured as a monolith, but with clear boundaries between modules.
*   **Dependency Injection:** Dependencies are explicitly wired together in the `cmd/forum/wire` package, without the use of any DI frameworks.

### Code Style

*   **Effective Go:** The project follows the guidelines outlined in "Effective Go".
*   **Formatting:** All code is formatted using `gofmt`.
*   **Linting:** The project uses `golangci-lint` to enforce code quality.

### Testing

*   **Unit Tests:** Each module contains unit tests for its domain logic and application services.
*   **Integration Tests:** The `tests/integration` directory contains end-to-end tests that verify the application's behavior.
*   **Test Coverage:** The project aims for high test coverage, which can be measured using the `make test-coverage` command.
