package adapters

// INPUT ADAPTER - HTTP Page Handler
// Package adapters implements the HTTP page handlers for authentication pages.
// This adapter renders HTML pages for authentication.

import (
	"fmt"
	"forum/internal/modules/auth/ports"
	"forum/internal/platform/config"
	"html/template"
	"net/http"
)

// PageHandler handles HTTP page requests for authentication.
type PageHandler struct {
	authService ports.AuthService
	templates   *template.Template
	config      *config.Config
}

// PageServiceContainer defines the minimal interface needed by the page handler.
type PageServiceContainer interface {
	Auth() ports.AuthService
}

// NewPageHandler creates a new HTTP page handler for authentication.
func NewPageHandler(services PageServiceContainer, templates *template.Template, cfg *config.Config) *PageHandler {
	return &PageHandler{
		authService: services.Auth(),
		templates:   templates,
		config:      cfg,
	}
}

// RegisterRoutes registers all authentication page routes with the router.
func (h *PageHandler) RegisterRoutes(router *http.ServeMux) {
	router.HandleFunc("GET /login", h.LoginPage)
	router.HandleFunc("GET /register", h.RegisterPage)
	router.HandleFunc("GET /logout", h.LogoutPage)
}

// LoginPage renders the login page.
func (h *PageHandler) LoginPage(w http.ResponseWriter, r *http.Request) {
	// Execute the login template directly
	if err := h.templates.ExecuteTemplate(w, "login.html", nil); err != nil {
		http.Error(w, fmt.Sprintf("Failed to render login page: %v", err), http.StatusInternalServerError)
		return
	}
}

// RegisterPage renders the registration page.
func (h *PageHandler) RegisterPage(w http.ResponseWriter, r *http.Request) {
	// Execute the register template directly
	if err := h.templates.ExecuteTemplate(w, "register.html", nil); err != nil {
		http.Error(w, fmt.Sprintf("Failed to render register page: %v", err), http.StatusInternalServerError)
		return
	}
}

// LogoutPage handles the frontend logout by invalidating the session and redirecting.
func (h *PageHandler) LogoutPage(w http.ResponseWriter, r *http.Request) {
	// Get session token from cookie
	cookie, err := r.Cookie(h.config.Session.CookieName)
	if err == nil && cookie.Value != "" {
		// Call the service to logout the user (invalidate the session)
		_ = h.authService.Logout(r.Context(), cookie.Value) // We ignore the error for frontend UX
	}

	// Clear the session cookie
	http.SetCookie(w, &http.Cookie{
		Name:     h.config.Session.CookieName,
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
