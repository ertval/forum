# Merged Architecture Analysis Report

**Date:** November 12, 2025
**Scope:** Platform/httpserver, Auth module, Post module

---

## Executive Summary

The project demonstrates a solid foundation based on Hexagonal Architecture, with a proper module structure (domain/ports/application/adapters) and a unified dependency injection pattern. However, several critical issues are present that block production readiness.

The most critical issues are:
1.  **Broken HTTP Routing:** The current implementation of route registration is incorrect, causing most API endpoints to be unreachable.
2.  **User ID Type Inconsistency:** There is a type mismatch for user IDs between the `auth`/`user` modules (`int`) and the `post` module (`string`), which will cause compilation errors and prevent cross-module communication.
3.  **Incomplete Middleware:** All middleware functions are placeholders and do not provide any functionality.

The `auth` module is well-implemented and close to production-ready, while the `post` module is mostly composed of placeholders and requires significant implementation work.

This report provides a detailed analysis of the issues found and a prioritized list of recommendations for fixing them.

---

## Critical Issues

### 1. HTTP Routing Registration Broken (HIGH PRIORITY)

**Location:** All module adapters (`*/adapters/http_handler.go`)

**Problem:** Handlers register routes using patterns like `"POST /auth/register"`, but `http.ServeMux` only matches URL paths, not methods. This causes 404 errors for valid routes.

**Fix:** Change all `RegisterRoutes` signatures to accept `*httpserver.Server` instead of `*http.ServeMux`, then use `server.RegisterHandler("POST", "/auth/register", h.RegisterAPI)`.

### 2. User ID Type Inconsistency (HIGH PRIORITY)

**Problem:** The `auth` and `user` modules use `int` for user IDs, while the `post` module uses `string`.

**Locations:**
- `internal/modules/auth/domain/session.go` - `Session.UserID int`
- `internal/modules/post/domain/post.go` - `Post.UserID string`

**Impact:** This type mismatch prevents cross-module communication and will lead to compilation errors.

**Recommendation:** Standardize on `int` for user IDs across all modules to match the existing database schema.

### 3. Middleware Functions Are Placeholders (MEDIUM PRIORITY)

**Location:** `internal/platform/httpserver/middleware.go`

**Problem:** All middleware functions (`Recovery`, `Logger`, `CORS`, `RateLimit`) are empty placeholders that just call `next.ServeHTTP()`.

**Impact:**
- No panic recovery in production.
- No request logging.
- No CORS headers.
- No rate limiting protection.

---

## Module-specific Analysis

### `platform/httpserver`

#### Issues
*   **Middleware Not Implemented:** As mentioned in the critical issues, all middleware functions are placeholders.
*   **Middleware Registration Not Implemented:** The `RegisterMiddleware` function in `server.go` is a placeholder and does not do anything.
*   **Middleware Chain Not Applied:** The middleware chain is never applied to the router.
*   **Hardcoded Method Not Allowed Handling:** The `RegisterHandler` function has hardcoded logic for handling `MethodNotAllowed`.
*   **TLS Server Configuration Has Dead Code:** The TLS server is configured but has a hardcoded `&& false` preventing it from ever starting.

#### Recommendations
*   Implement the middleware functions.
*   Implement the `RegisterMiddleware` function to store middleware in a slice and chain them before serving.
*   Apply the middleware chain to the router.
*   Move the `MethodNotAllowed` handling to a separate middleware.
*   Remove the `&& false` from the TLS server configuration.

### `internal/modules/auth`

#### Strengths
*   Excellent hexagonal architecture.
*   Proper security with bcrypt password hashing and UUID session tokens.
*   Correct use of the dependency injection pattern.

#### Issues
*   **Incorrect Usage of `http.ServeMux`:** The `RegisterRoutes` function uses method and path in the pattern, which is not supported by `http.ServeMux`.
*   **Validator Usage in Domain:** The `Validate` method on the `Credentials` struct in the domain layer imports the `platform/validator` package, violating the dependency rule.
*   **Session ID/Token Confusion:** The session ID is set to the token value, which can be confusing.
*   **Missing IP/UserAgent Population:** The `IPAddress` and `UserAgent` fields of the session are never populated.
*   **Inconsistent Error Handling:** The HTTP handler has custom error functions instead of using the platform error system.
*   **Hardcoded Cookie Name:** The cookie name "session_token" is hardcoded.

#### Recommendations
*   Refactor `RegisterRoutes` to use `httpserver.Server.RegisterHandler`.
*   Move the validation logic from the domain layer to the application layer.
*   Use a separate UUID for the session ID.
*   Pass the IP address and user agent from the HTTP handler to the service.
*   Use the `internal/platform/errors` package for consistent error handling.
*   Define the cookie name as a constant.

### `internal/modules/post`

#### Status: ~20% Complete
*   The domain entities and ports are well-defined.
*   The hexagonal structure is correct.
*   The `PostService`, HTTP handlers, and repository are mostly placeholders.

#### Critical Issues
*   **Type Mismatch with User Module:** The `Post.UserID` is a `string`, but it should be an `int` to match the `user` module.

#### Recommendations
*   Change `Post.UserID` to `int`.
*   Implement the missing functionality in the service, handlers, and repository.
*   Add image upload handling.
*   Add input sanitization and error handling.

---

## Cross-Module Issues

*   **Inconsistent Error Handling:** Each module's HTTP adapter uses custom error functions instead of the platform error system.
*   **Missing Input Validation:** HTTP handlers don't consistently use the platform validator system.
*   **Cookie Security Configuration:** Cookie security flags are hardcoded instead of being configuration-driven.
*   **Missing CSRF Protection:** No CSRF protection for state-changing operations.

---

## Architecture Compliance Summary

*   **Hexagonal Architecture:** All modules follow the 4-layer structure correctly.
*   **Dependency Injection:** The unified `ServiceContainer` pattern is used consistently.
*   **SOLID Principles:** The project generally adheres to SOLID principles.
*   **Idiomatic Go:** The code uses the standard library and proper error handling patterns.

---

## Implementation Priority

### Immediate (Blocking Production)
1.  **Fix HTTP routing:** Change `RegisterRoutes` to use `httpserver.Server`.
2.  **Fix user ID types:** Standardize on `int` across all modules.
3.  **Implement middleware:** Implement `Recovery`, `Logger`, `CORS`, and `RateLimit` middleware.

### High Priority
1.  **Complete post module:** Implement all CRUD operations.
2.  **Standardize error handling:** Use the platform error system everywhere.
3.  **Add input validation:** Apply the validator in all HTTP adapters.
4.  **Implement authentication middleware:** Populate the request context consistently.

### Medium Priority
1.  **Add CSRF protection.**
2.  **Configure cookie security.**
3.  **Complete repository implementations.**
4.  **Add image upload handling.**

---

## Recommendations

1.  **Start with the routing fix.** This is blocking all endpoints from working.
2.  **Standardize types.** Fix the user ID inconsistency before implementing more features.
3.  **Implement middleware.** This is essential for production safety and observability.
4.  **Follow TDD.** Write tests as you complete the `post` module implementation.
5.  **Use platform services** for errors, validation, and configuration consistently.
