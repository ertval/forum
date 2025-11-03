// Package httpserver provides HTTP server setup and middleware management.
// It handles server initialization, TLS configuration, and middleware chain setup.
package httpserver

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"
)

// Server represents an HTTP server with middleware support.
type Server struct {
	httpServer  *http.Server
	tlsServer   *http.Server
	router      *http.ServeMux
	handler     http.Handler
	middlewares []Middleware
	config      Config
}

// Config contains HTTP and HTTPS server configuration.
type Config struct {
	Host         string
	Port         int
	TLSPort      int
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
	TLSCertFile  string
	TLSKeyFile   string
}

// New creates a new HTTP server with the specified configuration.
func New(cfg Config) *Server {
	router := http.NewServeMux()

	server := &Server{
		router:      router,
		handler:     router,
		middlewares: []Middleware{},
		config:      cfg,
	}

	// Initialize HTTP server
	addr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	server.httpServer = &http.Server{
		Addr:         addr,
		Handler:      router, // Will be updated when middleware is registered
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	}

	// Initialize HTTPS server if TLS is configured
	if cfg.TLSCertFile != "" && cfg.TLSKeyFile != "" {
		tlsAddr := fmt.Sprintf("%s:%d", cfg.Host, cfg.TLSPort)
		server.tlsServer = &http.Server{
			Addr:         tlsAddr,
			Handler:      router, // Will be updated when middleware is registered
			ReadTimeout:  cfg.ReadTimeout,
			WriteTimeout: cfg.WriteTimeout,
			IdleTimeout:  cfg.IdleTimeout,
		}
	}

	return server
}

// RegisterMiddleware registers global middleware.
// Middleware is executed in the order it is registered.
func (s *Server) RegisterMiddleware(middleware Middleware) {
	s.middlewares = append(s.middlewares, middleware)
	// Rebuild handler chain with new middleware
	s.handler = Chain(s.middlewares...)(s.router)
	// Update server handlers
	s.httpServer.Handler = s.handler
	if s.tlsServer != nil {
		s.tlsServer.Handler = s.handler
	}
}

// Start starts the HTTP and HTTPS servers.
// Returns an error if the server fails to start.
func (s *Server) Start() error {
	// Apply final middleware chain to router
	s.handler = Chain(s.middlewares...)(s.router)
	s.httpServer.Handler = s.handler
	if s.tlsServer != nil {
		s.tlsServer.Handler = s.handler
	}

	// Start HTTP server in goroutine
	go func() {
		fmt.Printf("HTTP server listening on %s\n", s.httpServer.Addr)
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Fprintf(os.Stderr, "HTTP server error: %v\n", err)
		}
	}()

	// Start HTTPS server if configured
	if s.tlsServer != nil {
		go func() {
			fmt.Printf("HTTPS server listening on %s\n", s.tlsServer.Addr)
			if err := s.tlsServer.ListenAndServeTLS(s.config.TLSCertFile, s.config.TLSKeyFile); err != nil && err != http.ErrServerClosed {
				fmt.Fprintf(os.Stderr, "HTTPS server error: %v\n", err)
			}
		}()
	}

	return nil
}

// Shutdown gracefully shuts down the server.
// It waits for existing connections to finish before shutting down.
func (s *Server) Shutdown() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Shutdown HTTP server
	if s.httpServer != nil {
		if err := s.httpServer.Shutdown(ctx); err != nil {
			return fmt.Errorf("failed to shutdown HTTP server: %w", err)
		}
	}

	// Shutdown HTTPS server
	if s.tlsServer != nil {
		if err := s.tlsServer.Shutdown(ctx); err != nil {
			return fmt.Errorf("failed to shutdown HTTPS server: %w", err)
		}
	}

	return nil
}

// Router returns the underlying router for advanced route registration.
func (s *Server) Router() *http.ServeMux {
	return s.router
}
