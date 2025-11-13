// INPUT ADAPTER - HTTP API Handler
// Package adapters implements HTTP API handlers for comment endpoints.
package adapters

import (
	"forum/internal/modules/comment/ports"
	"forum/internal/platform/config"
	"net/http"
)

// APIHandler handles HTTP API requests for comments.
type APIHandler struct {
	commentService ports.CommentService
	config         *config.Config
}

// APIServiceContainer defines the minimal interface needed by the API handler.
type APIServiceContainer interface {
	Comment() ports.CommentService
}

// NewAPIHandler creates a new HTTP API handler for comments.
func NewAPIHandler(services APIServiceContainer, cfg *config.Config) *APIHandler {
	return &APIHandler{
		commentService: services.Comment(),
		config:         cfg,
	}
}

// RegisterRoutes registers all comment API routes.
// TODO: Implement route registration.
func (h *APIHandler) RegisterRoutes(router *http.ServeMux) {
	// POST /api/comments - Create comment
	// GET /api/comments/{id} - Get comment
	// PUT /api/comments/{id} - Update comment
	// DELETE /api/comments/{id} - Delete comment
	// GET /api/posts/{postId}/comments - List comments for post
}

// CreateComment handles comment creation requests.
// TODO: Implement comment creation handler.
func (h *APIHandler) CreateComment(w http.ResponseWriter, r *http.Request) {
	// Implementation placeholder
	// 1. Parse request body (postID, content)
	// 2. Get userID from session
	// 3. Call commentService.CreateComment
	// 4. Return 201 Created with comment data
}

// GetComment handles comment retrieval requests.
// TODO: Implement comment retrieval handler.
func (h *APIHandler) GetComment(w http.ResponseWriter, r *http.Request) {
	// Implementation placeholder
}

// UpdateComment handles comment update requests.
// TODO: Implement comment update handler.
func (h *APIHandler) UpdateComment(w http.ResponseWriter, r *http.Request) {
	// Implementation placeholder
}

// DeleteComment handles comment deletion requests.
// TODO: Implement comment deletion handler.
func (h *APIHandler) DeleteComment(w http.ResponseWriter, r *http.Request) {
	// Implementation placeholder
}

// ListCommentsByPost handles listing comments for a post.
// TODO: Implement comment listing handler.
func (h *APIHandler) ListCommentsByPost(w http.ResponseWriter, r *http.Request) {
	// Implementation placeholder
}
