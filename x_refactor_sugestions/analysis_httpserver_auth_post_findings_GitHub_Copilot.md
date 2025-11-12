# Review: httpserver, auth module, post module

Reviewer: GitHub Copilot
Date: 2025-11-12

## Scope
- Inspected the platform HTTP server: `internal/platform/httpserver` (`server.go`, `middleware.go`, `middleware_test.go`).
- Inspected the `auth` module: all files under `internal/modules/auth` (ports, adapters, application, domain, sqlite adapter).
- Inspected the `post` module: ports, adapters, application, domain.
- Inspected DI/wiring files under `cmd/forum/wire` (`handlers.go`, `services.go`, `app.go`) to see how handlers and server are constructed.

Note: Per your instruction I did NOT change the codebase. This report lists concrete bugs, design issues, and minimal, safe fixes (patch suggestions) so you or I can apply them later.

## Quick status / progress update
- I read the target files and traced the main call paths (wire → initServer → httpserver.Server → handlers). Next: provide prioritized findings, recommended fixes, and short migration/implementation plan.

## High level summary
- The project follows the declared Hexagonal pattern and DI conventions. The `wire` package creates services and handlers consistently.
- There is a recurring mismatch between the `httpserver` API and how module HTTP adapters register routes: adapters call `(*http.ServeMux).HandleFunc()` using method+path strings like `"POST /auth/register"`. `http.ServeMux` matches by path only — this will make HTTP routing broken (handlers won't match requests as intended). The `httpserver` package provides `Server.RegisterHandler(method, path, handler)` which performs the method check, but it's not used by adapters or `wire`.
- Many HTTP handlers contain `TODO` placeholders (post handlers, some middleware). Several application-layer functions (post service CreatePost/UpdatePost/ListPosts) are not implemented.
- Type inconsistency: auth/user services use integer user IDs (int), but the post module domain uses `UserID string`. This cross-module inconsistency needs resolving (pick `int` or `string/UUID`).
- Minor issues in `httpserver.Server.Start()` (TLS start gate is disabled with `&& false`) and the startup behaviour is brittle (returns success after 100ms even when servers may fail later).

Below I list findings by priority, with suggested fixes and minimal patches you can apply.

---

## Findings (priority: HIGH)

1) Routing registration mismatch — handlers register method+path as pattern strings

Files: (examples)
- `internal/modules/auth/adapters/http_handler.go`
- `internal/modules/post/adapters/http_handler.go`
- All other modules' adapters that register routes using `HandleFunc("GET /path", handler)` style (search for `HandleFunc("GET ` or `HandleFunc("POST `)

Problem:
- `http.ServeMux.HandleFunc(pattern, handler)` expects `pattern` to be a URL path (e.g., "/auth/register"). The adapters use patterns like "POST /auth/register". That does not match incoming requests whose URL path is "/auth/register" and will result in a 404 for valid routes.
- The `httpserver.Server` exposes `RegisterHandler(method, path, handler)` which wraps method checking and is intended to be used by adapters or wire. But `wire.initServer` currently calls `handlers.X.RegisterRoutes(server.Router())` and passes `*http.ServeMux` directly.

Impact:
- Most API endpoints will not be reachable. Frontend pages may 404. Behavior is incorrect even though handlers are implemented.

Suggested fixes (two alternatives):

A) Preferred, minimal API-aligned fix: Change handler registration signatures to accept `*httpserver.Server` and call `server.RegisterHandler(method, path, handler)`.
- Change `RegisterRoutes(router *http.ServeMux)` to `RegisterRoutes(server *httpserver.Server)` in all module adapters.
- In each adapter call `server.RegisterHandler("POST", "/auth/register", h.RegisterAPI)` (and similarly for other routes).
- Update `cmd/forum/wire/initServer` to pass `server` instead of `server.Router()` when calling `handlers.X.RegisterRoutes(...)`.

B) Less invasive (but not recommended): Keep adapters signature but change patterns to path-only and perform method checks inside each handler (or wrap handler with method checking helper). This duplicates logic and is less consistent.

Why A is better:
- Uses the single source-of-truth `httpserver.Server.RegisterHandler` that already performs the method check and keeps handler code focused on behavior.

Minimal patch sketch (pseudo-code) — apply to every module adapter's `RegisterRoutes` and to `cmd/forum/wire/app.go`:

- Change signature (example):
  - from: `func (h *HTTPHandler) RegisterRoutes(router *http.ServeMux)`
  - to:   `func (h *HTTPHandler) RegisterRoutes(s *httpserver.Server)`

- Inside, register routes using server.RegisterHandler, e.g.:
  - `s.RegisterHandler("POST", "/auth/register", h.RegisterAPI)`
  - `s.RegisterHandler("GET", "/login", h.LoginPage)`

- In `cmd/forum/wire/app.go` replace:
  - `handlers.Auth.RegisterRoutes(server.Router())`
  - with: `handlers.Auth.RegisterRoutes(server)`

Notes: you will need to import `internal/platform/httpserver` in module adapters (adapter header comments must still be present). This is allowed — adapters are allowed to import platform packages. Keep imports minimal.

---

2) ID type inconsistency across modules (int vs string/UUID)

Files:
- `internal/modules/auth/application/service.go` — uses `userID int` for Register/Session.UserID int
- `internal/modules/post/domain/post.go` — Post.UserID is `string`

Problem:
- Modules communicate through service interfaces. `post` expects user IDs as strings (UUID), but the auth/user services currently use ints for user IDs. This will lead to compilation errors when you wire the services together or at runtime mismatch when building request contexts.

Impact:
- Prevents cross-module calls (e.g., Post service requiring a string userID while auth service returns int). It breaks the contract between modules.

Recommendation:
- Choose a single canonical ID type across modules. Two common approaches:
  - Use `int` (auto-increment integer) everywhere (simpler if the user table already uses integer IDs). Pros: easier SQL handling for SQLite. Cons: not globally unique across systems.
  - Use `string` (UUID) everywhere. Pros: globally unique, fits the session tokens already UUID-based. Cons: a bigger migration (users table and repositories must use string IDs).

Given the repository already uses `uuid` for session tokens, the project doc earlier recommended UUIDs for sessions but user entities may be int initially (migrations show user IDs?). Inspect `migrations/002_user_create_users.sql` to decide; but since I didn't change code, I recommend standardizing to `int` if the users migration uses integer primary key. If you prefer UUIDs, migrate DB and update user repository and services accordingly.

Minimal migration plan to keep ints (if DB already uses int):
- Update `post/domain.Post.UserID` to `int` to match `auth` and `user` modules.
- Update the `post` ports and service method signatures that reference `UserID string` to use `int`.
- Update code that constructs a post (adapters, templates) to pass integer user IDs.

If you want UUIDs instead, update the `auth` and `user` modules (DB schema, types, repositories) — bigger change.

---

3) Unused / half-enabled TLS logic and Start behaviour in `httpserver.Server`.

Files:
- `internal/platform/httpserver/server.go`

Problems:
- TLS server creation has a condition `if s.config.Security.TLSCertFile != "" && s.config.Security.TLSKeyFile != "" && false {` — the `&& false` guarantees TLS will never start. This looks like a leftover from debugging.
- `Start()` spawns goroutines to `ListenAndServe()` and waits 100ms for any error from `errChan` before returning nil. This means Start may return successfully while a server fails later, and the 100ms window is arbitrary and fragile.

Impact:
- Misleading startup behavior; TLS never starts even when configured. Start may return success while server failed.

Recommended fixes:
- Remove `&& false` from the TLS conditional.
- Improve Start to wait for an explicit ready condition or return immediately but propagate immediate Listen errors. A pragmatic approach: if ListenAndServe runs in goroutine, Start should return nil but produce logs; however to detect immediate bind errors, start synchronously or capture errors from ListenAndServe (e.g., try to Listen first with net.Listen and then serve).

Minimal patch sketch:
- Remove `&& false`.
- Replace the `select` with a more robust approach (optionally: return nil after starting goroutines, but log errors when they occur). Or attempt to Pre-bind address using `net.Listen` to detect error early.

---

## Findings (priority: MEDIUM)

4) Middleware: Authentication & Authorization are placeholders

Files:
- `internal/platform/httpserver/middleware.go`

Problem:
- `Authentication()` and `Authorization(requiredRole string)` are TODO stubs. Handlers currently read session cookie and call authService.ValidateSession themselves (e.g., in `post` HomePage). There is no centralized request context population with authenticated user info.

Recommendation:
- Implement Authentication middleware that reads `session_token` cookie, validates with auth service (via an injected interface — platform/httpserver currently has no access to services). Two approaches:
  - Keep platform middleware platform-agnostic: have Authentication middleware accept a callback or interface to validate tokens (e.g., `func Authentication(validate func(ctx context.Context, token string) (*auth.Session, error)) Middleware`). This avoids coupling platform to modules.
  - Or implement higher-level middleware in adapters/handlers (per-module), not in platform.

I recommend the first approach if you want a reusable middleware: `httpserver.Authentication(validateFn)` where `validateFn` is provided by `wire` (it will have access to services). That will keep `httpserver` platform-level but configurable by `wire`.

5) json request parsing in `auth` handler is strict about Content-Type

File: `internal/modules/auth/adapters/http_handler.go`

Problem:
- `parseJSON` requires `Content-Type` header to be exactly `application/json`. Many clients may also send `application/json; charset=utf-8` which will fail the exact equality check.

Fix:
- Use `strings.HasPrefix(r.Header.Get("Content-Type"), "application/json")` or `r.Header.Get("Content-Type")` check for prefix to allow extra params.

---

## Findings (priority: LOW)

6) Error handling and HTTP status choices

Examples:
- `auth` handler uses `http.StatusConflict` for any service error during Register. Domain errors such as validation vs database error should be mapped to appropriate statuses (400 vs 409 vs 500). Use `domain` errors to decide status codes.
- `writeJSON` and `writeError` functions log using `fmt.Printf` — better to use the project logger.

7) Response fields: In `auth` handler RegisterAPI returns `UserID int` but uses `userID` from service — ensure type matches other modules after ID unification.

8) Tests
- `internal/platform/httpserver/middleware_test.go` uses time.Sleep for rate limiter reset; tests may be slow but acceptable. The rate limiter uses `r.RemoteAddr` as key; in tests `RemoteAddr` may differ and leak across tests. Consider deriving client IP more robustly.

---

## Recommended immediate next steps (in order)

1. Fix routing registration (HIGH). Update adapters' `RegisterRoutes` signatures to accept `*httpserver.Server` and use `server.RegisterHandler(method, path, handler)`.
   - Update `cmd/forum/wire/app.go` to pass `server` instead of `server.Router()` when registering module routes.
   - This is a small, localized change across adapters and wire; performing it will make endpoints reachable.

2. Fix `Content-Type` checks in JSON parsing (MEDIUM): allow `application/json; charset=utf-8`.

3. Decide canonical ID type (int vs string UUID) and standardize across modules (HIGH). If you prefer minimal change, convert `post` module `UserID string` to `int` to match `auth`/`user` modules.

4. Remove `&& false` TLS short-circuit and make `Start()` behavior more robust (MEDIUM).

5. Implement Authentication middleware wiring (MEDIUM): provide a `validateFn` from `wire` into `httpserver.Authentication(validateFn)` so the platform middleware can populate request context with the authenticated user/session.

6. Implement remaining post service methods and post handlers (Create/Get/Update/Delete/List) (LOW → MEDIUM depending on priority). Add tests for these.

---

## Example concrete patches (apply these or similar)

NOTE: These are *suggested* changes. I did not modify files in this run. The patches below are minimal and focused on the most critical routing issue.

1) `cmd/forum/wire/app.go` — change route registration to pass the server

- Replace calls like:
  - `handlers.Auth.RegisterRoutes(server.Router())`
- With:
  - `handlers.Auth.RegisterRoutes(server)`

2) `internal/modules/auth/adapters/http_handler.go` — change signature and use server.RegisterHandler

- Replace:
  - `func (h *HTTPHandler) RegisterRoutes(router *http.ServeMux) { ... router.HandleFunc("POST /auth/register", h.RegisterAPI) ... }`
- With:
  - `func (h *HTTPHandler) RegisterRoutes(s *httpserver.Server) { s.RegisterHandler("POST", "/auth/register", h.RegisterAPI); ... }`

Be sure to import the platform type at top of adapter file:
```go
import (
    "forum/internal/platform/httpserver"
    // other imports
)
```

Repeat the same pattern in every module adapter (posts, comments, users, reaction, moderation, notification).

3) `internal/platform/httpserver/server.go` — remove TLS short-circuit

- Change:
  - `if s.tlsServer != nil && s.config.Security.TLSCertFile != "" && s.config.Security.TLSKeyFile != "" && false {`
- To:
  - `if s.tlsServer != nil && s.config.Security.TLSCertFile != "" && s.config.Security.TLSKeyFile != "" {`

Optionally, strengthen startup error reporting by pre-binding listen sockets.

4) `internal/modules/auth/adapters/http_handler.go` — relax Content-Type check in `parseJSON`

- Replace exact equality check with prefix check:
```go
ct := r.Header.Get("Content-Type")
if ct == "" || !strings.HasPrefix(ct, "application/json") {
    return fmt.Errorf("content type is not application/json")
}
```

Remember to add `import "strings"`.

---

## Implementation gaps left for developer to complete
- Full implementation of `post` service (CreatePost/UpdatePost/ListPosts), image validation and storage under `static/uploads/`, and category association.
- Implement `Authentication` middleware in a platform-agnostic, injectable way and wire it from `cmd/forum/wire` using the `AuthService` from `ServiceContainer`.
- Resolve ID type inconsistency across modules.
- Map domain errors to HTTP status codes centrally (helper function) and use project logger instead of `fmt.Printf` in handlers.
- Add unit and integration tests for auth endpoints and post endpoints.

---

## Suggested follow-up tasks (estimates)
- Fix routing registration and `wire` usage: 1–2 hours.
- Standardize ID types across modules: 2–6 hours (depends on choice and DB migration needs).
- Implement Authentication middleware and wire it: 1–3 hours.
- Implement post service + handlers (basic CRUD + image upload): 4–12 hours depending on image storage details and tests.

---

## Closing notes
- The most urgent, show-stopping problem is routing: adapters register wrong patterns which prevents endpoints from being reachable. Fixing the `RegisterRoutes` signatures (or changing the way handlers register routes) will make the existing handlers usable immediately.
- There are architectural choices to make (ID type). Pick one early and apply consistently.

If you'd like, I can now:
- Produce and apply the minimal patches to fix routing (I currently did not modify the repo because your top-line instruction said “Don't change the codebase”).
- Or implement the post service skeletons and wire an Authentication middleware that uses the `AuthService`.

Tell me which of the concrete patches above you want applied and I'll make the edits and run `go test ./...` to validate changes.


---

Report generated by GitHub Copilot
