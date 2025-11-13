// INPUT ADAPTER - HTTP API Handler
// [OPTIONAL FEATURE: forum-advanced-features]
// Package adapters implements HTTP API handlers for notification endpoints.
package adapters

import (
	"forum/internal/modules/notification/ports"
	"forum/internal/platform/config"
	"net/http"
)

// APIHandler handles HTTP API requests for notifications.
type APIHandler struct {
	notificationService ports.NotificationService
	config              *config.Config
}

// APIServiceContainer defines the minimal interface needed by the API handler.
type APIServiceContainer interface {
	Notification() ports.NotificationService
}

// NewAPIHandler creates a new HTTP API handler for notifications.
func NewAPIHandler(services APIServiceContainer, cfg *config.Config) *APIHandler {
	return &APIHandler{
		notificationService: services.Notification(),
		config:              cfg,
	}
}

// RegisterRoutes registers all notification API routes.
// TODO: Implement route registration.
func (h *APIHandler) RegisterRoutes(router *http.ServeMux) {
	// GET /api/notifications - Get user's notifications
	// PUT /api/notifications/{id}/read - Mark notification as read
}

// GetNotifications handles retrieving user notifications.
// TODO: Implement notification retrieval handler.
func (h *APIHandler) GetNotifications(w http.ResponseWriter, r *http.Request) {
	// Implementation placeholder
	// 1. Get userID from session
	// 2. Call notificationService.GetUserNotifications
	// 3. Return notifications list
}

// MarkAsRead handles marking a notification as read.
// TODO: Implement mark as read handler.
func (h *APIHandler) MarkAsRead(w http.ResponseWriter, r *http.Request) {
	// Implementation placeholder
	// 1. Parse notification ID from URL
	// 2. Call notificationService.MarkAsRead
	// 3. Return 200 OK
}
