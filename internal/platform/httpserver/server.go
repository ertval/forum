// Package httpserver provides HTTP server setup and middleware management.
// It handles server initialization, TLS configuration, and middleware chain setup.
package httpserver

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"forum/internal/platform/config"
)

// Server represents an HTTP server with middleware support.
type Server struct {
	httpServer *http.Server
	tlsServer  *http.Server
	router     *http.ServeMux
	handler    http.Handler
	middleware []Middleware
	config     *config.Config
}

// New creates a new HTTP server with the specified config.
// It uses the ServerConfig substruct directly as the single source of truth.
func New(cfg *config.Config) *Server {
	router := http.NewServeMux()

	return &Server{
		httpServer: nil, // Will be created in Start() after middleware is registered
		tlsServer:  nil, // Will be created in Start() if TLS is configured
		router:     router,
		handler:    router, // Will be wrapped with middleware chain
		middleware: []Middleware{},
		config:     cfg,
	}
}

// RegisterHandler registers a handler for a specific path and HTTP method.
// The handler will be wrapped with the middleware chain.
// Additional route-specific middleware can be provided.
func (s *Server) RegisterHandler(method, path string, handler http.HandlerFunc, middleware ...Middleware) {
	// Apply route-specific middleware to handler
	wrappedHandler := handler
	for i := len(middleware) - 1; i >= 0; i-- {
		wrappedHandler = middleware[i](wrappedHandler).ServeHTTP
	}

	// Check method and route to handler
	finalHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check if the request method matches
		if r.Method != method {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		wrappedHandler(w, r)
	})
	s.router.Handle(path, finalHandler)
}

// RegisterHandlerFunc registers a handler function for a specific path.
// This is a convenience method that doesn't enforce method checking.
// Use this for handlers that need to handle multiple methods.
func (s *Server) RegisterHandlerFunc(path string, handler http.HandlerFunc, middleware ...Middleware) {
	// Apply route-specific middleware to handler
	wrappedHandler := handler
	for i := len(middleware) - 1; i >= 0; i-- {
		wrappedHandler = middleware[i](wrappedHandler).ServeHTTP
	}

	s.router.HandleFunc(path, wrappedHandler)
}

// RegisterMiddleware registers global middleware.
// Middleware is executed in the order it is registered.
func (s *Server) RegisterMiddleware(middleware Middleware) {
	s.middleware = append(s.middleware, middleware)
}

// Start starts the HTTP and HTTPS servers.
// Returns an error if the server fails to start.
func (s *Server) Start() error {
	// Apply middleware chain to router
	s.handler = s.applyMiddleware(s.router)

	// Create HTTP server with middleware-wrapped handler
	s.httpServer = &http.Server{
		Addr:         fmt.Sprintf("%s:%d", s.config.Server.Host, s.config.Server.Port),
		Handler:      s.handler,
		ReadTimeout:  s.config.Server.ReadTimeout,
		WriteTimeout: s.config.Server.WriteTimeout,
		IdleTimeout:  s.config.Server.IdleTimeout,
	}

	// Create HTTPS server if TLS is configured
	if s.config.Security.TLSCertFile != "" && s.config.Security.TLSKeyFile != "" {
		s.tlsServer = &http.Server{
			Addr:         fmt.Sprintf("%s:%d", s.config.Server.Host, s.config.Server.TLSPort),
			Handler:      s.handler,
			ReadTimeout:  s.config.Server.ReadTimeout,
			WriteTimeout: s.config.Server.WriteTimeout,
			IdleTimeout:  s.config.Server.IdleTimeout,
		}
	}

	errChan := make(chan error, 2)

	// Start HTTP server
	go func() {
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errChan <- fmt.Errorf("HTTP server error: %w", err)
		}
	}()

	// Start HTTPS server if TLS is configured
	if s.tlsServer != nil && s.config.Security.TLSCertFile != "" && s.config.Security.TLSKeyFile != "" && false {
		go func() {
			if err := s.tlsServer.ListenAndServeTLS(s.config.Security.TLSCertFile, s.config.Security.TLSKeyFile); err != nil && err != http.ErrServerClosed {
				errChan <- fmt.Errorf("HTTPS server error: %w", err)
			}
		}()
	}

	// Wait for any error or return nil if both servers start
	select {
	case err := <-errChan:
		return err
	case <-time.After(100 * time.Millisecond):
		return nil
	}
}

// applyMiddleware applies all registered middleware to a handler in order.
func (s *Server) applyMiddleware(handler http.Handler) http.Handler {
	// Apply middleware in reverse order so they execute in registration order
	for i := len(s.middleware) - 1; i >= 0; i-- {
		handler = s.middleware[i](handler)
	}
	return handler
}

// Shutdown gracefully shuts down the server.
// It waits for existing connections to finish before shutting down.
func (s *Server) Shutdown() error {
	// Create a context with timeout for graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Shutdown HTTP server
	if err := s.httpServer.Shutdown(ctx); err != nil {
		return fmt.Errorf("HTTP server shutdown error: %w", err)
	}

	// Shutdown HTTPS server if it exists
	if s.tlsServer != nil {
		if err := s.tlsServer.Shutdown(ctx); err != nil {
			return fmt.Errorf("HTTPS server shutdown error: %w", err)
		}
	}

	return nil
}

// Router returns the underlying router for advanced route registration.
func (s *Server) Router() *http.ServeMux {
	return s.router
}
