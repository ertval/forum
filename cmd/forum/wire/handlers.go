// INPUT ADAPTERS - HTTP Handler Initialization
package wire

import (
	"html/template"

	authAdapters "forum/internal/modules/auth/adapters"
	commentAdapters "forum/internal/modules/comment/adapters"
	moderationAdapters "forum/internal/modules/moderation/adapters"
	notificationAdapters "forum/internal/modules/notification/adapters"
	postAdapters "forum/internal/modules/post/adapters"
	reactionAdapters "forum/internal/modules/reaction/adapters"
	userAdapters "forum/internal/modules/user/adapters"
	"forum/internal/platform/config"
)

// Handlers holds all HTTP handler instances (both API and Page handlers).
type Handlers struct {
	// API Handlers
	AuthAPI         *authAdapters.APIHandler
	UserAPI         *userAdapters.APIHandler
	PostAPI         *postAdapters.APIHandler
	CommentAPI      *commentAdapters.APIHandler
	ReactionAPI     *reactionAdapters.APIHandler
	ModerationAPI   *moderationAdapters.APIHandler
	NotificationAPI *notificationAdapters.APIHandler

	// Page Handlers
	AuthPage         *authAdapters.PageHandler
	UserPage         *userAdapters.PageHandler
	PostPage         *postAdapters.PageHandler
	CommentPage      *commentAdapters.PageHandler
	ReactionPage     *reactionAdapters.PageHandler
	ModerationPage   *moderationAdapters.PageHandler
	NotificationPage *notificationAdapters.PageHandler
}

// initHandlers creates all HTTP handler instances with unified dependency injection.
func initHandlers(services *ServiceContainer, cfg *config.Config) *Handlers {
	// Parse templates with proper associations
	// Load base template first
	templates := template.Must(template.New("").ParseFiles(
		"templates/base.html",
		"templates/home.html",
		"templates/login.html",
		"templates/register.html",
		"templates/post_create.html",
		"templates/post_edit.html",
		"templates/post_view.html",
	))

	return &Handlers{
		// Initialize API Handlers
		AuthAPI:         authAdapters.NewAPIHandler(services, cfg),
		UserAPI:         userAdapters.NewAPIHandler(services, cfg),
		PostAPI:         postAdapters.NewAPIHandler(services, cfg),
		CommentAPI:      commentAdapters.NewAPIHandler(services, cfg),
		ReactionAPI:     reactionAdapters.NewAPIHandler(services, cfg),
		ModerationAPI:   moderationAdapters.NewAPIHandler(services, cfg),
		NotificationAPI: notificationAdapters.NewAPIHandler(services, cfg),

		// Initialize Page Handlers
		AuthPage:         authAdapters.NewPageHandler(services, templates, cfg),
		UserPage:         userAdapters.NewPageHandler(services, templates, cfg),
		PostPage:         postAdapters.NewPageHandler(services, templates, cfg),
		CommentPage:      commentAdapters.NewPageHandler(services, templates, cfg),
		ReactionPage:     reactionAdapters.NewPageHandler(services, templates, cfg),
		ModerationPage:   moderationAdapters.NewPageHandler(services, templates, cfg),
		NotificationPage: notificationAdapters.NewPageHandler(services, templates, cfg),
	}
}
