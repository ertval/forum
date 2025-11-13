# Forum - Modular Monolith Web Application

## Project Overview

A modern web forum built with Go, following Hexagonal Architecture principles. Clean, testable, idiomatic Go code organized as a Modular Monolith. The project is currently in an advanced development phase with core functionality implemented and working.

### Key Features (Implemented)

- **Authentication & Authorization**: User registration, login, logout, session management with secure password hashing
- **Posts & Categories**: Full CRUD operations for posts with multiple categories support
- **User Profiles**: Profile management and viewing user activity
- **Security**: Rate limiting, CSRF protection, input validation, secure session management
- **API Endpoints**: RESTful API for all core operations
- **Modern UI**: Responsive HTML templates with CSS styling

### Key Features (Planned)

- **Comments**: Comment on posts with support for nested threads
- **Reactions**: Like/dislike posts and comments
- **Moderation System**: User roles and content moderation features
- **Notifications**: User notifications for interactions
- **Image Upload**: Support for image uploads with posts

### Architecture

The project follows **Hexagonal Architecture** (Ports and Adapters) organized as a **Modular Monolith**:

```
                    ┌─────────────────────────┐
                    │   HTTP Handlers (IN)    │
                    │   CLI Commands (IN)     │
                    └───────────┬─────────────┘
                                │
                    ┌───────────▼─────────────┐
                    │    INPUT PORTS          │
                    │  (Service Interfaces)   │
                    └───────────┬─────────────┘
                                │
            ┌───────────────────▼───────────────────┐
            │          DOMAIN CORE                  │
            │   • Entities                          │
            │   • Business Rules                    │
            │   • Domain Logic                      │
            │   • NO external dependencies          │
            └───────────────────┬───────────────────┘
                                │
                    ┌───────────▼─────────────┐
                    │   OUTPUT PORTS          │
                    │ (Repository Interfaces) │
                    └───────────┬─────────────┘
                                │
                    ┌───────────▼─────────────┐
                    │  SQLite Repos (OUT)     │
                    │  External APIs (OUT)    │
                    └─────────────────────────┘
```

### Module Structure

Every module follows this **exact 4-directory layout**:

```
module/
├── domain/          # Pure business logic (no imports except stdlib)
│   ├── entity.go    # Domain entities with validation
│   └── errors.go    # Domain-specific errors
│
├── ports/           # Interface definitions
│   ├── service.go   # INPUT PORT - Use case definitions
│   └── repository.go # OUTPUT PORT - Data access contract
│
├── application/     # Orchestration layer
│   └── service.go   # Implements ports/service.go
│                    # Uses ports/repository.go
│
└── adapters/        # Technical implementations (flat, no subdirs)
    ├── api_handler.go      # INPUT - HTTP API endpoints
    ├── page_handler.go     # INPUT - HTTP page endpoints
    └── sqlite_repository.go # OUTPUT - Database access
```

### Port/Adapter Markers

Every file in `ports/` and `adapters/` has a header comment:

```go
// INPUT PORT - Service Interface
// OUTPUT PORT - Repository Interface
// INPUT ADAPTER - HTTP API Handler
// OUTPUT ADAPTER - SQLite Repository
```

## Building and Running

### Prerequisites
- Go 1.24+
- Docker & Docker Compose (for containerized deployment)
- SQLite3

### Local Development

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd forum
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Run the application**
   ```bash
   go run cmd/forum/main.go
   ```

4. **Access the forum**
   - HTTP: http://localhost:8080
   - HTTPS: https://localhost:8443 (if TLS configured)

### Docker Deployment

1. **Build and run with Docker Compose**
   ```bash
   docker-compose up --build
   ```

2. **Access the forum**
   - http://localhost:8080

### Building Binary

```bash
# Local build
go build -o bin/forum cmd/forum/main.go

# With CGO (required for SQLite)
CGO_ENABLED=1 go build -o bin/forum cmd/forum/main.go
```

## Project Structure

```
forum/
├── bin/                     # Compiled binaries
├── cmd/
│   └── forum/              # Application entry point
│       ├── main.go         # Minimal entry point
│       └── wire/           # Dependency injection package
│           ├── app.go      # Application struct and lifecycle
│           ├── handlers.go # HTTP handler initialization
│           ├── repos.go    # Repository initialization
│           ├── services.go # Service initialization
│           └── README.md   # Wire package documentation
├── data/                   # Data directory (for databases, etc.)
├── docs/                   # Documentation
│   ├── ARCHITECTURE.md     # Architecture documentation
│   ├── IMPLEMENTATION_ROADMAP.md
│   ├── requirements.md
│   └── morefeats.md
├── internal/
│   ├── modules/            # Business modules (hexagonal architecture)
│   │   ├── auth/          # Authentication & sessions
│   │   │   ├── adapters/  # HTTP handlers, SQLite repositories
│   │   │   ├── application/# Business logic orchestration
│   │   │   ├── domain/    # Pure business logic
│   │   │   └── ports/     # Interface definitions
│   │   ├── user/          # User management & roles
│   │   │   ├── adapters/
│   │   │   ├── application/
│   │   │   ├── domain/
│   │   │   └── ports/
│   │   ├── post/          # Posts & categories
│   │   │   ├── adapters/
│   │   │   ├── application/
│   │   │   ├── domain/
│   │   │   └── ports/
│   │   ├── comment/       # Comments
│   │   │   ├── adapters/
│   │   │   ├── application/
│   │   │   ├── domain/
│   │   │   └── ports/
│   │   ├── reaction/      # Likes & dislikes
│   │   │   ├── adapters/
│   │   │   ├── application/
│   │   │   ├── domain/
│   │   │   └── ports/
│   │   ├── moderation/    # [OPTIONAL] Forum moderation
│   │   │   ├── adapters/
│   │   │   ├── application/
│   │   │   ├── domain/
│   │   │   └── ports/
│   │   └── notification/  # [OPTIONAL] Notifications
│   │       ├── adapters/
│   │       ├── application/
│   │       ├── domain/
│   │       └── ports/
│   └── platform/          # Shared infrastructure
│       ├── config/        # Configuration management
│       ├── database/      # SQLite connection & migrations
│       ├── logger/        # Structured logging
│       ├── httpserver/    # HTTP server & middleware
│       ├── errors/        # Error handling
│       └── validator/     # Input validation
├── migrations/            # Database migrations
├── static/                # Static assets
├── templates/             # HTML templates
├── tests/                 # Unit and integration tests
└── scripts/               # Utility scripts
```

## Configuration

Environment variables with sane defaults:

```env
# Server
PORT=8080
TLS_PORT=8443
ENVIRONMENT=development

# Database
DB_PATH=./forum.db

# Session
SESSION_SECRET=your-secret-key-here
SESSION_DURATION=24h

# Rate Limiting
RATE_LIMIT_REQUESTS=100
RATE_LIMIT_WINDOW=1m

# File Upload
MAX_UPLOAD_SIZE=20971520  # 20MB
UPLOAD_DIR=./static/uploads
```

## Dependencies

- **Database**: [mattn/go-sqlite3](https://github.com/mattn/go-sqlite3)
- **Password Hashing**: [golang.org/x/crypto/bcrypt](https://pkg.go.dev/golang.org/x/crypto/bcrypt)
- **UUID**: [gofrs/uuid/v5](https://github.com/gofrs/uuid)

## Testing

### Run All Tests

```bash
go test ./...
```

### Run With Coverage

```bash
go test -cover ./...
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## Core Principles

### Go Philosophy
- **Simplicity**: Straightforward solutions over clever tricks
- **Readability**: Code clarity over brevity
- **Explicitness**: No hidden magic or implicit behavior
- **Minimalism**: Minimal dependencies and abstractions
- **Composition**: Build complexity through composition

### SOLID + KISS
- Single Responsibility: One reason to change per component
- Interface Segregation: Small, focused interfaces
- Dependency Inversion: Depend on abstractions
- **Keep It Simple**: Simplest solution that works

## API Endpoints

### Authentication
- `POST /api/auth/register` - Register new user
- `POST /api/auth/login` - Login
- `POST /api/auth/logout` - Logout
- `GET /api/auth/session` - Get current session

### Posts
- `POST /api/posts` - Create post
- `GET /api/posts` - List posts (with filters)
- `GET /api/posts/:id` - Get post by ID
- `PUT /api/posts/:id` - Update post
- `DELETE /api/posts/:id` - Delete post

### Comments
- `POST /api/posts/:id/comments` - Add comment
- `GET /api/posts/:id/comments` - List comments
- `PUT /comments/:id` - Update comment
- `DELETE /comments/:id` - Delete comment

### Reactions
- `POST /api/reactions` - Add/toggle reaction
- `DELETE /api/reactions/:id` - Remove reaction
- `GET /api/posts/:id/reactions` - Get reaction counts
- `GET /api/comments/:id/reactions` - Get reaction counts

## Development Conventions

### Code Style
- Follow [Effective Go](https://go.dev/doc/effective_go)
- Use `gofmt` for formatting
- Run `golangci-lint` before committing
- Write clear commit messages
- Keep functions small and focused

### Dependency Rules
- **domain** layer: Can import only standard library
- **ports** layer: Can import domain only
- **application** layer: Can import domain, ports
- **adapters** layer: Can import domain, ports, platform

### Module Communication
Modules communicate via service interfaces only:

```go
// ✅ GOOD: Import service interface
import "forum/internal/modules/user/ports"

type PostService struct {
    userService ports.UserService
}
```

### Error Handling
Two-layer system:
- **Domain Errors**: Simple error declarations in domain layer
- **Platform Errors**: Structured errors with HTTP status mapping in platform layer