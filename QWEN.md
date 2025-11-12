# Forum - AI Coding Agent Instructions

## Project Overview

This is a **Modular Monolith** Go 1.24+ application implementing a forum system. The project follows **Hexagonal Architecture** (Ports & Adapters) principles with clean boundaries, testable components, and idiomatic Go code. The project is currently in an initial scaffolding phase (~10% complete) with most modules containing placeholder files and TODO comments.

### Key Technologies
- **Go 1.24+** with minimal dependencies
- **SQLite** database with `github.com/mattn/go-sqlite3` driver
- **Docker** for containerization (multi-stage build)
- **Standard library HTTP** server (`http.ServeMux`)
- **Bcrypt** for password hashing
- **UUID** for session tokens (gofrs/uuid)

### Architecture Pattern: Hexagonal (Ports & Adapters)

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
    ├── http_handler.go       # INPUT - HTTP endpoints
    └── sqlite_repository.go  # OUTPUT - Database access
```

### Port/Adapter Markers

Every file in `ports/` and `adapters/` has a header comment:

```go
// INPUT PORT - Service Interface
// OUTPUT PORT - Repository Interface
// INPUT ADAPTER - HTTP Handler
// OUTPUT ADAPTER - SQLite Repository
```

This makes navigation and understanding instant.

---

## Building and Running

### Prerequisites
- Go 1.25+
- Docker & Docker Compose (for containerized deployment)
- SQLite3

### Local Development
```bash
# Install dependencies
go mod download

# Run the application
go run cmd/forum/main.go
```

### Docker Deployment
```bash
# Build and run with Docker Compose
docker-compose up --build
```

### Build Binary
```bash
# Local build
go build -o bin/forum cmd/forum/main.go

# With CGO (required for SQLite)
CGO_ENABLED=1 go build -o bin/forum cmd/forum/main.go
```

### Testing
```bash
# Run All Tests
go test ./...

# Run With Coverage
go test -cover ./...
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Run Specific Tests
# Unit tests
go test ./internal/modules/auth/...

# Integration tests
go test ./tests/integration/...
```

---

## Development Conventions

### Dependency Rules (Strict)

```
┌──────────────┐
│  adapters    │  ─┐
└──────────────┘   │
                   ├─► Can import: domain, ports
┌──────────────┐   │
│ application  │  ─┘
└──────────────┘

┌──────────────┐
│    ports     │  ───► Can import: domain only
└──────────────┘

┌──────────────┐
│   domain     │  ───► Can import: NOTHING (only stdlib)
└──────────────┘
```

### Module Communication
Modules talk via **service interfaces** only:

```go
// ✅ GOOD: Import service interface
import "forum/internal/modules/user/ports"

type PostService struct {
    userService ports.UserService
}

// ❌ BAD: Import internal implementation
import "forum/internal/modules/user/adapters"
```

### Error Handling
Two-layer error system:
1. **Domain errors** (`domain/errors.go`): Simple `errors.New()` declarations per module
2. **Platform errors** (`internal/platform/errors/errors.go`): Structured errors with codes

HTTP handlers map errors to HTTP status codes using `errors.HTTPStatus()`.

### HTTP Status Code Conventions
- `200 OK` - Successful GET
- `201 Created` - Successful POST (create resource)
- `204 No Content` - Successful DELETE
- `400 Bad Request` - Invalid input
- `401 Unauthorized` - Missing/invalid session
- `403 Forbidden` - Insufficient permissions
- `404 Not Found` - Resource doesn't exist
- `409 Conflict` - Duplicate email/username
- `413 Payload Too Large` - File too large
- `429 Too Many Requests` - Rate limit exceeded
- `500 Internal Server Error` - Unexpected error

### Code Style
- Follow Go idioms: simplicity, readability, explicitness
- Apply SOLID + KISS principles to every component
- Use standard library over external dependencies where reasonable
- Prefer composition over inheritance
- Keep functions small and focused
- Use context.Context for cancellation and request-scoped values
- Use meaningful variable names, avoid abbreviations unless conventional

---

## Dependency Injection Wiring

All DI happens in `cmd/forum/wire/` called from `main.go`:

1. **Config & Logger** → `config.Load()`, `logger.New()` (in main.go)
2. **Database** → Connect & run migrations (in `wire/app.go:initDatabase()`)
3. **Repositories** → All SQLite repos (in `wire/repositories.go`)
4. **Services** → Inject repos into services (in `wire/services.go`)
5. **Handlers** → Inject services into handlers (in `wire/handlers.go`)
6. **Routes** → Register via `handler.RegisterRoutes(router)` (in `wire/app.go`)

**Example from wire/app.go:**
```go
// 3. Repositories (Output Adapters)
sessionRepo := authAdapters.NewSQLiteSessionRepository(dbConn.DB())
// 4. Services (Application Layer)
authService := authApp.NewAuthService(sessionRepo, authUserRepo)
// 5. Handlers (Input Adapters)
authHandler := authAdapters.NewHTTPHandler(authService)
// 6. Register routes
authHandler.RegisterRoutes(server.Router())
```

**Never use dependency injection frameworks**. All wiring is explicit.

---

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
- `PUT /api/comments/:id` - Update comment
- `DELETE /api/comments/:id` - Delete comment

### Reactions
- `POST /api/reactions` - Add/toggle reaction
- `DELETE /api/reactions/:id` - Remove reaction
- `GET /api/posts/:id/reactions` - Get reaction counts
- `GET /api/comments/:id/reactions` - Get reaction counts

### Users
- `GET /api/users/:id` - Get user profile
- `PUT /api/users/:id` - Update profile
- `GET /api/users/:id/posts` - User's posts
- `GET /api/users/:id/activity` - User's activity

### Moderation [OPTIONAL]
- `POST /api/reports` - Create report
- `GET /api/reports` - List reports (moderators)
- `PUT /api/reports/:id` - Review report (moderators)
- `DELETE /api/posts/:id` - Delete post (moderators)
- `DELETE /api/comments/:id` - Delete comment (moderators)

### Notifications [OPTIONAL]
- `GET /api/notifications` - List notifications
- `PUT /api/notifications/:id/read` - Mark as read
- `PUT /api/notifications/read-all` - Mark all as read

---

## Current Implementation Status

**Project Phase**: Initial Scaffolding (10% Complete)
- ✅ Project structure created
- ✅ Module scaffolding complete
- ✅ Database migrations defined
- ⚠️ Most implementations are placeholders with TODO comments

For detailed implementation roadmap and current progress, see `docs/IMPLEMENTATION_ROADMAP.md`.

---

## Key Files for Reference

- **Main entry point**: `cmd/forum/main.go` - Minimal lifecycle management
- **Wire package**: `cmd/forum/wire/` - Complete DI setup and component wiring
- **Architecture docs**: `docs/ARCHITECTURE.md` - Full design rationale with dependency rules
- **Implementation status**: `docs/IMPLEMENTATION_ROADMAP.md` - TODO tracking with phase breakdown
- **Module example**: `internal/modules/auth/` - Reference implementation with all 4 layers
- **Migration example**: `migrations/001_auth_create_sessions.sql` - Shows Up/Down markers
- **Audit spec**: `.github/audit.md` - Authoritative test scenarios (DO NOT modify)
- **Requirements**: `.github/requirements.md` - Core feature requirements
- **Additional features**: `.github/morefeats.md` - Optional feature specifications