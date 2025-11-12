# Middleware Guide

## Overview

This guide explains the middleware architecture in the forum application, including how to use built-in middleware, create custom middleware, and apply middleware at different levels (global, route-specific).

## Middleware Architecture

Middleware in our application follows the standard Go HTTP middleware pattern:

```go
type Middleware func(http.Handler) http.Handler
```

Middleware wraps HTTP handlers to add cross-cutting concerns like logging, authentication, authorization, rate limiting, etc.

## Built-in Middleware

### Global Middleware (Applied to All Routes)

These middleware are registered in `cmd/forum/wire/app.go` and execute for every request:

#### 1. Recovery Middleware
Catches panics and returns a 500 error instead of crashing the server.

```go
server.RegisterMiddleware(httpserver.Recovery())
```

**Features:**
- Logs panic with stack trace
- Returns `{"error":"Internal server error"}` JSON response
- Prevents server crashes

#### 2. Logger Middleware
Logs all HTTP requests with timing information.

```go
server.RegisterMiddleware(httpserver.Logger())
```

**Logs:**
- HTTP method and path
- Status code
- Request duration
- Client IP address

**Example log:**
```
GET /api/posts 200 45.2ms 192.168.1.1
```

#### 3. CORS Middleware
Adds CORS headers for cross-origin requests.

```go
server.RegisterMiddleware(httpserver.CORS([]string{"*"}))
```

**Headers added:**
- `Access-Control-Allow-Origin`
- `Access-Control-Allow-Methods`
- `Access-Control-Allow-Headers`
- `Access-Control-Allow-Credentials`

**Configuration:**
- Pass `[]string{"*"}` for all origins (development)
- Pass specific origins in production: `[]string{"https://example.com"}`

#### 4. RateLimit Middleware
Limits requests per IP address to prevent abuse.

```go
server.RegisterMiddleware(httpserver.RateLimit(
    cfg.Security.RateLimitRequests,  // e.g., 100
    int(cfg.Security.RateLimitWindow.Seconds()),  // e.g., 60 seconds
))
```

**Features:**
- Token bucket algorithm
- Per-IP tracking
- Automatic cleanup of expired entries
- Returns `429 Too Many Requests` when limit exceeded

**Default limits:**
- 100 requests per 60 seconds per IP

#### 5. Authentication Middleware
Validates session tokens and populates request context with user info.

```go
authProvider := authAdapters.NewAuthProvider(services.Auth(), services.User())
server.RegisterMiddleware(httpserver.Authentication(authProvider))
```

**Behavior:**
- Reads `session_token` cookie
- Validates token via `AuthenticationProvider`
- Adds user info to request context if valid
- Continues as guest if no valid session
- Clears invalid cookies automatically

**Context data added:**
```go
userInfo := map[string]interface{}{
    "id":       userID,
    "username": username,
    "email":    email,
    "role":     role,
}
```

**Access user in handlers:**
```go
type contextKey string
const userKey contextKey = "user"

userVal := r.Context().Value(userKey)
if userVal != nil {
    userInfo := userVal.(map[string]interface{})
    userID := userInfo["id"].(int)
    username := userInfo["username"].(string)
    // ...
}
```

## Route-Specific Middleware

### Using RegisterHandler with Middleware

You can apply middleware to specific routes only:

```go
// Register handler with route-specific middleware
server.RegisterHandler(
    http.MethodPost,
    "/api/posts",
    handler.CreatePost,
    httpserver.RequireAuth(),  // Only authenticated users
    httpserver.Authorization("user", "moderator", "admin"),  // Specific roles
)
```

### RequireAuth Middleware

Ensures the request has a valid authenticated user. Returns `401 Unauthorized` if not.

```go
httpserver.RequireAuth()
```

**Use cases:**
- Creating posts
- Commenting
- Liking/disliking content
- Updating own profile

**Example:**
```go
server.RegisterHandler(
    http.MethodPost,
    "/api/comments",
    handler.CreateComment,
    httpserver.RequireAuth(),  // Must be logged in
)
```

### Authorization Middleware

Checks if the authenticated user has one of the required roles. Returns `403 Forbidden` if not.

```go
httpserver.Authorization("admin", "moderator")
```

**Roles in system:**
- `guest` - Not authenticated
- `user` - Regular authenticated user
- `moderator` - Can moderate content
- `admin` - Full system access

**Use cases:**
- Admin-only endpoints
- Moderator actions (delete posts, ban users)
- Role-based content access

**Example:**
```go
server.RegisterHandler(
    http.MethodDelete,
    "/api/posts/{id}",
    handler.DeletePost,
    httpserver.RequireAuth(),
    httpserver.Authorization("admin", "moderator"),  // Only admins/moderators
)
```

## Middleware Execution Order

### Global Middleware Chain

Middleware executes in the order it's registered:

```
Request
  ↓
Recovery (catches panics)
  ↓
Logger (logs request)
  ↓
CORS (adds headers)
  ↓
RateLimit (checks limits)
  ↓
Authentication (validates session, adds user to context)
  ↓
Handler (your route handler)
  ↓
Response
```

### Route-Specific Middleware

Route-specific middleware wraps the handler AFTER global middleware:

```
Request
  ↓
[Global Middleware Chain]
  ↓
RequireAuth (route-specific)
  ↓
Authorization (route-specific)
  ↓
Handler
  ↓
Response
```

## Creating Custom Middleware

### Basic Pattern

```go
func MyMiddleware() Middleware {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            // Before handler
            // ... your logic here ...
            
            // Call next handler
            next.ServeHTTP(w, r)
            
            // After handler
            // ... cleanup or response modification ...
        })
    }
}
```

### Example: CSRF Protection Middleware

```go
func CSRF(tokenStore CSRFTokenStore) Middleware {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            // Skip GET requests
            if r.Method == http.MethodGet {
                next.ServeHTTP(w, r)
                return
            }
            
            // Get token from header
            token := r.Header.Get("X-CSRF-Token")
            if token == "" {
                w.WriteHeader(http.StatusForbidden)
                fmt.Fprintf(w, `{"error":"CSRF token required"}`)
                return
            }
            
            // Validate token
            if !tokenStore.Validate(token) {
                w.WriteHeader(http.StatusForbidden)
                fmt.Fprintf(w, `{"error":"Invalid CSRF token"}`)
                return
            }
            
            next.ServeHTTP(w, r)
        })
    }
}
```

### Example: Request Timeout Middleware

```go
func Timeout(duration time.Duration) Middleware {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            ctx, cancel := context.WithTimeout(r.Context(), duration)
            defer cancel()
            
            // Create new request with timeout context
            r = r.WithContext(ctx)
            
            next.ServeHTTP(w, r)
        })
    }
}
```

## Middleware Chaining

### Chain Multiple Middleware

Use the `Chain` helper to combine middleware:

```go
combined := httpserver.Chain(
    httpserver.RequireAuth(),
    httpserver.Authorization("admin"),
    MyCustomMiddleware(),
)

server.RegisterHandler(http.MethodPost, "/api/admin/users", handler.CreateUser, combined)
```

### Conditional Middleware

Apply middleware conditionally based on request:

```go
func ConditionalAuth(condition func(*http.Request) bool) Middleware {
    auth := httpserver.RequireAuth()
    
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            if condition(r) {
                auth(next).ServeHTTP(w, r)
            } else {
                next.ServeHTTP(w, r)
            }
        })
    }
}
```

## Authentication Provider Pattern

The authentication middleware uses a provider interface for flexibility:

```go
type AuthenticationProvider interface {
    ValidateSessionToken(ctx context.Context, token string) (userID int, username, email string, role string, err error)
}
```

### Implementation

The `AuthProvider` adapter implements this interface:

```go
// internal/modules/auth/adapters/auth_provider.go
type AuthProvider struct {
    authService ports.AuthService
    userService userPorts.UserService
}

func (p *AuthProvider) ValidateSessionToken(ctx context.Context, token string) (userID int, username, email string, role string, err error) {
    // Validate session
    session, err := p.authService.ValidateSession(ctx, token)
    if err != nil {
        return 0, "", "", "", err
    }
    
    // Get user details
    user, err := p.userService.GetByID(ctx, session.UserID)
    if err != nil {
        return 0, "", "", "", err
    }
    
    return user.ID, user.Username, user.Email, string(user.Role), nil
}
```

### Why Provider Pattern?

- **Decoupling**: Middleware doesn't depend on specific service implementations
- **Testability**: Easy to mock for tests
- **Flexibility**: Can swap authentication mechanisms without changing middleware

## Best Practices

### 1. Order Matters

Place middleware in logical order:
- Recovery first (catches all panics)
- Logging early (captures all requests)
- Authentication before authorization
- Authorization before business logic

### 2. Keep Middleware Focused

Each middleware should do one thing well:
- ✅ Authentication middleware validates sessions
- ✅ Authorization middleware checks roles
- ❌ Don't combine unrelated concerns

### 3. Handle Errors Gracefully

Always return appropriate HTTP status codes:
```go
if err != nil {
    w.WriteHeader(http.StatusInternalServerError)
    fmt.Fprintf(w, `{"error":"Internal error"}`)
    return
}
```

### 4. Don't Modify Requests Unnecessarily

Only modify context or headers when needed. Don't mutate request body.

### 5. Use Context for Request-Scoped Data

Store request-scoped data in context:
```go
ctx := context.WithValue(r.Context(), userKey, userInfo)
r = r.WithContext(ctx)
```

### 6. Performance Considerations

- Avoid expensive operations in global middleware
- Use caching where appropriate (rate limiting uses in-memory cache)
- Clean up resources in defer blocks

## Testing Middleware

### Unit Test Example

```go
func TestRequireAuthMiddleware(t *testing.T) {
    handler := httpserver.RequireAuth()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
    }))
    
    // Test without authentication
    req := httptest.NewRequest(http.MethodGet, "/", nil)
    w := httptest.NewRecorder()
    handler.ServeHTTP(w, req)
    
    if w.Code != http.StatusUnauthorized {
        t.Errorf("Expected 401, got %d", w.Code)
    }
    
    // Test with authentication
    ctx := context.WithValue(req.Context(), userKey, map[string]interface{}{"id": 1})
    req = req.WithContext(ctx)
    w = httptest.NewRecorder()
    handler.ServeHTTP(w, req)
    
    if w.Code != http.StatusOK {
        t.Errorf("Expected 200, got %d", w.Code)
    }
}
```

## Common Patterns

### Protecting API Endpoints

```go
// Public endpoint (no middleware)
server.RegisterHandler(http.MethodGet, "/api/posts", handler.ListPosts)

// Authenticated endpoint
server.RegisterHandler(
    http.MethodPost,
    "/api/posts",
    handler.CreatePost,
    httpserver.RequireAuth(),
)

// Admin-only endpoint
server.RegisterHandler(
    http.MethodDelete,
    "/api/users/{id}",
    handler.DeleteUser,
    httpserver.RequireAuth(),
    httpserver.Authorization("admin"),
)
```

### Mixed Access Patterns

```go
// Handler that behaves differently for authenticated users
func (h *PostHandler) GetPost(w http.ResponseWriter, r *http.Request) {
    // Get post data (public)
    post := h.getPostData(r)
    
    // Check if user is authenticated
    if user := views.GetUser(r.Context()); user != nil {
        // Add personalized data (reactions, bookmarks, etc.)
        post.UserReaction = h.getUserReaction(user.ID, post.ID)
        post.IsBookmarked = h.isBookmarked(user.ID, post.ID)
    }
    
    h.writeJSON(w, http.StatusOK, post)
}
```

## Summary

- **Global middleware**: Applied to all routes (recovery, logging, CORS, rate limiting, authentication)
- **Route-specific middleware**: Applied to individual routes (require auth, authorization)
- **Middleware order**: Executes in registration order
- **Custom middleware**: Follow the `func(http.Handler) http.Handler` pattern
- **Testing**: Use `httptest` package for testing middleware
- **Best practices**: Keep focused, handle errors, use context for data

## See Also

- `internal/platform/httpserver/middleware.go` - Middleware implementations
- `internal/platform/httpserver/server.go` - Server and route registration
- `cmd/forum/wire/app.go` - Middleware configuration
- `internal/views/context.go` - Context helpers for user data
