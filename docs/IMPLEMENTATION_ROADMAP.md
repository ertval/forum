# Implementation Roadmap

Fast path to functional forum MVP following core requirements, then complete remaining features, finally add bonus features.

## Current Status

**Project Phase**: Production-ready MVP — core features complete, all tests pass.

### ✅ Completed Features
- **Platform layer**: config, database (SQLite with auto-migrations), logger, httpserver, errors, validator, upload, cache
- **Auth module**: Registration, login, sessions (one per user with race protection), logout, session validation
- **User module**: Domain, repository, stats (post/comment/reaction counts cached), user profiles, activity tracking
- **Post module**: Full CRUD, categories, filtering (category, user, liked posts, date range), image upload/removal
- **Comment module**: Full CRUD with ownership validation, pagination for "My Comments" page
- **Image upload**: PNG/JPEG/GIF support, 20MB limit (configurable), magic bytes validation, secure UUID filenames, automatic cleanup
- **Filtering**: By category, My Posts, Liked Posts, date range (today/week/month/all)
- **Security**: TLS 1.2+, rate limiting, security headers (CSP, HSTS, etc.), session race protection, input validation
- **Testing**: Comprehensive unit, integration, and E2E test coverage with audit scripts
- **UI Enhancements**: Hover effects on reaction buttons, "Show More" pagination for comments, responsive design

### 🔶 Partially Implemented
- **Reaction module**: Counts displayed in UI, database tracking works, but API endpoints (like/dislike actions) return 501 Not Implemented

### ⚠️ Scaffolded (Minimal Implementation)
- **Moderation module**: Domain/ports/adapters structure exists, minimal implementation
- **Notification module**: Domain/ports/adapters structure exists, minimal implementation

### 🧪 Test Status
- ✅ All Go unit tests pass
- ✅ All integration tests pass
- ✅ All E2E test scripts pass (API, audit, image upload, pages)

---

## PART 1: MVP - CORE REQUIREMENTS ✅ COMPLETE

### Phase 1: Platform Basics ✅
- [x] Config loading from environment variables
- [x] Database connection (SQLite with mattn/go-sqlite3)
- [x] Database migrator - auto-apply migrations on startup
- [x] Manual migration script (`make migrate` / `scripts/run_migrations.sh`)
- [x] HTTP server with standard lib http.ServeMux
- [x] Structured logger with levels
- [x] Logger middleware (request logging)
- [x] Error responses with HTTP status mapping
- [x] Input validator (email, password)

### Phase 2: Authentication ✅
- [x] Session entity with validation
- [x] SQLite session repository (create, get, delete, delete expired)
- [x] SQLite user repository (create, get by email, exists checks)
- [x] Register use case (email validation, bcrypt hashing)
- [x] Login use case (password verification, single session per user)
- [x] Logout use case
- [x] ValidateSession use case
- [x] HTTP handlers (register, login, logout, session)
- [x] RequireAuth and OptionalAuth middleware

### Phase 3: Posts & Categories ✅
- [x] Post entity with validation (title max 300, content max 50000)
- [x] Category entity with validation
- [x] SQLite post repository (full CRUD with categories)
- [x] SQLite category repository (CRUD + exists checks)
- [x] Post service (create, get, list, update, delete)
- [x] FilterService for complex post filtering
- [x] HTTP handlers (API + page handlers)
- [x] Templates (home, board, post_create, post_detail, post_edit)

### Phase 4: Comments ✅
- [x] Comment entity with validation
- [x] SQLite comment repository
- [x] Comment service (create, get, update, delete, list by post/user)
- [x] HTTP handlers (API handlers for all operations)
- [x] User comment count tracking (async updates)

### Phase 5: Filtering ✅
- [x] Filter by category
- [x] Filter by user (My Posts)
- [x] Filter by liked posts
- [x] Filter by date range (Today, This Week, This Month, All Time)
- [x] FilterService with BuildFilter and ApplyDateFilter
- [x] Filter state preservation in UI

### Phase 6: Image Upload ✅ (Bonus - Implemented Early)
- [x] Magic bytes validation (PNG, JPEG, GIF only)
- [x] Size validation (max 20MB)
- [x] Secure filename generation (UUID-based)
- [x] Storage in static/uploads/
- [x] Image deletion on post delete
- [x] UpdatePostImage service method
- [x] E2E tests for all image scenarios

### Phase 7: Docker ✅
- [x] Dockerfile with multi-stage build (CGO_ENABLED=1)
- [x] docker-compose.yml for deployment
- [x] Proper SQLite support in container

### Phase 8: Data Integrity ✅ (December 8, 2024)
- [x] Database triggers for automatic counter updates (migration 009)
- [x] Application startup counter synchronization
- [x] Seed script counter recalculation
- [x] UserRepository.SyncAllCounters() method
- [x] Three-layer approach: triggers + startup sync + application updates
- [x] Counter verification tests
- [x] Documentation updates (README, ARCHITECTURE)

---

## PART 2: REMAINING FEATURES

### Phase 8: Reactions 🔶 PARTIALLY COMPLETE
**Status**: Database and display working, API endpoints not implemented

**Completed**:
- [x] Reaction counts displayed in post listings and detail pages
- [x] Database tracking of reactions (likes/dislikes)
- [x] UI buttons present in templates
- [x] Repository layer implemented

**Remaining Work**:
- [ ] Implement React service method (toggle logic)
- [ ] Implement CountReactions service method
- [ ] Implement AddReactionAPI handler (currently returns 501)
- [ ] Implement RemoveReactionAPI handler (currently returns 501)
- [ ] Implement GetReactionsAPI handler (currently returns 501)
- [ ] Implement CountReactionsAPI handler (currently returns 501)
- [ ] Connect UI buttons to API endpoints

**Time Estimate**: 1-2 days

### Phase 9: Testing & Polish
- [x] Domain layer tests
- [x] Application service tests
- [x] Repository tests
- [x] HTTP handler tests
- [x] Integration tests
- [x] E2E test scripts
- [ ] Additional edge case coverage
- [ ] Performance optimization

---

## PART 3: OPTIONAL MODULES

### Phase 10: Moderation [OPTIONAL]
**Status**: Scaffolded, minimal implementation

- [ ] Report entity and repository
- [ ] Moderator role checks
- [ ] Admin role checks
- [ ] Report creation/review workflow
- [ ] Content deletion by moderators

### Phase 11: Notifications [OPTIONAL]
**Status**: Scaffolded, minimal implementation

- [ ] Notification entity and repository
- [ ] Notification on comment reply
- [ ] Notification on post reaction
- [ ] Mark as read functionality
- [ ] Notification list endpoint

### Phase 12: Security Hardening ✅
- [x] HTTPS/TLS configuration (TLS 1.2+, strong cipher suites)
- [x] Rate limiting middleware (per-IP/per-user)
- [x] Security headers (CSP, HSTS, X-Frame-Options, X-XSS-Protection, Referrer-Policy)
- [x] Session race condition protection (multi-layered with mutex and DB constraints)
- [x] Input validation and sanitization
- [x] Secure image upload validation (magic bytes, size limits)
- [x] Certificate generation script (`scripts/generate_certs.sh`)
- [x] Security headers tests

---

## Module Status Summary

| Module | Domain | Ports | Application | Adapters | Tests | Status |
|--------|--------|-------|-------------|----------|-------|--------|
| auth | ✅ | ✅ | ✅ | ✅ | ✅ | Complete |
| user | ✅ | ✅ | ✅ | ✅ | ✅ | Complete |
| post | ✅ | ✅ | ✅ | ✅ | ✅ | Complete |
| comment | ✅ | ✅ | ✅ | ✅ | ✅ | Complete |
| reaction | ✅ | ✅ | 🔶 | 🔶 | ⚠️ | Partial (DB/Display OK, API pending) |
| moderation | ✅ | ✅ | ⚠️ | ⚠️ | ⚠️ | Scaffolded |
| notification | ✅ | ✅ | ⚠️ | ⚠️ | ⚠️ | Scaffolded |

---

## Technical Debt & Known Issues

1. **Reaction API endpoints incomplete**: Handlers return 501 Not Implemented (display and database tracking work)
2. **CSRF protection**: Should add CSRF tokens for state-changing operations (optional enhancement)
3. **OAuth integration**: OAuth providers (Google, GitHub) scaffolded but not fully implemented

---

## Commands Reference

```bash
# Run locally
make go

# Run all tests
make test

# Go tests only
make test-go

# E2E scripts only
make test-script

# Build binary
go build -o bin/forum cmd/forum/main.go

# Docker
docker-compose up --build
```

---

## File Locations

| Purpose | Location |
|---------|----------|
| Entry point | `cmd/forum/main.go` |
| DI wiring | `cmd/forum/wire/` |
| Modules | `internal/modules/{module}/` |
| Platform | `internal/platform/` |
| Migrations | `migrations/*.sql` |
| Templates | `templates/*.html` |
| Static assets | `static/` |
| Tests | `tests/`, `scripts/tests/` |
