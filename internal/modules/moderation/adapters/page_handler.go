// INPUT ADAPTER - HTTP Page Handler
// [OPTIONAL FEATURE: forum-moderation]
// Package adapters implements HTTP page handlers for moderation pages.
package adapters

import (
	"forum/internal/modules/moderation/ports"
	"forum/internal/platform/config"
	"html/template"
	"net/http"
)

// PageHandler handles HTTP page requests for moderation.
type PageHandler struct {
	moderationService ports.ModerationService
	templates         *template.Template
	config            *config.Config
}

// PageServiceContainer defines the minimal interface needed by the page handler.
type PageServiceContainer interface {
	Moderation() ports.ModerationService
}

// NewPageHandler creates a new HTTP page handler for moderation.
func NewPageHandler(services PageServiceContainer, templates *template.Template, cfg *config.Config) *PageHandler {
	return &PageHandler{
		moderationService: services.Moderation(),
		templates:         templates,
		config:            cfg,
	}
}

// RegisterRoutes registers all moderation page routes.
// TODO: Implement route registration.
func (h *PageHandler) RegisterRoutes(router *http.ServeMux) {
	// GET /moderation - Moderation dashboard page
	// GET /moderation/reports - Reports listing page
}

// ModerationDashboard renders the moderation dashboard.
// TODO: Implement moderation dashboard handler.
func (h *PageHandler) ModerationDashboard(w http.ResponseWriter, r *http.Request) {
	// Implementation placeholder
}

// ReportsPage renders the reports listing page.
// TODO: Implement reports page handler.
func (h *PageHandler) ReportsPage(w http.ResponseWriter, r *http.Request) {
	// Implementation placeholder
}
