// INPUT ADAPTER - HTTP API Handler
// [OPTIONAL FEATURE: forum-moderation]
// Package adapters implements HTTP API handlers for moderation endpoints.
package adapters

import (
	"forum/internal/modules/moderation/ports"
	"forum/internal/platform/config"
	"net/http"
)

// APIHandler handles HTTP API requests for moderation.
type APIHandler struct {
	moderationService ports.ModerationService
	config            *config.Config
}

// APIServiceContainer defines the minimal interface needed by the API handler.
type APIServiceContainer interface {
	Moderation() ports.ModerationService
}

// NewAPIHandler creates a new HTTP API handler for moderation.
func NewAPIHandler(services APIServiceContainer, cfg *config.Config) *APIHandler {
	return &APIHandler{
		moderationService: services.Moderation(),
		config:            cfg,
	}
}

// RegisterRoutes registers all moderation API routes.
// TODO: Implement route registration.
func (h *APIHandler) RegisterRoutes(router *http.ServeMux) {
	// POST /api/reports - Create report
	// GET /api/reports - List reports (filtered by status)
	// PUT /api/reports/{id} - Review report
}

// CreateReport handles report creation requests.
// TODO: Implement report creation handler.
func (h *APIHandler) CreateReport(w http.ResponseWriter, r *http.Request) {
	// Implementation placeholder
}

// ListReports handles listing reports.
// TODO: Implement report listing handler.
func (h *APIHandler) ListReports(w http.ResponseWriter, r *http.Request) {
	// Implementation placeholder
}

// ReviewReport handles report review requests.
// TODO: Implement report review handler.
func (h *APIHandler) ReviewReport(w http.ResponseWriter, r *http.Request) {
	// Implementation placeholder
}
