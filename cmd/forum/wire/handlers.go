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
	"forum/internal/views"
)

// Handlers holds all HTTP handler instances.
type Handlers struct {
	// API Handlers (JSON responses for backend endpoints)
	AuthAPI *authAdapters.APIHandler
	PostAPI *postAdapters.APIHandler

	// Page Handlers (HTML responses for frontend pages)
	AuthPages *views.AuthPages
	PostPages *views.PostPages

	// Legacy handlers (to be migrated)
	Comment      *commentAdapters.HTTPHandler
	Reaction     *reactionAdapters.HTTPHandler
	Moderation   *moderationAdapters.HTTPHandler
	Notification *notificationAdapters.HTTPHandler
	User         *userAdapters.HTTPHandler
}

// initHandlers creates all HTTP handler instances with unified dependency injection.
func initHandlers(services *ServiceContainer) *Handlers {
	// Parse templates once and share between handlers that need them
	templates, err := template.ParseGlob("templates/*.html")
	if err != nil {
		panic(err)
	}

	return &Handlers{
		// API Handlers
		AuthAPI: authAdapters.NewAPIHandler(services),
		PostAPI: postAdapters.NewAPIHandler(services),

		// Page Handlers
		AuthPages: views.NewAuthPages(services.Auth(), templates),
		PostPages: views.NewPostPages(
			services.Post(),
			services.Category(),
			services.Auth(),
			services.User(),
			templates,
		),

		// Legacy handlers
		Comment:      commentAdapters.NewHTTPHandler(services, templates),
		Reaction:     reactionAdapters.NewHTTPHandler(services, templates),
		Moderation:   moderationAdapters.NewHTTPHandler(services, templates),
		Notification: notificationAdapters.NewHTTPHandler(services, templates),
		User:         userAdapters.NewHTTPHandler(services, templates),
	}
}
