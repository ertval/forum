// Package views provides centralized HTTP page handlers for the frontend.
package views

import (
	"fmt"
	"html/template"
	"net/http"

	authPorts "forum/internal/modules/auth/ports"
)

// AuthPages handles rendering of authentication-related pages.
type AuthPages struct {
	authService authPorts.AuthService
	templates   *template.Template
}

// NewAuthPages creates a new auth pages handler.
func NewAuthPages(authService authPorts.AuthService, templates *template.Template) *AuthPages {
	return &AuthPages{
		authService: authService,
		templates:   templates,
	}
}

// LoginPage renders the login page.
func (h *AuthPages) LoginPage(w http.ResponseWriter, r *http.Request) {
	// Execute the login template directly
	if err := h.templates.ExecuteTemplate(w, "login.html", nil); err != nil {
		http.Error(w, fmt.Sprintf("Failed to render login page: %v", err), http.StatusInternalServerError)
		return
	}
}

// RegisterPage renders the registration page.
func (h *AuthPages) RegisterPage(w http.ResponseWriter, r *http.Request) {
	// Execute the register template directly
	if err := h.templates.ExecuteTemplate(w, "register.html", nil); err != nil {
		http.Error(w, fmt.Sprintf("Failed to render register page: %v", err), http.StatusInternalServerError)
		return
	}
}

// LogoutPage handles the frontend logout by invalidating the session and redirecting.
func (h *AuthPages) LogoutPage(w http.ResponseWriter, r *http.Request) {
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

// RegisterRoutes registers all auth page routes.
func (h *AuthPages) RegisterRoutes(router *http.ServeMux) {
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
		h.LogoutPage(w, r)
	})
}
