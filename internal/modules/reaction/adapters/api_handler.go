// INPUT ADAPTER - HTTP API Handler
// Package adapters implements HTTP API handlers for reaction endpoints.
package adapters

import (
	"forum/internal/modules/reaction/ports"
	"forum/internal/platform/config"
	"net/http"
)

// APIHandler handles HTTP API requests for reactions.
type APIHandler struct {
	reactionService ports.ReactionService
	config          *config.Config
}

// APIServiceContainer defines the minimal interface needed by the API handler.
type APIServiceContainer interface {
	Reaction() ports.ReactionService
}

// NewAPIHandler creates a new HTTP API handler for reactions.
func NewAPIHandler(services APIServiceContainer, cfg *config.Config) *APIHandler {
	return &APIHandler{
		reactionService: services.Reaction(),
		config:          cfg,
	}
}

// RegisterRoutes registers all reaction API routes.
// TODO: Implement route registration.
func (h *APIHandler) RegisterRoutes(router *http.ServeMux) {
	// POST /api/reactions - Add or update reaction
	// DELETE /api/reactions - Remove reaction
	// GET /api/reactions/{targetType}/{targetId} - Get reactions for target
	// GET /api/reactions/{targetType}/{targetId}/count - Count reactions
}

// AddReaction handles reaction creation/update requests.
// TODO: Implement reaction handler.
func (h *APIHandler) AddReaction(w http.ResponseWriter, r *http.Request) {
	// Implementation placeholder
	// 1. Parse request body (targetID, targetType, reactionType)
	// 2. Get userID from session
	// 3. Call reactionService.React
	// 4. Return 200 OK
}

// RemoveReaction handles reaction removal requests.
// TODO: Implement reaction removal handler.
func (h *APIHandler) RemoveReaction(w http.ResponseWriter, r *http.Request) {
	// Implementation placeholder
}

// GetReactions handles retrieving reactions for a target.
// TODO: Implement get reactions handler.
func (h *APIHandler) GetReactions(w http.ResponseWriter, r *http.Request) {
	// Implementation placeholder
}

// CountReactions handles counting reactions for a target.
// TODO: Implement count reactions handler.
func (h *APIHandler) CountReactions(w http.ResponseWriter, r *http.Request) {
	// Implementation placeholder
}
