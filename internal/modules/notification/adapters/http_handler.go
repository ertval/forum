// INPUT ADAPTER - HTTP Handler
// [OPTIONAL FEATURE: forum-advanced-features]
// Package adapters implements HTTP handlers for notification endpoints.
package adapters

import (
	"forum/internal/modules/notification/ports"
	"html/template"
	"net/http"
)

// HTTPHandler handles HTTP requests for notifications.
type HTTPHandler struct {
	notificationService ports.NotificationService
	templates           *template.Template
}

// ServiceContainer defines the minimal interface needed by this handler.
type ServiceContainer interface {
	Notification() ports.NotificationService
}

// NewHTTPHandler creates a new HTTP handler for notifications with unified dependency injection.
func NewHTTPHandler(services ServiceContainer, templates *template.Template) *HTTPHandler {
	return &HTTPHandler{
		notificationService: services.Notification(),
		templates:           templates,
	}
}

// RegisterRoutes registers all notification routes.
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

	// Implementation placeholder
	// GET /notifications - Get user's notifications
	// PUT /notifications/{id}/read - Mark notification as read
	_ = router // Placeholder until routes are implemented
}

// GetNotifications handles retrieving user notifications.
// TODO: Implement notification retrieval handler.
func (h *HTTPHandler) GetNotifications(w http.ResponseWriter, r *http.Request) {
	// Implementation placeholder
	// 1. Get userID from session
	// 2. Call notificationService.GetUserNotifications
	// 3. Return notifications list
}

// MarkAsRead handles marking a notification as read.
// TODO: Implement mark as read handler.
func (h *HTTPHandler) MarkAsRead(w http.ResponseWriter, r *http.Request) {
	// Implementation placeholder
	// 1. Parse notification ID from URL
	// 2. Call notificationService.MarkAsRead
	// 3. Return 200 OK
}
