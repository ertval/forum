// INPUT ADAPTER - HTTP Handler
// Package adapters implements HTTP handlers for reaction endpoints.
package adapters

import (
	"encoding/json"
	"errors"
	"fmt"
	authPorts "forum/internal/modules/auth/ports"
	"forum/internal/modules/reaction/domain"
	reactionPorts "forum/internal/modules/reaction/ports"
	platformErrors "forum/internal/platform/errors"
	"html/template"
	"net/http"
	"strings"
)

// HTTPHandler handles HTTP requests for reactions.
type HTTPHandler struct {
	reactionService reactionPorts.ReactionService
	authService     authPorts.AuthService
	templates       *template.Template
}

// ServiceContainer defines the minimal interface needed by this handler.
type ServiceContainer interface {
	Reaction() reactionPorts.ReactionService
	Auth() authPorts.AuthService
}

// NewHTTPHandler creates a new HTTP handler for reactions with unified dependency injection.
func NewHTTPHandler(services ServiceContainer, templates *template.Template) *HTTPHandler {
	return &HTTPHandler{
		reactionService: services.Reaction(),
		authService:     services.Auth(),
		templates:       templates,
	}
}

// GetCurrentUser extracts user info from session cookie (helper for other handlers).
// Returns userID and username, or (0, "") if not authenticated.
func (h *HTTPHandler) GetCurrentUser(r *http.Request) (userID int, username string) {
	cookie, err := r.Cookie("session_token")
	if err != nil || cookie.Value == "" {
		return 0, ""
	}

	session, err := h.authService.ValidateSession(r.Context(), cookie.Value)
	if err != nil || session == nil {
		return 0, ""
	}

	return session.UserID, "" // Return ID even if username fetch fails
}

// RegisterRoutes registers all reaction routes.
func (h *HTTPHandler) RegisterRoutes(router *http.ServeMux) {
	// API routes (JSON responses)
	// POST /api/reactions - Add or update reaction (requires auth)
	router.HandleFunc("POST /api/reactions", h.AddReactionAPI)
	// DELETE /api/reactions - Remove reaction (requires auth)
	router.HandleFunc("DELETE /api/reactions", h.RemoveReactionAPI)
	// GET /api/reactions/{targetType}/{targetPublicId}/count - Count reactions for target (public)
	router.HandleFunc("GET /api/reactions/{targetType}/{targetPublicId}/count", h.CountReactionsAPI)
}

// AddReactionAPI handles adding a reaction to a post or comment.
func (h *HTTPHandler) AddReactionAPI(w http.ResponseWriter, r *http.Request) {
	// Get userID from session
	userID, _ := h.GetCurrentUser(r)
	if userID == 0 {
		platformErrors.WriteErrorJSON(w, http.StatusUnauthorized, "Authentication required")
		return
	}

	// Parse request body
	var req struct {
		TargetID   string `json:"target_id"`
		TargetType string `json:"target_type"`
		Type       string `json:"type"`
	}
	if err := h.parseJSON(r, &req); err != nil {
		platformErrors.WriteErrorJSON(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate request parameters
	if req.TargetID == "" || req.TargetType == "" || req.Type == "" {
		platformErrors.WriteErrorJSON(w, http.StatusBadRequest, "Target ID, target type, and reaction type are required")
		return
	}

	// Validate target type
	if req.TargetType != "post" && req.TargetType != "comment" {
		platformErrors.WriteErrorJSON(w, http.StatusBadRequest, "Target type must be 'post' or 'comment'")
		return
	}

	// Validate reaction type
	var reactionType domain.ReactionType
	switch req.Type {
	case "like":
		reactionType = domain.ReactionLike
	case "dislike":
		reactionType = domain.ReactionDislike
	default:
		platformErrors.WriteErrorJSON(w, http.StatusBadRequest, "Reaction type must be 'like' or 'dislike'")
		return
	}

	// Call service to add reaction
	err := h.reactionService.React(r.Context(), userID, req.TargetID, req.TargetType, reactionType)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidTarget) || errors.Is(err, domain.ErrInvalidReactionType) {
			platformErrors.WriteErrorJSON(w, http.StatusBadRequest, err.Error())
			return
		}
		platformErrors.WriteErrorJSON(w, http.StatusInternalServerError, "Failed to add reaction")
		return
	}

	// Get updated reaction counts
	likes, dislikes, err := h.reactionService.CountReactions(r.Context(), req.TargetID, req.TargetType)
	if err != nil {
		platformErrors.WriteErrorJSON(w, http.StatusInternalServerError, "Failed to get reaction counts")
		return
	}

	// Return success response with updated counts
	resp := struct {
		Message  string `json:"message"`
		TargetID string `json:"target_id"`
		TargetType string `json:"target_type"`
		LikeCount   int `json:"like_count"`
		DislikeCount int `json:"dislike_count"`
	}{
		Message:  "Reaction added successfully",
		TargetID: req.TargetID,
		TargetType: req.TargetType,
		LikeCount:   likes,
		DislikeCount: dislikes,
	}

	h.writeJSON(w, http.StatusOK, resp)
}

// RemoveReactionAPI handles removing a reaction from a post or comment.
func (h *HTTPHandler) RemoveReactionAPI(w http.ResponseWriter, r *http.Request) {
	// Get userID from session
	userID, _ := h.GetCurrentUser(r)
	if userID == 0 {
		platformErrors.WriteErrorJSON(w, http.StatusUnauthorized, "Authentication required")
		return
	}

	// Parse request body
	var req struct {
		TargetID   string `json:"target_id"`
		TargetType string `json:"target_type"`
	}
	if err := h.parseJSON(r, &req); err != nil {
		platformErrors.WriteErrorJSON(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate request parameters
	if req.TargetID == "" || req.TargetType == "" {
		platformErrors.WriteErrorJSON(w, http.StatusBadRequest, "Target ID and target type are required")
		return
	}

	// Validate target type
	if req.TargetType != "post" && req.TargetType != "comment" {
		platformErrors.WriteErrorJSON(w, http.StatusBadRequest, "Target type must be 'post' or 'comment'")
		return
	}

	// Call service to remove reaction
	err := h.reactionService.RemoveReaction(r.Context(), userID, req.TargetID, req.TargetType)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidTarget) {
			platformErrors.WriteErrorJSON(w, http.StatusBadRequest, err.Error())
			return
		}
		platformErrors.WriteErrorJSON(w, http.StatusInternalServerError, "Failed to remove reaction")
		return
	}

	// Get updated reaction counts
	likes, dislikes, err := h.reactionService.CountReactions(r.Context(), req.TargetID, req.TargetType)
	if err != nil {
		platformErrors.WriteErrorJSON(w, http.StatusInternalServerError, "Failed to get reaction counts")
		return
	}

	// Return success response with updated counts
	resp := struct {
		Message  string `json:"message"`
		TargetID string `json:"target_id"`
		TargetType string `json:"target_type"`
		LikeCount   int `json:"like_count"`
		DislikeCount int `json:"dislike_count"`
	}{
		Message:  "Reaction removed successfully",
		TargetID: req.TargetID,
		TargetType: req.TargetType,
		LikeCount:   likes,
		DislikeCount: dislikes,
	}

	h.writeJSON(w, http.StatusOK, resp)
}

// CountReactionsAPI handles counting reactions for a target.
func (h *HTTPHandler) CountReactionsAPI(w http.ResponseWriter, r *http.Request) {
	// Extract target type and public ID from URL path
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 6 {
		platformErrors.WriteErrorJSON(w, http.StatusBadRequest, "Invalid URL format")
		return
	}

	targetType := parts[4]  // /api/reactions/{targetType}/{targetPublicId}/count
	targetPublicID := parts[5]

	if targetType == "" || targetPublicID == "" {
		platformErrors.WriteErrorJSON(w, http.StatusBadRequest, "Target type and target ID are required")
		return
	}

	// Validate target type
	if targetType != "post" && targetType != "comment" {
		platformErrors.WriteErrorJSON(w, http.StatusBadRequest, "Target type must be 'post' or 'comment'")
		return
	}

	// Get reaction counts
	likes, dislikes, err := h.reactionService.CountReactions(r.Context(), targetPublicID, targetType)
	if err != nil {
		platformErrors.WriteErrorJSON(w, http.StatusInternalServerError, "Failed to count reactions")
		return
	}

	// Return success response with counts
	resp := struct {
		TargetID string `json:"target_id"`
		TargetType string `json:"target_type"`
		LikeCount   int `json:"like_count"`
		DislikeCount int `json:"dislike_count"`
	}{
		TargetID: targetPublicID,
		TargetType: targetType,
		LikeCount:   likes,
		DislikeCount: dislikes,
	}

	h.writeJSON(w, http.StatusOK, resp)
}

// writeJSON writes a JSON response.
func (h *HTTPHandler) writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		// Log the error - in a real application, we would use a proper logger
		// For now, using fmt to avoid adding unnecessary dependencies
		fmt.Printf("Error encoding JSON response: %v\n", err)
	}
}

// parseJSON parses JSON request body.
func (h *HTTPHandler) parseJSON(r *http.Request, v interface{}) error {
	// Check if content type is JSON
	if r.Header.Get("Content-Type") != "application/json" {
		return fmt.Errorf("content type is not application/json")
	}

	// Decode the JSON
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields() // This makes parsing stricter

	return decoder.Decode(v)
}
