package adapters

// INPUT ADAPTER - HTTP Handler
// Package adapters implements the HTTP handlers for user endpoints.

import (
	"forum/internal/modules/user/ports"
	"html/template"
	"net/http"
)

// HTTPHandler handles HTTP requests for user operations.
type HTTPHandler struct {
	userService ports.UserService
	templates   *template.Template
}

// ServiceContainer defines the minimal interface needed by this handler.
type ServiceContainer interface {
	User() ports.UserService
}

// NewHTTPHandler creates a new HTTP handler for users with unified dependency injection.
func NewHTTPHandler(services ServiceContainer, templates *template.Template) *HTTPHandler {
	return &HTTPHandler{
		userService: services.User(),
		templates:   templates,
	}
}

// RegisterRoutes registers all user routes.
// TODO: Implement route registration.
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

	// GET /users/{id} - Get user profile
	// GET /users - List users
	// PUT /users/{id}/role - Update user role (admin only)
	// PUT /users/{id}/deactivate - Deactivate user
	_ = router // Placeholder until routes are implemented
}

// GetUser retrieves a user's profile.
// TODO: Implement user profile handler.
func (h *HTTPHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	// Implementation placeholder
}

// ListUsers lists all users (paginated).
// TODO: Implement user listing handler.
func (h *HTTPHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	// Implementation placeholder
}

// UpdateRole updates a user's role.
// TODO: Implement role update handler.
func (h *HTTPHandler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	// Implementation placeholder
}

// DeactivateUser deactivates a user account.
// TODO: Implement deactivation handler.
func (h *HTTPHandler) DeactivateUser(w http.ResponseWriter, r *http.Request) {
	// Implementation placeholder
}
