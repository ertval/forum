// INPUT ADAPTER - HTTP Handler
// Package adapters implements the HTTP handlers for authentication endpoints.
// This adapter translates HTTP requests into service calls.
package adapters

import (
	"encoding/json"
	"errors"
	"fmt"
	"forum/internal/modules/auth/domain"
	"forum/internal/modules/auth/ports"
	platformErrors "forum/internal/platform/errors"
	"html/template"
	"net/http"
	"time"
)

// HTTPHandler handles HTTP requests for authentication.
// It receives HTTP requests, validates input, calls the service, and returns responses.
type HTTPHandler struct {
	authService ports.AuthService
	templates   *template.Template
}

// ServiceContainer defines the minimal interface needed by this handler.
// This allows the handler to receive all services but only use what it needs.
type ServiceContainer interface {
	Auth() ports.AuthService
}

// NewHTTPHandler creates a new HTTP handler for authentication with unified dependency injection.
func NewHTTPHandler(services ServiceContainer, templates *template.Template) *HTTPHandler {
	return &HTTPHandler{
		authService: services.Auth(),
		templates:   templates,
	}
}

// RegisterRoutes registers all authentication routes with the server.
func (h *HTTPHandler) RegisterRoutes(server interface{}) {
	// Type assert to get the router - supports both *httpserver.Server and *http.ServeMux
	var router *http.ServeMux

	type serverWithRouter interface {
		Router() *http.ServeMux
	}

	if s, ok := server.(serverWithRouter); ok {
		router = s.Router()
	} else if r, ok := server.(*http.ServeMux); ok {
		router = r
	} else {
		panic("RegisterRoutes requires *httpserver.Server or *http.ServeMux")
	}

	// API routes
	router.HandleFunc("/auth/register", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.RegisterAPI(w, r)
	})

	router.HandleFunc("/auth/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.LoginAPI(w, r)
	})

	router.HandleFunc("/auth/logout", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.Logout(w, r)
	})

	router.HandleFunc("/auth/session", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.GetSession(w, r)
	})

	// Frontend routes for auth pages
	router.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.LoginPage(w, r)
	})

	router.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.RegisterPage(w, r)
	})

	router.HandleFunc("/logout", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.FrontendLogout(w, r)
	})
}

// RegisterAPI handles user registration API requests.
func (h *HTTPHandler) RegisterAPI(w http.ResponseWriter, r *http.Request) {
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

// LoginAPI handles user login API requests.
func (h *HTTPHandler) LoginAPI(w http.ResponseWriter, r *http.Request) {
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
func (h *HTTPHandler) Logout(w http.ResponseWriter, r *http.Request) {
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
func (h *HTTPHandler) GetSession(w http.ResponseWriter, r *http.Request) {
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

// LoginPage renders the login page.
func (h *HTTPHandler) LoginPage(w http.ResponseWriter, r *http.Request) {
	// Execute the login template directly
	if err := h.templates.ExecuteTemplate(w, "login.html", nil); err != nil {
		http.Error(w, fmt.Sprintf("Failed to render login page: %v", err), http.StatusInternalServerError)
		return
	}
}

// RegisterPage renders the registration page.
func (h *HTTPHandler) RegisterPage(w http.ResponseWriter, r *http.Request) {
	// Execute the register template directly
	if err := h.templates.ExecuteTemplate(w, "register.html", nil); err != nil {
		http.Error(w, fmt.Sprintf("Failed to render register page: %v", err), http.StatusInternalServerError)
		return
	}
}

// FrontendLogout handles the frontend logout by invalidating the session and redirecting.
func (h *HTTPHandler) FrontendLogout(w http.ResponseWriter, r *http.Request) {
	// Get session token from cookie
	cookie, err := r.Cookie("session_token")
	if err == nil && cookie.Value != "" {
		// Call the service to logout the user (invalidate the session)
		_ = h.authService.Logout(r.Context(), cookie.Value) // We ignore the error for frontend UX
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

	// Redirect to home page after logout
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// writeJSON writes a JSON response.
func (h *HTTPHandler) writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		// Log the error, but don't send it to the client
		fmt.Printf("Error encoding JSON response: %v\n", err)
	}
}

// writeError writes an error response using the platform error system.
func (h *HTTPHandler) writeError(w http.ResponseWriter, err error) {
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
func (h *HTTPHandler) parseJSON(r *http.Request, v interface{}) error {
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
// It checks X-Forwarded-For and X-Real-IP headers first, then falls back to RemoteAddr.
func (h *HTTPHandler) getClientIP(r *http.Request) string {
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
