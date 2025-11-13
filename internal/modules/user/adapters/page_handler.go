// INPUT ADAPTER - HTTP Page Handler
// Package adapters implements the HTTP page handlers for user pages.
package adapters

import (
	"forum/internal/modules/user/ports"
	"forum/internal/platform/config"
	"html/template"
	"net/http"
)

// PageHandler handles HTTP page requests for user pages.
type PageHandler struct {
	userService ports.UserService
	templates   *template.Template
	config      *config.Config
}

// PageServiceContainer defines the minimal interface needed by the page handler.
type PageServiceContainer interface {
	User() ports.UserService
}

// NewPageHandler creates a new HTTP page handler for users.
func NewPageHandler(services PageServiceContainer, templates *template.Template, cfg *config.Config) *PageHandler {
	return &PageHandler{
		userService: services.User(),
		templates:   templates,
		config:      cfg,
	}
}

// RegisterRoutes registers all user page routes.
// TODO: Implement route registration.
func (h *PageHandler) RegisterRoutes(router *http.ServeMux) {
	// GET /users/{id} - User profile page
	// GET /users - Users listing page (admin only)
}

// UserProfilePage renders the user profile page.
// TODO: Implement user profile page handler.
func (h *PageHandler) UserProfilePage(w http.ResponseWriter, r *http.Request) {
	// Implementation placeholder
}

// UsersListPage renders the users listing page.
// TODO: Implement users listing page handler.
func (h *PageHandler) UsersListPage(w http.ResponseWriter, r *http.Request) {
	// Implementation placeholder
}
