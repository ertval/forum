// INPUT ADAPTERS - HTTP Handler Initialization
package wire

// Package wire handles dependency injection and application wiring.
// It initializes all components and returns a fully configured App instance.

import (
	"fmt"
	authAdapters "forum/internal/modules/auth/adapters"
	"forum/internal/platform/config"
	"forum/internal/platform/database"
	"forum/internal/platform/httpserver"
	"forum/internal/platform/logger"
	"net/http"
)

// App encapsulates the entire application with all its dependencies.
type App struct {
	Server   *httpserver.Server
	Database *database.Connection
	Logger   *logger.Logger
}

// Cleanup performs graceful cleanup of application resources.
func (a *App) Cleanup() error {
	a.Logger.Info("Cleaning up application resources")
	if err := a.Database.Close(); err != nil {
		a.Logger.Error("Failed to close database connection", logger.Error(err))
		return err
	}
	return nil
}

// Start starts the HTTP server.
func (a *App) Start() error {
	return a.Server.Start()
}

// Shutdown gracefully shuts down the HTTP server.
func (a *App) Shutdown() error {
	return a.Server.Shutdown()
}

// InitializeApp creates and wires all application components.
// This is the main dependency injection function called from main.go.
func InitializeApp(cfg *config.Config, lgr *logger.Logger) (*App, error) {
	lgr.Info("Initializing application components")

	// 1. Initialize Database
	db, err := initDatabase(cfg, lgr)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	// 2. Initialize Repositories (Output Adapters)
	repos := initRepositories(db.DB())

	// 3. Initialize Services (Application Layer)
	services := initServices(repos, cfg.Session.Duration)

	// 4. Initialize HTTP Handlers (Input Adapters)
	handlers := initHandlers(services)

	// 5. Initialize HTTP Server
	server := initServer(cfg, lgr, handlers, services)

	lgr.Info("Application initialization complete")

	return &App{
		Server:   server,
		Database: db,
		Logger:   lgr,
	}, nil
}

// initDatabase establishes database connection and runs migrations.
func initDatabase(cfg *config.Config, lgr *logger.Logger) (*database.Connection, error) {
	lgr.Info("Connecting to database")

	dbConn, err := database.NewConnection(cfg.Database.Path)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	lgr.Info("Running database migrations")
	migrator := database.NewMigrator(dbConn)
	if err := migrator.Migrate("./migrations"); err != nil {
		dbConn.Close()
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	return dbConn, nil
}

// initServer creates and configures the HTTP server with all routes and middleware.
func initServer(cfg *config.Config, lgr *logger.Logger, handlers *Handlers, services *ServiceContainer) *httpserver.Server {
	lgr.Info("Initializing HTTP server")

	// Create server with config as single source of truth
	server := httpserver.New(cfg)

	// Create authentication provider for middleware
	authProvider := authAdapters.NewAuthProvider(services.Auth(), services.User())

	// Register global middleware (applied to ALL routes)
	server.RegisterMiddleware(httpserver.Recovery())
	server.RegisterMiddleware(httpserver.Logger())
	server.RegisterMiddleware(httpserver.CORS([]string{"*"}))
	server.RegisterMiddleware(httpserver.RateLimit(
		cfg.Security.RateLimitRequests,
		int(cfg.Security.RateLimitWindow.Seconds()),
	))
	server.RegisterMiddleware(httpserver.Authentication(authProvider))

	// Register API routes (JSON responses)
	handlers.AuthAPI.RegisterRoutes(server.Router())
	handlers.PostAPI.RegisterRoutes(server.Router())

	// Register page routes (HTML responses)
	handlers.AuthPages.RegisterRoutes(server.Router())
	handlers.PostPages.RegisterRoutes(server.Router())

	// Register legacy module routes
	handlers.User.RegisterRoutes(server)
	handlers.Comment.RegisterRoutes(server)
	handlers.Reaction.RegisterRoutes(server)
	handlers.Moderation.RegisterRoutes(server)
	handlers.Notification.RegisterRoutes(server)

	// Serve static files
	lgr.Info("Registering static file handler")
	server.Router().Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))

	return server
}
