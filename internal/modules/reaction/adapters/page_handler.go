// INPUT ADAPTER - HTTP Page Handler
// Package adapters implements HTTP page handlers for reaction pages.
package adapters

import (
	"forum/internal/modules/reaction/ports"
	"forum/internal/platform/config"
	"html/template"
	"net/http"
)

// PageHandler handles HTTP page requests for reactions.
type PageHandler struct {
	reactionService ports.ReactionService
	templates       *template.Template
	config          *config.Config
}

// PageServiceContainer defines the minimal interface needed by the page handler.
type PageServiceContainer interface {
	Reaction() ports.ReactionService
}

// NewPageHandler creates a new HTTP page handler for reactions.
func NewPageHandler(services PageServiceContainer, templates *template.Template, cfg *config.Config) *PageHandler {
	return &PageHandler{
		reactionService: services.Reaction(),
		templates:       templates,
		config:          cfg,
	}
}

// RegisterRoutes registers all reaction page routes.
// TODO: Implement route registration if needed.
func (h *PageHandler) RegisterRoutes(router *http.ServeMux) {
	// Reactions are typically rendered as part of post/comment pages
	// No standalone reaction pages needed at this time
}
