# Suggestions for `httpserver` and `auth` modules

This document contains suggestions for improving the `platform/httpserver` and `internal/modules/auth` modules, based on an analysis of the code.

## `platform/httpserver`

### `middleware.go`

*   **Incomplete Middleware Implementations:** All middleware functions (`Recovery`, `Logger`, `CORS`, `RateLimit`, `Authentication`, `Authorization`) are placeholders. They need to be implemented to provide their respective functionalities.
*   **Missing Logger in Recovery Middleware:** The `Recovery` middleware should log the panic and the stack trace to help with debugging.
*   **CORS Configuration:** The `CORS` middleware should be configurable to allow specific origins, methods, and headers.
*   **Rate Limiting Strategy:** The `RateLimit` middleware should have a clear strategy for identifying clients (e.g., by IP address or API key) and for storing request counts (e.g., in-memory with a mutex, or using a Redis-backed store for distributed systems).

### `server.go`

*   **Hardcoded Method Not Allowed Handling:** The `RegisterHandler` function has hardcoded logic for handling `MethodNotAllowed`. This could be moved to a separate middleware to make the `RegisterHandler` function cleaner and more focused on registration.
*   **No way to unregister a handler:** The server does not provide a way to unregister a handler once it has been registered. This might be a problem in a dynamic environment.

## `internal/modules/auth`

### `adapters/http_handler.go`

*   **Incorrect Usage of `http.ServeMux`:** The `RegisterRoutes` function uses `router.HandleFunc("POST /auth/register", h.RegisterAPI)` which registers the handler for the path, but the method check is done inside the handler. This is not idiomatic and can be improved by using a router that supports HTTP method-based dispatch, or by creating a wrapper that handles method checking. The current implementation in `server.go` already handles this, so the method check inside the handler is redundant.
*   **Hardcoded Cookie Name:** The cookie name "session_token" is hardcoded in multiple places. It would be better to define it as a constant.
*   **Inconsistent Error Handling:** In `RegisterAPI`, `h.writeError(w, http.StatusConflict, err.Error())` is used, while in `LoginAPI`, `h.writeError(w, http.StatusUnauthorized, "Invalid email or password")` is used. It would be better to use the error from the service layer to provide more specific error messages, while also being careful not to leak internal implementation details.
*   **Missing CSRF Protection:** The handlers that perform state-changing actions (e.g., `RegisterAPI`, `LoginAPI`, `Logout`) are missing CSRF protection.
*   **JSON helper functions:** The `writeJSON`, `writeError`, and `parseJSON` helper functions are good, but they could be moved to a more central place (e.g., the `httpserver` platform package) to be reused by other HTTP handlers.

### `adapters/sqlite_session_repository.go`

*   **No transaction usage:** The repository methods that perform multiple database operations are not wrapped in a transaction. For example, if you were to perform multiple inserts or updates, you would want to do them in a transaction to ensure atomicity. For the current implementation, it is not a major issue, but it is a good practice to keep in mind.

### `application/service.go`

*   **Password validation:** The password validation is basic. It would be better to use a more robust password policy (e.g., checking for a mix of uppercase, lowercase, numbers, and special characters).
*   **Session Management:** The service deletes all existing sessions for a user upon login. This might not be the desired behavior if a user can be logged in from multiple devices. A better approach would be to allow multiple sessions per user and provide a way for the user to manage their sessions.
*   **IP Address and User Agent:** The `IPAddress` and `UserAgent` fields of the `Session` are not being set in the service. The comment says they will be set in the HTTP handler, but it would be better to pass them from the handler to the service so that the service is responsible for creating the complete `Session` object.

### `domain/session.go`

*   **Validator in Domain:** The `Validate` method on the `Credentials` struct uses the `platform/validator` package. This introduces a dependency from the domain layer to the platform layer, which violates the dependency rule of the Hexagonal Architecture. The domain should be self-contained and not depend on any other layer. Validation logic should be in the application layer or in the adapters.

## General Suggestions

*   **Logging:** The project has a logger, but it is not used consistently. It would be beneficial to add more logging to the application to help with debugging and monitoring.
*   **Testing:** The project has a `tests` directory, but there are no tests for the `auth` module. It is crucial to add unit and integration tests to ensure the correctness of the implementation.
*   **Configuration:** The session duration is hardcoded in the `NewService` function. It would be better to get this value from the configuration.
