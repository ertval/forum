// INPUT ADAPTER - HTTP Page Handler
// Package adapters implements HTTP page handlers for comment pages.
package adapters

import (
	"forum/internal/modules/comment/ports"
	"forum/internal/platform/config"
	"html/template"
	"net/http"
)

// PageHandler handles HTTP page requests for comments.
type PageHandler struct {
	commentService ports.CommentService
	templates      *template.Template
	config         *config.Config
}

// PageServiceContainer defines the minimal interface needed by the page handler.
type PageServiceContainer interface {
	Comment() ports.CommentService
}

// NewPageHandler creates a new HTTP page handler for comments.
func NewPageHandler(services PageServiceContainer, templates *template.Template, cfg *config.Config) *PageHandler {
	return &PageHandler{
		commentService: services.Comment(),
		templates:      templates,
		config:         cfg,
	}
}

// RegisterRoutes registers all comment page routes.
// TODO: Implement route registration if needed.
func (h *PageHandler) RegisterRoutes(router *http.ServeMux) {
	// Comments are typically rendered as part of post pages
	// No standalone comment pages needed at this time
}
