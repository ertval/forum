// INPUT ADAPTER - HTTP Page Handler
// Package adapters implements HTTP page handlers for post pages.
package adapters

import (
	"fmt"
	"forum/internal/platform/config"
	"html/template"
	"net/http"

	authPorts "forum/internal/modules/auth/ports"
	userPorts "forum/internal/modules/user/ports"

	postDomain "forum/internal/modules/post/domain"
	postPorts "forum/internal/modules/post/ports"
)

// PageHandler handles HTTP page requests for posts.
type PageHandler struct {
	postService     postPorts.PostService
	categoryService postPorts.CategoryService
	authService     authPorts.AuthService
	userService     userPorts.UserService
	templates       *template.Template
	config          *config.Config
}

// PageServiceContainer defines the minimal interface needed by the page handler.
type PageServiceContainer interface {
	Post() postPorts.PostService
	Category() postPorts.CategoryService
	Auth() authPorts.AuthService
	User() userPorts.UserService
}

// NewPageHandler creates a new HTTP page handler for posts.
func NewPageHandler(services PageServiceContainer, templates *template.Template, cfg *config.Config) *PageHandler {
	return &PageHandler{
		postService:     services.Post(),
		categoryService: services.Category(),
		authService:     services.Auth(),
		userService:     services.User(),
		templates:       templates,
		config:          cfg,
	}
}

// RegisterRoutes registers all post page routes.
func (h *PageHandler) RegisterRoutes(router *http.ServeMux) {
	router.HandleFunc("GET /", h.HomePage)
	router.HandleFunc("GET /posts/new", h.CreatePostPage)
	router.HandleFunc("POST /posts/new", h.CreatePostSubmit)
	router.HandleFunc("GET /posts/{id}", h.ViewPostPage)
	router.HandleFunc("GET /posts/{id}/edit", h.EditPostPage)
	router.HandleFunc("POST /posts/{id}/edit", h.EditPostSubmit)
	router.HandleFunc("POST /posts/{id}/delete", h.DeletePostSubmit)
}

// HomePage handles the homepage rendering with post list.
func (h *PageHandler) HomePage(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	ctx := r.Context()

	// Get session token from cookie
	cookie, err := r.Cookie(h.config.Session.CookieName)
	var currentUser any = nil // This will hold user info if logged in

	if err == nil && cookie.Value != "" {
		// Validate the session using the auth service
		session, err := h.authService.ValidateSession(ctx, cookie.Value)
		if err == nil && session != nil {
			// Get actual user details using user service
			user, err := h.userService.GetByID(ctx, session.UserID)
			if err == nil && user != nil {
				currentUser = map[string]interface{}{
					"ID":       user.ID,
					"Username": user.Username,
				}
			} else {
				// If we can't get user details, still create with minimal info
				currentUser = map[string]interface{}{
					"ID":       session.UserID,
					"Username": "user" + fmt.Sprintf("%d", session.UserID),
				}
			}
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

	if myPosts && currentUser != nil {
		// filter.UserID = currentUser.ID
	}

	if likedPosts && currentUser != nil {
		// filter.LikedByUserID = currentUser.ID
	}

	// Fetch posts
	posts, err := h.postService.ListPosts(ctx, filter)
	if err != nil {
		http.Error(w, "Failed to load posts", http.StatusInternalServerError)
		return
	}

	// Fetch all categories for filter dropdown
	var categories []*postDomain.Category
	if h.categoryService != nil {
		categories, err = h.categoryService.List(ctx)
		if err != nil {
			// Log error but continue - categories are not critical
			categories = []*postDomain.Category{}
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
	if err := h.templates.ExecuteTemplate(w, "home.html", data); err != nil {
		http.Error(w, "Failed to render page", http.StatusInternalServerError)
		return
	}
}

// CreatePostPage handles GET /posts/new - renders the create post form.
func (h *PageHandler) CreatePostPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Require authentication
	userID, err := h.getUserIDFromSession(r)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Get user details
	user, err := h.userService.GetByID(ctx, userID)
	if err != nil {
		http.Error(w, "Failed to get user details", http.StatusInternalServerError)
		return
	}

	// Get all categories
	categories, err := h.categoryService.List(ctx)
	if err != nil {
		http.Error(w, "Failed to load categories", http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Title":      "Create Post",
		"User":       map[string]interface{}{"ID": user.ID, "Username": user.Username},
		"Categories": categories,
		"FormData":   map[string]interface{}{},
	}

	if err := h.templates.ExecuteTemplate(w, "post_create.html", data); err != nil {
		http.Error(w, "Failed to render page", http.StatusInternalServerError)
		return
	}
}

// CreatePostSubmit handles POST /posts/new - processes post creation.
func (h *PageHandler) CreatePostSubmit(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Require authentication
	userID, err := h.getUserIDFromSession(r)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Parse form
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form data", http.StatusBadRequest)
		return
	}

	title := r.FormValue("title")
	content := r.FormValue("content")
	categories := r.Form["categories"]

	// Create post
	post, err := h.postService.CreatePost(ctx, userID, title, content, categories, nil)
	if err != nil {
		// Re-render form with error
		categoriesList, _ := h.categoryService.List(ctx)
		user, _ := h.userService.GetByID(ctx, userID)

		data := map[string]interface{}{
			"Title": "Create Post",
			"User":  map[string]interface{}{"ID": user.ID, "Username": user.Username},
			"Error": err.Error(),
			"FormData": map[string]interface{}{
				"Title":      title,
				"Content":    content,
				"Categories": categories,
			},
			"Categories": categoriesList,
		}

		h.templates.ExecuteTemplate(w, "post_create.html", data)
		return
	}

	// Redirect to the new post
	http.Redirect(w, r, fmt.Sprintf("/posts/%s", post.ID), http.StatusSeeOther)
}

// ViewPostPage handles GET /posts/{id} - renders single post view.
func (h *PageHandler) ViewPostPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Extract post ID
	postID := r.PathValue("id")
	if postID == "" {
		http.NotFound(w, r)
		return
	}

	// Get post
	post, err := h.postService.GetPost(ctx, postID)
	if err != nil {
		if err == postDomain.ErrPostNotFound {
			http.NotFound(w, r)
		} else {
			http.Error(w, "Failed to load post", http.StatusInternalServerError)
		}
		return
	}

	// Check if user is logged in
	var currentUser interface{} = nil
	cookie, err := r.Cookie(h.config.Session.CookieName)
	if err == nil && cookie.Value != "" {
		session, err := h.authService.ValidateSession(ctx, cookie.Value)
		if err == nil && session != nil {
			user, err := h.userService.GetByID(ctx, session.UserID)
			if err == nil && user != nil {
				currentUser = map[string]interface{}{
					"ID":       user.ID,
					"Username": user.Username,
				}
			}
		}
	}

	// TODO: Get comments for this post (when comment module is implemented)
	comments := []interface{}{}

	data := map[string]interface{}{
		"Title":    post.Title,
		"Post":     post,
		"Comments": comments,
		"User":     currentUser,
	}

	if err := h.templates.ExecuteTemplate(w, "post_view.html", data); err != nil {
		http.Error(w, "Failed to render page", http.StatusInternalServerError)
		return
	}
}

// EditPostPage handles GET /posts/{id}/edit - renders edit form.
func (h *PageHandler) EditPostPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Require authentication
	userID, err := h.getUserIDFromSession(r)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Extract post ID
	postID := r.PathValue("id")
	if postID == "" {
		http.NotFound(w, r)
		return
	}

	// Get post
	post, err := h.postService.GetPost(ctx, postID)
	if err != nil {
		if err == postDomain.ErrPostNotFound {
			http.NotFound(w, r)
		} else {
			http.Error(w, "Failed to load post", http.StatusInternalServerError)
		}
		return
	}

	// Check ownership
	if post.UserID != userID {
		http.Error(w, "You can only edit your own posts", http.StatusForbidden)
		return
	}

	// Get user details
	user, err := h.userService.GetByID(ctx, userID)
	if err != nil {
		http.Error(w, "Failed to get user details", http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Title": "Edit Post",
		"User":  map[string]interface{}{"ID": user.ID, "Username": user.Username},
		"Post":  post,
	}

	if err := h.templates.ExecuteTemplate(w, "post_edit.html", data); err != nil {
		http.Error(w, "Failed to render page", http.StatusInternalServerError)
		return
	}
}

// EditPostSubmit handles POST /posts/{id}/edit - processes post update.
func (h *PageHandler) EditPostSubmit(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Require authentication
	userID, err := h.getUserIDFromSession(r)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Extract post ID
	postID := r.PathValue("id")
	if postID == "" {
		http.NotFound(w, r)
		return
	}

	// Get post to check ownership
	post, err := h.postService.GetPost(ctx, postID)
	if err != nil {
		if err == postDomain.ErrPostNotFound {
			http.NotFound(w, r)
		} else {
			http.Error(w, "Failed to load post", http.StatusInternalServerError)
		}
		return
	}

	// Check ownership
	if post.UserID != userID {
		http.Error(w, "You can only edit your own posts", http.StatusForbidden)
		return
	}

	// Parse form
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form data", http.StatusBadRequest)
		return
	}

	title := r.FormValue("title")
	content := r.FormValue("content")

	// Update post
	err = h.postService.UpdatePost(ctx, postID, title, content)
	if err != nil {
		// Re-render form with error
		user, _ := h.userService.GetByID(ctx, userID)
		post.Title = title
		post.Content = content

		data := map[string]interface{}{
			"Title": "Edit Post",
			"User":  map[string]interface{}{"ID": user.ID, "Username": user.Username},
			"Post":  post,
			"Error": err.Error(),
		}

		h.templates.ExecuteTemplate(w, "post_edit.html", data)
		return
	}

	// Redirect to the post
	http.Redirect(w, r, fmt.Sprintf("/posts/%s", postID), http.StatusSeeOther)
}

// DeletePostSubmit handles POST /posts/{id}/delete - processes post deletion.
func (h *PageHandler) DeletePostSubmit(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Require authentication
	userID, err := h.getUserIDFromSession(r)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Extract post ID
	postID := r.PathValue("id")
	if postID == "" {
		http.NotFound(w, r)
		return
	}

	// Get post to check ownership
	post, err := h.postService.GetPost(ctx, postID)
	if err != nil {
		if err == postDomain.ErrPostNotFound {
			http.NotFound(w, r)
		} else {
			http.Error(w, "Failed to load post", http.StatusInternalServerError)
		}
		return
	}

	// Check ownership
	if post.UserID != userID {
		http.Error(w, "You can only delete your own posts", http.StatusForbidden)
		return
	}

	// Delete post
	err = h.postService.DeletePost(ctx, postID)
	if err != nil {
		http.Error(w, "Failed to delete post", http.StatusInternalServerError)
		return
	}

	// Redirect to home
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// getUserIDFromSession extracts user ID from session cookie.
func (h *PageHandler) getUserIDFromSession(r *http.Request) (int, error) {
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
