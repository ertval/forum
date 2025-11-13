// INPUT ADAPTER - HTTP API Handler
// Package adapters implements the HTTP API handlers for user endpoints.
package adapters

import (
	"forum/internal/modules/user/ports"
	"forum/internal/platform/config"
	"net/http"
)

// APIHandler handles HTTP API requests for user operations.
type APIHandler struct {
	userService ports.UserService
	config      *config.Config
}

// APIServiceContainer defines the minimal interface needed by the API handler.
type APIServiceContainer interface {
	User() ports.UserService
}

// NewAPIHandler creates a new HTTP API handler for users.
func NewAPIHandler(services APIServiceContainer, cfg *config.Config) *APIHandler {
	return &APIHandler{
		userService: services.User(),
		config:      cfg,
	}
}

// RegisterRoutes registers all user API routes.
// TODO: Implement route registration.
func (h *APIHandler) RegisterRoutes(router *http.ServeMux) {
	// GET /api/users/{id} - Get user profile
	// GET /api/users - List users
	// PUT /api/users/{id}/role - Update user role (admin only)
	// PUT /api/users/{id}/deactivate - Deactivate user
}

// GetUser retrieves a user's profile.
// TODO: Implement user profile handler.
func (h *APIHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	// Implementation placeholder
}

// ListUsers lists all users (paginated).
// TODO: Implement user listing handler.
func (h *APIHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	// Implementation placeholder
}

// UpdateRole updates a user's role.
// TODO: Implement role update handler.
func (h *APIHandler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	// Implementation placeholder
}

// DeactivateUser deactivates a user account.
// TODO: Implement deactivation handler.
func (h *APIHandler) DeactivateUser(w http.ResponseWriter, r *http.Request) {
	// Implementation placeholder
}
