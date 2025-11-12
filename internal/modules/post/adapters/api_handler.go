// INPUT ADAPTER - API Handler
// Package adapters implements HTTP API handlers for post endpoints.
package adapters

import (
	"encoding/json"
	"fmt"
	"net/http"

	postPorts "forum/internal/modules/post/ports"
	platformErrors "forum/internal/platform/errors"
)

// APIHandler handles HTTP API requests for posts.
type APIHandler struct {
	postService     postPorts.PostService
	categoryService postPorts.CategoryService
}

// ServiceContainer defines the minimal interface needed by this handler.
type ServiceContainer interface {
	Post() postPorts.PostService
	Category() postPorts.CategoryService
}

// NewAPIHandler creates a new HTTP API handler for posts.
func NewAPIHandler(services ServiceContainer) *APIHandler {
	return &APIHandler{
		postService:     services.Post(),
		categoryService: services.Category(),
	}
}

// RegisterRoutes registers all post API routes.
func (h *APIHandler) RegisterRoutes(router *http.ServeMux) {
	// API routes for posts
	router.HandleFunc("/api/posts", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.ListPosts(w, r)
		case http.MethodPost:
			h.CreatePost(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	router.HandleFunc("/api/posts/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.GetPost(w, r)
		case http.MethodPut:
			h.UpdatePost(w, r)
		case http.MethodDelete:
			h.DeletePost(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Category routes
	router.HandleFunc("/api/categories", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.ListCategories(w, r)
	})
}

// CreatePost handles post creation requests.
func (h *APIHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement post creation with multipart form data
	// 1. Parse multipart form
	// 2. Extract title, content, categories
	// 3. Handle optional image upload
	// 4. Get userID from context
	// 5. Call postService.CreatePost
	// 6. Return 201 Created with post data
	h.writeError(w, platformErrors.New(platformErrors.ErrCodeNotImplemented, "Not implemented"))
}

// GetPost handles post retrieval requests.
func (h *APIHandler) GetPost(w http.ResponseWriter, r *http.Request) {
	// TODO: Extract post ID from URL path
	// TODO: Call postService.GetPost
	// TODO: Return post data
	h.writeError(w, platformErrors.New(platformErrors.ErrCodeNotImplemented, "Not implemented"))
}

// UpdatePost handles post update requests.
func (h *APIHandler) UpdatePost(w http.ResponseWriter, r *http.Request) {
	// TODO: Extract post ID from URL
	// TODO: Parse request body
	// TODO: Get userID from context and verify ownership
	// TODO: Call postService.UpdatePost
	// TODO: Return updated post
	h.writeError(w, platformErrors.New(platformErrors.ErrCodeNotImplemented, "Not implemented"))
}

// DeletePost handles post deletion requests.
func (h *APIHandler) DeletePost(w http.ResponseWriter, r *http.Request) {
	// TODO: Extract post ID from URL
	// TODO: Get userID from context and verify ownership or admin role
	// TODO: Call postService.DeletePost
	// TODO: Return 204 No Content
	h.writeError(w, platformErrors.New(platformErrors.ErrCodeNotImplemented, "Not implemented"))
}

// ListPosts handles listing posts with filters.
func (h *APIHandler) ListPosts(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse query parameters for filters
	category := r.URL.Query().Get("category")
	// TODO: Add more filter parameters (user_id, liked_by_user_id, etc.)

	// Build filter
	filter := postPorts.PostFilter{
		Limit: 50, // Default limit
	}

	if category != "" {
		filter.Categories = []string{category}
	}

	// Fetch posts
	posts, err := h.postService.ListPosts(ctx, filter)
	if err != nil {
		h.writeError(w, platformErrors.Wrap(err, platformErrors.ErrCodeInternal, "Failed to list posts"))
		return
	}

	// Return posts
	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"posts": posts,
		"count": len(posts),
	})
}

// ListCategories handles listing all categories.
func (h *APIHandler) ListCategories(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Fetch all categories
	categories, err := h.categoryService.List(ctx)
	if err != nil {
		h.writeError(w, platformErrors.Wrap(err, platformErrors.ErrCodeInternal, "Failed to list categories"))
		return
	}

	// Return categories
	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"categories": categories,
		"count":      len(categories),
	})
}

// writeJSON writes a JSON response.
func (h *APIHandler) writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		fmt.Printf("Error encoding JSON response: %v\n", err)
	}
}

// writeError writes an error response using the platform error system.
func (h *APIHandler) writeError(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")

	status := platformErrors.HTTPStatus(err)
	w.WriteHeader(status)

	errResp := platformErrors.ToHTTPResponse(err)
	if encErr := json.NewEncoder(w).Encode(errResp); encErr != nil {
		fmt.Printf("Error encoding error response: %v\n", encErr)
	}
}
