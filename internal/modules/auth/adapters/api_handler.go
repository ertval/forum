// INPUT ADAPTER - API Handler
// Package adapters implements the HTTP API handlers for authentication endpoints.
// This adapter translates HTTP API requests into service calls.
package adapters

import (
	"encoding/json"
	"errors"
	"fmt"
	"forum/internal/modules/auth/domain"
	"forum/internal/modules/auth/ports"
	platformErrors "forum/internal/platform/errors"
	"net/http"
	"time"
)

// APIHandler handles HTTP API requests for authentication.
// It receives HTTP requests, validates input, calls the service, and returns JSON responses.
type APIHandler struct {
	authService ports.AuthService
}

// ServiceContainer defines the minimal interface needed by this handler.
type ServiceContainer interface {
	Auth() ports.AuthService
}

// NewAPIHandler creates a new HTTP API handler for authentication.
func NewAPIHandler(services ServiceContainer) *APIHandler {
	return &APIHandler{
		authService: services.Auth(),
	}
}

// RegisterRoutes registers all authentication API routes.
func (h *APIHandler) RegisterRoutes(router *http.ServeMux) {
	router.HandleFunc("/api/auth/register", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.Register(w, r)
	})

	router.HandleFunc("/api/auth/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.Login(w, r)
	})

	router.HandleFunc("/api/auth/logout", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.Logout(w, r)
	})

	router.HandleFunc("/api/auth/session", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.GetSession(w, r)
	})
}

// Register handles user registration API requests.
func (h *APIHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := h.parseJSON(r, &req); err != nil {
		h.writeError(w, platformErrors.Wrap(err, platformErrors.ErrCodeBadRequest, "Invalid request body"))
		return
	}

	// Extract IP address and user agent from request
	ipAddress := h.getClientIP(r)
	userAgent := r.UserAgent()

	// Call the service to register the user
	userID, session, err := h.authService.Register(r.Context(), req.Email, req.Username, req.Password, ipAddress, userAgent)
	if err != nil {
		// Map domain errors to platform errors
		var platformErr error
		if errors.Is(err, domain.ErrUserAlreadyExists) {
			platformErr = platformErrors.Wrap(err, platformErrors.ErrCodeConflict, "User already exists")
		} else if errors.Is(err, domain.ErrInvalidEmail) || errors.Is(err, domain.ErrInvalidUsername) || errors.Is(err, domain.ErrWeakPassword) {
			platformErr = platformErrors.Wrap(err, platformErrors.ErrCodeValidation, err.Error())
		} else {
			platformErr = platformErrors.Wrap(err, platformErrors.ErrCodeInternal, "Failed to register user")
		}
		h.writeError(w, platformErr)
		return
	}

	// Set the session cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    session.Token,
		Path:     "/",
		Expires:  session.ExpiresAt,
		HttpOnly: true,
		Secure:   false, // Set to true in production with HTTPS
		SameSite: http.SameSiteLaxMode,
	})

	// Return success response
	resp := struct {
		UserID int    `json:"user_id"`
		Email  string `json:"email"`
		Token  string `json:"token"`
	}{
		UserID: userID,
		Email:  req.Email,
		Token:  session.Token,
	}

	h.writeJSON(w, http.StatusCreated, resp)
}

// Login handles user login API requests.
func (h *APIHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := h.parseJSON(r, &req); err != nil {
		h.writeError(w, platformErrors.Wrap(err, platformErrors.ErrCodeBadRequest, "Invalid request body"))
		return
	}

	// Extract IP address and user agent from request
	ipAddress := h.getClientIP(r)
	userAgent := r.UserAgent()

	// Call the service to login the user
	session, err := h.authService.Login(r.Context(), req.Email, req.Password, ipAddress, userAgent)
	if err != nil {
		// Map domain errors to platform errors
		if errors.Is(err, domain.ErrInvalidCredentials) {
			h.writeError(w, platformErrors.Wrap(err, platformErrors.ErrCodeUnauthorized, "Invalid email or password"))
		} else {
			h.writeError(w, platformErrors.Wrap(err, platformErrors.ErrCodeInternal, "Failed to login"))
		}
		return
	}

	// Set the session cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    session.Token,
		Path:     "/",
		Expires:  session.ExpiresAt,
		HttpOnly: true,
		Secure:   false, // Set to true in production with HTTPS
		SameSite: http.SameSiteLaxMode,
	})

	// Return success response
	resp := struct {
		UserID int    `json:"user_id"`
		Email  string `json:"email"`
		Token  string `json:"token"`
	}{
		UserID: session.UserID,
		Email:  req.Email,
		Token:  session.Token,
	}

	h.writeJSON(w, http.StatusOK, resp)
}

// Logout handles user logout requests.
func (h *APIHandler) Logout(w http.ResponseWriter, r *http.Request) {
	// Get session token from cookie
	cookie, err := r.Cookie("session_token")
	if err != nil {
		h.writeError(w, platformErrors.Wrap(err, platformErrors.ErrCodeBadRequest, "No session token found"))
		return
	}

	// Call the service to logout the user
	err = h.authService.Logout(r.Context(), cookie.Value)
	if err != nil {
		h.writeError(w, platformErrors.Wrap(err, platformErrors.ErrCodeInternal, "Failed to logout"))
		return
	}

	// Clear the session cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1, // Delete the cookie
		HttpOnly: true,
		Secure:   false, // Set to true in production with HTTPS
		SameSite: http.SameSiteLaxMode,
	})

	// Return success response
	h.writeJSON(w, http.StatusOK, struct {
		Message string `json:"message"`
	}{
		Message: "Successfully logged out",
	})
}

// GetSession retrieves the current session information.
func (h *APIHandler) GetSession(w http.ResponseWriter, r *http.Request) {
	// Get session token from cookie
	cookie, err := r.Cookie("session_token")
	if err != nil {
		h.writeError(w, platformErrors.Wrap(err, platformErrors.ErrCodeUnauthorized, "No session token found"))
		return
	}

	// Call the service to validate the session
	session, err := h.authService.ValidateSession(r.Context(), cookie.Value)
	if err != nil {
		// Map domain errors to platform errors
		if errors.Is(err, domain.ErrSessionExpired) || errors.Is(err, domain.ErrInvalidSession) {
			h.writeError(w, platformErrors.Wrap(err, platformErrors.ErrCodeUnauthorized, "Invalid or expired session"))
		} else {
			h.writeError(w, platformErrors.Wrap(err, platformErrors.ErrCodeInternal, "Failed to validate session"))
		}
		return
	}

	// Return session info
	resp := struct {
		UserID    int       `json:"user_id"`
		Token     string    `json:"token"`
		ExpiresAt time.Time `json:"expires_at"`
	}{
		UserID:    session.UserID,
		Token:     session.Token,
		ExpiresAt: session.ExpiresAt,
	}

	h.writeJSON(w, http.StatusOK, resp)
}

// writeJSON writes a JSON response.
func (h *APIHandler) writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		// Log the error, but don't send it to the client
		fmt.Printf("Error encoding JSON response: %v\n", err)
	}
}

// writeError writes an error response using the platform error system.
func (h *APIHandler) writeError(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")

	status := platformErrors.HTTPStatus(err)
	w.WriteHeader(status)

	errResp := platformErrors.ToHTTPResponse(err)
	if encErr := json.NewEncoder(w).Encode(errResp); encErr != nil {
		// Log the error, but don't send it to the client
		fmt.Printf("Error encoding error response: %v\n", encErr)
	}
}

// parseJSON parses JSON request body.
func (h *APIHandler) parseJSON(r *http.Request, v interface{}) error {
	// Check if content type is JSON
	if r.Header.Get("Content-Type") != "application/json" {
		return fmt.Errorf("content type is not application/json")
	}

	// Decode the JSON
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields() // This makes parsing stricter

	return decoder.Decode(v)
}

// getClientIP extracts the client IP address from the request.
func (h *APIHandler) getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header (used by proxies/load balancers)
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		// X-Forwarded-For can contain multiple IPs, take the first one
		if idx := len(xff); idx > 0 {
			if commaIdx := 0; commaIdx < idx {
				for i, c := range xff {
					if c == ',' {
						return xff[:i]
					}
				}
				return xff
			}
		}
	}

	// Check X-Real-IP header (used by some proxies)
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}

	// Fall back to RemoteAddr (may include port)
	return r.RemoteAddr
}
