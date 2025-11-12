// Package views provides centralized HTTP page handlers for the frontend.
package views

import (
	"html/template"
	"net/http"

	authPorts "forum/internal/modules/auth/ports"
	"forum/internal/modules/post/domain"
	postPorts "forum/internal/modules/post/ports"
	userPorts "forum/internal/modules/user/ports"
)

// PostPages handles rendering of post-related pages.
type PostPages struct {
	postService     postPorts.PostService
	categoryService postPorts.CategoryService
	authService     authPorts.AuthService
	userService     userPorts.UserService
	templates       *template.Template
}

// NewPostPages creates a new post pages handler.
func NewPostPages(
	postService postPorts.PostService,
	categoryService postPorts.CategoryService,
	authService authPorts.AuthService,
	userService userPorts.UserService,
	templates *template.Template,
) *PostPages {
	return &PostPages{
		postService:     postService,
		categoryService: categoryService,
		authService:     authService,
		userService:     userService,
		templates:       templates,
	}
}

// HomePage handles the homepage rendering with post list.
func (h *PostPages) HomePage(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	ctx := r.Context()

	// Get current user from context (set by authentication middleware)
	var currentUser interface{} = nil
	contextUser := GetUser(ctx)
	if contextUser != nil {
		currentUser = map[string]interface{}{
			"ID":       contextUser.ID,
			"Username": contextUser.Username,
			"Email":    contextUser.Email,
			"Role":     contextUser.Role,
		}
	}

	// Parse filter parameters
	category := r.URL.Query().Get("category")
	myPosts := r.URL.Query().Get("my_posts") == "true"
	likedPosts := r.URL.Query().Get("liked_posts") == "true"

	// Build filter
	filter := postPorts.PostFilter{
		Limit: 50, // Default limit
	}

	if category != "" {
		filter.Categories = []string{category}
	}

	if myPosts && contextUser != nil {
		// filter.UserID = contextUser.ID
	}

	if likedPosts && contextUser != nil {
		// filter.LikedByUserID = contextUser.ID
	}

	// Fetch posts
	posts, err := h.postService.ListPosts(ctx, filter)
	if err != nil {
		http.Error(w, "Failed to load posts", http.StatusInternalServerError)
		return
	}

	// Fetch all categories for filter dropdown
	var categories []*domain.Category
	if h.categoryService != nil {
		categories, err = h.categoryService.List(ctx)
		if err != nil {
			// Log error but continue - categories are not critical
			categories = []*domain.Category{}
		}
	}

	// Prepare template data for home page
	data := map[string]interface{}{
		"Title":            "Home",
		"Posts":            posts,
		"Categories":       categories,
		"SelectedCategory": category,
		"MyPosts":          myPosts,
		"LikedPosts":       likedPosts,
		"User":             currentUser,
	}

	// Render template
	if err := h.templates.ExecuteTemplate(w, "base.html", data); err != nil {
		http.Error(w, "Failed to render page", http.StatusInternalServerError)
		return
	}
}

// PostDetailPage renders a single post detail page.
func (h *PostPages) PostDetailPage(w http.ResponseWriter, r *http.Request) {
	// TODO: Extract post ID from URL
	// TODO: Fetch post with comments
	// TODO: Render post detail template
	http.Error(w, "Not implemented", http.StatusNotImplemented)
}

// CreatePostPage renders the post creation form page.
func (h *PostPages) CreatePostPage(w http.ResponseWriter, r *http.Request) {
	// TODO: Fetch categories for dropdown
	// TODO: Render create post template
	http.Error(w, "Not implemented", http.StatusNotImplemented)
}

// RegisterRoutes registers all post page routes.
func (h *PostPages) RegisterRoutes(router *http.ServeMux) {
	router.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.HomePage(w, r)
	})

	// TODO: Add more routes as needed
	// router.HandleFunc("/posts/new", h.CreatePostPage)
	// router.HandleFunc("/posts/view", h.PostDetailPage)
}
