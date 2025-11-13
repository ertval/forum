// INPUT ADAPTER - HTTP API Handler
// Package adapters implements HTTP API handlers for post endpoints.
package adapters

import (
	"encoding/json"
	"fmt"
	"forum/internal/platform/config"
	"net/http"
	"strconv"
	"strings"

	authPorts "forum/internal/modules/auth/ports"
	postDomain "forum/internal/modules/post/domain"
	postPorts "forum/internal/modules/post/ports"
)

// APIHandler handles HTTP API requests for posts.
type APIHandler struct {
	postService     postPorts.PostService
	categoryService postPorts.CategoryService
	authService     authPorts.AuthService
	config          *config.Config
}

// APIServiceContainer defines the minimal interface needed by the API handler.
type APIServiceContainer interface {
	Post() postPorts.PostService
	Category() postPorts.CategoryService
	Auth() authPorts.AuthService
}

// NewAPIHandler creates a new HTTP API handler for posts.
func NewAPIHandler(services APIServiceContainer, cfg *config.Config) *APIHandler {
	return &APIHandler{
		postService:     services.Post(),
		categoryService: services.Category(),
		authService:     services.Auth(),
		config:          cfg,
	}
}

// RegisterRoutes registers all post API routes.
func (h *APIHandler) RegisterRoutes(router *http.ServeMux) {
	router.HandleFunc("POST /api/posts", h.CreatePost)
	router.HandleFunc("GET /api/posts", h.ListPosts)
	router.HandleFunc("GET /api/posts/{id}", h.GetPost)
	router.HandleFunc("PUT /api/posts/{id}", h.UpdatePost)
	router.HandleFunc("DELETE /api/posts/{id}", h.DeletePost)
	router.HandleFunc("GET /api/categories", h.ListCategories)
}

// CreatePost handles post creation requests.
func (h *APIHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Get user from session
	userID, err := h.getUserIDFromSession(r)
	if err != nil {
		h.writeError(w, http.StatusUnauthorized, "Authentication required")
		return
	}

	// Parse request
	var req struct {
		Title      string   `json:"title"`
		Content    string   `json:"content"`
		Categories []string `json:"categories"`
	}

	if err := h.parseJSON(r, &req); err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Create post (no image support for now)
	post, err := h.postService.CreatePost(ctx, userID, req.Title, req.Content, req.Categories, nil)
	if err != nil {
		// Map domain errors to HTTP status codes
		switch err {
		case postDomain.ErrEmptyTitle, postDomain.ErrEmptyContent, postDomain.ErrNoCategories:
			h.writeError(w, http.StatusBadRequest, err.Error())
		case postDomain.ErrCategoryNotFound:
			h.writeError(w, http.StatusBadRequest, err.Error())
		default:
			h.writeError(w, http.StatusInternalServerError, "Failed to create post")
		}
		return
	}

	h.writeJSON(w, http.StatusCreated, post)
}

// GetPost handles post retrieval requests.
func (h *APIHandler) GetPost(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Extract post ID from path
	postID := r.PathValue("id")
	if postID == "" {
		h.writeError(w, http.StatusBadRequest, "Post ID is required")
		return
	}

	// Get post
	post, err := h.postService.GetPost(ctx, postID)
	if err != nil {
		if err == postDomain.ErrPostNotFound {
			h.writeError(w, http.StatusNotFound, "Post not found")
		} else {
			h.writeError(w, http.StatusInternalServerError, "Failed to retrieve post")
		}
		return
	}

	h.writeJSON(w, http.StatusOK, post)
}

// UpdatePost handles post update requests.
func (h *APIHandler) UpdatePost(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Get user from session
	userID, err := h.getUserIDFromSession(r)
	if err != nil {
		h.writeError(w, http.StatusUnauthorized, "Authentication required")
		return
	}

	// Extract post ID from path
	postID := r.PathValue("id")
	if postID == "" {
		h.writeError(w, http.StatusBadRequest, "Post ID is required")
		return
	}

	// Check if user owns the post
	post, err := h.postService.GetPost(ctx, postID)
	if err != nil {
		if err == postDomain.ErrPostNotFound {
			h.writeError(w, http.StatusNotFound, "Post not found")
		} else {
			h.writeError(w, http.StatusInternalServerError, "Failed to retrieve post")
		}
		return
	}

	if post.UserID != userID {
		h.writeError(w, http.StatusForbidden, "You can only edit your own posts")
		return
	}

	// Parse request
	var req struct {
		Title   string `json:"title"`
		Content string `json:"content"`
	}

	if err := h.parseJSON(r, &req); err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Update post
	err = h.postService.UpdatePost(ctx, postID, req.Title, req.Content)
	if err != nil {
		switch err {
		case postDomain.ErrEmptyTitle, postDomain.ErrEmptyContent:
			h.writeError(w, http.StatusBadRequest, err.Error())
		case postDomain.ErrPostNotFound:
			h.writeError(w, http.StatusNotFound, "Post not found")
		default:
			h.writeError(w, http.StatusInternalServerError, "Failed to update post")
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// DeletePost handles post deletion requests.
func (h *APIHandler) DeletePost(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Get user from session
	userID, err := h.getUserIDFromSession(r)
	if err != nil {
		h.writeError(w, http.StatusUnauthorized, "Authentication required")
		return
	}

	// Extract post ID from path
	postID := r.PathValue("id")
	if postID == "" {
		h.writeError(w, http.StatusBadRequest, "Post ID is required")
		return
	}

	// Check if user owns the post
	post, err := h.postService.GetPost(ctx, postID)
	if err != nil {
		if err == postDomain.ErrPostNotFound {
			h.writeError(w, http.StatusNotFound, "Post not found")
		} else {
			h.writeError(w, http.StatusInternalServerError, "Failed to retrieve post")
		}
		return
	}

	if post.UserID != userID {
		h.writeError(w, http.StatusForbidden, "You can only delete your own posts")
		return
	}

	// Delete post
	err = h.postService.DeletePost(ctx, postID)
	if err != nil {
		if err == postDomain.ErrPostNotFound {
			h.writeError(w, http.StatusNotFound, "Post not found")
		} else {
			h.writeError(w, http.StatusInternalServerError, "Failed to delete post")
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ListPosts handles listing posts with filters.
func (h *APIHandler) ListPosts(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse filter parameters
	filter := postPorts.PostFilter{
		Limit: 20, // Default
	}

	// Parse query parameters
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil && limit > 0 {
			filter.Limit = limit
		}
	}

	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		if offset, err := strconv.Atoi(offsetStr); err == nil && offset >= 0 {
			filter.Offset = offset
		}
	}

	if userIDStr := r.URL.Query().Get("user_id"); userIDStr != "" {
		if userID, err := strconv.Atoi(userIDStr); err == nil {
			filter.UserID = userID
		}
	}

	if categories := r.URL.Query().Get("categories"); categories != "" {
		filter.Categories = strings.Split(categories, ",")
	}

	if likedByStr := r.URL.Query().Get("liked_by"); likedByStr != "" {
		if likedBy, err := strconv.Atoi(likedByStr); err == nil {
			filter.LikedByUserID = likedBy
		}
	}

	// Get posts
	posts, err := h.postService.ListPosts(ctx, filter)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, "Failed to retrieve posts")
		return
	}

	h.writeJSON(w, http.StatusOK, posts)
}

// ListCategories handles listing all categories.
func (h *APIHandler) ListCategories(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	categories, err := h.categoryService.List(ctx)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, "Failed to retrieve categories")
		return
	}

	h.writeJSON(w, http.StatusOK, categories)
}

// Helper methods

// getUserIDFromSession extracts user ID from session cookie.
func (h *APIHandler) getUserIDFromSession(r *http.Request) (int, error) {
	cookie, err := r.Cookie(h.config.Session.CookieName)
	if err != nil {
		return 0, fmt.Errorf("no session cookie")
	}

	session, err := h.authService.ValidateSession(r.Context(), cookie.Value)
	if err != nil {
		return 0, fmt.Errorf("invalid session")
	}

	return session.UserID, nil
}

// parseJSON parses JSON request body.
func (h *APIHandler) parseJSON(r *http.Request, v interface{}) error {
	return json.NewDecoder(r.Body).Decode(v)
}

// writeJSON writes JSON response.
func (h *APIHandler) writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// writeError writes error response.
func (h *APIHandler) writeError(w http.ResponseWriter, status int, message string) {
	h.writeJSON(w, status, map[string]string{"error": message})
}
