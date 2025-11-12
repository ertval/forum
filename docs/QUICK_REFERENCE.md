# Quick Reference: Middleware & Handler Patterns

## Handler Architecture

### API Handlers (JSON Responses)

**Location**: `internal/modules/{module}/adapters/api_handler.go`

**Pattern**:
```go
type APIHandler struct {
    service ports.Service
}

type ServiceContainer interface {
    {Module}() ports.Service
}

func NewAPIHandler(services ServiceContainer) *APIHandler {
    return &APIHandler{service: services.{Module}()}
}

func (h *APIHandler) RegisterRoutes(router *http.ServeMux) {
    router.HandleFunc("/api/{module}/resource", h.Handler)
}
```

**Routes**: `/api/*`  
**Response**: JSON  
**Use**: Backend endpoints for JavaScript/mobile apps

### Page Handlers (HTML Responses)

**Location**: `internal/views/{module}_pages.go`

**Pattern**:
```go
type {Module}Pages struct {
    service   ports.Service
    templates *template.Template
}

func New{Module}Pages(service ports.Service, templates *template.Template) *{Module}Pages {
    return &{Module}Pages{service: service, templates: templates}
}

func (h *{Module}Pages) RegisterRoutes(router *http.ServeMux) {
    router.HandleFunc("/{module}/page", h.PageHandler)
}
```

**Routes**: `/*` (root level)  
**Response**: HTML  
**Use**: Server-side rendered pages

## Middleware Quick Reference

### Global Middleware (All Routes)

Applied in `cmd/forum/wire/app.go`:

```go
server.RegisterMiddleware(httpserver.Recovery())       // 1. Panic recovery
server.RegisterMiddleware(httpserver.Logger())         // 2. Request logging
server.RegisterMiddleware(httpserver.CORS([]string{"*"})) // 3. CORS headers
server.RegisterMiddleware(httpserver.RateLimit(100, 60))  // 4. Rate limiting
server.RegisterMiddleware(httpserver.Authentication(authProvider)) // 5. Session validation
```

### Route-Specific Middleware

**RequireAuth** - Must be logged in:
```go
server.RegisterHandler(
    http.MethodPost,
    "/api/posts",
    handler.CreatePost,
    httpserver.RequireAuth(),  // Returns 401 if not authenticated
)
```

**Authorization** - Must have specific role:
```go
server.RegisterHandler(
    http.MethodDelete,
    "/api/users/{id}",
    handler.DeleteUser,
    httpserver.RequireAuth(),
    httpserver.Authorization("admin"),  // Returns 403 if not admin
)
```

**Multiple roles**:
```go
httpserver.Authorization("admin", "moderator")  // Any of these roles
```

**Combine multiple middleware**:
```go
server.RegisterHandler(
    method,
    path,
    handler,
    httpserver.RequireAuth(),
    httpserver.Authorization("admin"),
    CustomMiddleware(),  // Your custom middleware
)
```

## User Context Access

### In Handlers

```go
func (h *Handler) SomeHandler(w http.ResponseWriter, r *http.Request) {
    // Get user from context (set by Authentication middleware)
    type contextKey string
    const userKey contextKey = "user"
    
    userVal := r.Context().Value(userKey)
    if userVal != nil {
        userInfo := userVal.(map[string]interface{})
        userID := userInfo["id"].(int)
        username := userInfo["username"].(string)
        email := userInfo["email"].(string)
        role := userInfo["role"].(string)
        
        // Use user info...
    } else {
        // Guest user (not authenticated)
    }
}
```

### In Views Package

```go
import "forum/internal/views"

func (h *PageHandler) SomePageHandler(w http.ResponseWriter, r *http.Request) {
    // Helper functions
    user := views.GetUser(r.Context())
    if views.IsAuthenticated(r.Context()) {
        // User is logged in
        username := user.Username
        // ...
    }
}
```

## Session Management

### Session Structure

```go
type Session struct {
    ID        int       // Auto-increment (internal, NOT in cookie)
    UserID    int       // FK to users table
    Token     string    // UUID (external, in cookie)
    ExpiresAt time.Time
    CreatedAt time.Time
    IPAddress string
    UserAgent string
}
```

**Cookie name**: `session_token`  
**Cookie value**: UUID token (NOT the ID)  
**Cookie flags**: HttpOnly, Secure (in production), SameSite=Lax

### Creating Sessions

```go
// In service layer
session := &domain.Session{
    UserID:    user.ID,
    Token:     generateUUID(),  // Generate UUID
    ExpiresAt: time.Now().Add(24 * time.Hour),
    CreatedAt: time.Now(),
    IPAddress: getClientIP(r),
    UserAgent: r.UserAgent(),
}

// ID is set by repository after insert
err := repo.Create(ctx, session)
// session.ID is now populated with auto-generated integer
```

### Validating Sessions

```go
// In middleware or handler
cookie, err := r.Cookie("session_token")
if err != nil {
    // No session cookie
    return
}

session, err := authService.ValidateSession(ctx, cookie.Value)
if err != nil {
    // Invalid or expired session
    return
}

// Session is valid, use session.UserID
```

## Wire Package Patterns

### Adding a Service

**File**: `cmd/forum/wire/services.go`

```go
// 1. Add field to ServiceContainer
type ServiceContainer struct {
    // ... existing
    newService newPorts.Service  // lowercase
}

// 2. Add accessor method
func (sc *ServiceContainer) NewService() newPorts.Service {
    return sc.newService
}

// 3. Initialize in initServices
func initServices(repos *Repositories, sessionDuration time.Duration) *ServiceContainer {
    return &ServiceContainer{
        // ... existing
        newService: newApp.NewService(repos.New),
    }
}
```

### Adding API Handler

**File**: `cmd/forum/wire/handlers.go`

```go
// 1. Add to Handlers struct
type Handlers struct {
    // ... existing
    NewAPI *newAdapters.APIHandler
}

// 2. Initialize in initHandlers
func initHandlers(services *ServiceContainer) *Handlers {
    return &Handlers{
        // ... existing
        NewAPI: newAdapters.NewAPIHandler(services),
    }
}
```

### Adding Page Handler

**File**: `cmd/forum/wire/handlers.go`

```go
// 1. Add to Handlers struct
type Handlers struct {
    // ... existing
    NewPages *views.NewPages
}

// 2. Initialize in initHandlers
func initHandlers(services *ServiceContainer) *Handlers {
    templates := parseTemplates()
    return &Handlers{
        // ... existing
        NewPages: views.NewNewPages(services.New(), templates),
    }
}
```

### Registering Routes

**File**: `cmd/forum/wire/app.go`

```go
func initServer(...) *httpserver.Server {
    // ... create server and middleware
    
    // Register API routes
    handlers.NewAPI.RegisterRoutes(server.Router())
    
    // Register page routes
    handlers.NewPages.RegisterRoutes(server.Router())
    
    return server
}
```

## Common Patterns

### Public Endpoint (No Auth)
```go
server.RegisterHandler(http.MethodGet, "/api/posts", handler.ListPosts)
```

### Protected Endpoint (Auth Required)
```go
server.RegisterHandler(
    http.MethodPost,
    "/api/posts",
    handler.CreatePost,
    httpserver.RequireAuth(),
)
```

### Admin-Only Endpoint
```go
server.RegisterHandler(
    http.MethodDelete,
    "/api/users/{id}",
    handler.DeleteUser,
    httpserver.RequireAuth(),
    httpserver.Authorization("admin"),
)
```

### Moderator or Admin
```go
server.RegisterHandler(
    http.MethodDelete,
    "/api/posts/{id}",
    handler.DeletePost,
    httpserver.RequireAuth(),
    httpserver.Authorization("admin", "moderator"),
)
```

### Mixed Access (Different Behavior for Authenticated Users)
```go
// No middleware - handle both cases in handler
server.RegisterHandler(http.MethodGet, "/api/posts/{id}", handler.GetPost)

func (h *Handler) GetPost(w http.ResponseWriter, r *http.Request) {
    post := h.getPost(id)
    
    // Check if authenticated
    if user := getUser(r.Context()); user != nil {
        // Add personalized data
        post.UserReaction = h.getReaction(user.ID, post.ID)
    }
    
    h.writeJSON(w, http.StatusOK, post)
}
```

## Error Responses

### Middleware Error Responses

```go
// 401 Unauthorized (RequireAuth)
{"error": "Authentication required"}

// 403 Forbidden (Authorization)
{"error": "Insufficient permissions"}

// 429 Too Many Requests (RateLimit)
{"error": "Rate limit exceeded"}

// 500 Internal Server Error (Recovery)
{"error": "Internal server error"}
```

### Handler Error Responses

Use platform errors:
```go
import platformErrors "forum/internal/platform/errors"

// Bad request
h.writeError(w, platformErrors.New(platformErrors.ErrCodeBadRequest, "Invalid input"))

// Unauthorized
h.writeError(w, platformErrors.New(platformErrors.ErrCodeUnauthorized, "Invalid credentials"))

// Forbidden
h.writeError(w, platformErrors.New(platformErrors.ErrCodeForbidden, "Access denied"))

// Not found
h.writeError(w, platformErrors.New(platformErrors.ErrCodeNotFound, "Resource not found"))

// Conflict
h.writeError(w, platformErrors.New(platformErrors.ErrCodeConflict, "Already exists"))

// Internal error
h.writeError(w, platformErrors.Wrap(err, platformErrors.ErrCodeInternal, "Operation failed"))
```

## Testing Patterns

### Test API Handler
```go
func TestCreatePost(t *testing.T) {
    // Create mock container
    mockServices := &mockServiceContainer{
        postService: &mockPostService{},
    }
    
    handler := NewAPIHandler(mockServices)
    
    // Create test request
    body := `{"title":"Test","content":"Content"}`
    req := httptest.NewRequest(http.MethodPost, "/api/posts", strings.NewReader(body))
    req.Header.Set("Content-Type", "application/json")
    
    // Add authenticated user to context
    ctx := context.WithValue(req.Context(), userKey, userInfo)
    req = req.WithContext(ctx)
    
    w := httptest.NewRecorder()
    handler.CreatePost(w, req)
    
    assert.Equal(t, http.StatusCreated, w.Code)
}
```

### Test Middleware
```go
func TestRequireAuth(t *testing.T) {
    handler := httpserver.RequireAuth()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
    }))
    
    // Test without auth
    req := httptest.NewRequest(http.MethodGet, "/", nil)
    w := httptest.NewRecorder()
    handler.ServeHTTP(w, req)
    assert.Equal(t, http.StatusUnauthorized, w.Code)
    
    // Test with auth
    ctx := context.WithValue(req.Context(), userKey, userInfo)
    req = req.WithContext(ctx)
    w = httptest.NewRecorder()
    handler.ServeHTTP(w, req)
    assert.Equal(t, http.StatusOK, w.Code)
}
```

## Files to Reference

- **Middleware**: `internal/platform/httpserver/middleware.go`
- **Server**: `internal/platform/httpserver/server.go`
- **Wire App**: `cmd/forum/wire/app.go`
- **Wire Handlers**: `cmd/forum/wire/handlers.go`
- **Wire Services**: `cmd/forum/wire/services.go`
- **Context Helpers**: `internal/views/context.go`
- **Auth Provider**: `internal/modules/auth/adapters/auth_provider.go`

## Full Documentation

- **Architecture**: `docs/ARCHITECTURE.md`
- **Middleware Guide**: `docs/MIDDLEWARE_GUIDE.md`
- **DI Pattern**: `docs/UNIFIED_DI_PATTERN.md`
- **Session Architecture**: `docs/SESSION_ARCHITECTURE.md`
- **Implementation Summary**: `docs/IMPLEMENTATION_SUMMARY_Nov2025.md`

---

**Quick Tip**: Copy this file to your editor for easy reference while coding!
