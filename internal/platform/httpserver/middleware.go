// Package httpserver provides HTTP server setup and middleware management.
package httpserver

import (
	"net/http"
	"sync"
	"time"
)

// Middleware is a function that wraps an http.Handler.
// It can modify the request/response or perform actions before/after the handler.
type Middleware func(http.Handler) http.Handler

// Chain creates a middleware chain from multiple middleware functions.
// Middleware is executed in the order provided.
func Chain(middlewares ...Middleware) Middleware {
	return func(final http.Handler) http.Handler {
		for i := len(middlewares) - 1; i >= 0; i-- {
			final = middlewares[i](final)
		}
		return final
	}
}

// Recovery middleware recovers from panics and returns a 500 error.
func Recovery() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					// Log the panic
					// TODO: Use structured logger when available in context
					// For now, use basic logging
					// lgr := logger.FromContext(r.Context())
					// lgr.Error("Panic recovered", logger.Any("error", err), logger.String("path", r.URL.Path))

					// Return 500 Internal Server Error
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusInternalServerError)
					w.Write([]byte(`{"error":"Internal server error"}`))
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

// Logger middleware logs HTTP requests and responses.
func Logger() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Record start time
			start := time.Now()

			// Create a response writer wrapper to capture status code
			rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

			// Call the next handler
			next.ServeHTTP(rw, r)

			// Calculate duration
			_ = time.Since(start)

			// Log request details
			// TODO: Use structured logger when available in context
			// lgr := logger.FromContext(r.Context())
			// lgr.Info("HTTP request",
			// 	logger.String("method", r.Method),
			// 	logger.String("path", r.URL.Path),
			// 	logger.Int("status", rw.statusCode),
			// 	logger.Duration("duration", time.Since(start)),
			// 	logger.String("remote_addr", r.RemoteAddr),
			// )
		})
	}
}

// responseWriter wraps http.ResponseWriter to capture the status code.
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

// WriteHeader captures the status code and calls the original WriteHeader.
func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// CORS middleware adds CORS headers to responses.
func CORS(allowedOrigins []string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")

			// Check if origin is allowed
			allowed := false
			for _, allowedOrigin := range allowedOrigins {
				if allowedOrigin == "*" || allowedOrigin == origin {
					allowed = true
					break
				}
			}

			if allowed {
				if origin != "" {
					w.Header().Set("Access-Control-Allow-Origin", origin)
				} else if len(allowedOrigins) > 0 && allowedOrigins[0] == "*" {
					w.Header().Set("Access-Control-Allow-Origin", "*")
				}
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
				w.Header().Set("Access-Control-Allow-Credentials", "true")
				w.Header().Set("Access-Control-Max-Age", "3600")
			}

			// Handle preflight requests
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// RateLimit middleware limits the number of requests per time window.
func RateLimit(requests int, window int) Middleware {
	// Simple in-memory rate limiter using a map of client IP -> request times
	type clientRateLimit struct {
		requests []time.Time
		mu       sync.Mutex
	}

	clients := make(map[string]*clientRateLimit)
	var mu sync.Mutex

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Get client IP (simplified - in production, handle X-Forwarded-For)
			clientIP := r.RemoteAddr

			mu.Lock()
			client, exists := clients[clientIP]
			if !exists {
				client = &clientRateLimit{
					requests: make([]time.Time, 0, requests),
				}
				clients[clientIP] = client
			}
			mu.Unlock()

			client.mu.Lock()
			defer client.mu.Unlock()

			now := time.Now()
			windowStart := now.Add(-time.Duration(window) * time.Second)

			// Remove old requests outside the window
			validRequests := make([]time.Time, 0, len(client.requests))
			for _, reqTime := range client.requests {
				if reqTime.After(windowStart) {
					validRequests = append(validRequests, reqTime)
				}
			}
			client.requests = validRequests

			// Check if rate limit exceeded
			if len(client.requests) >= requests {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusTooManyRequests)
				w.Write([]byte(`{"error":"Rate limit exceeded"}`))
				return
			}

			// Add current request
			client.requests = append(client.requests, now)

			next.ServeHTTP(w, r)
		})
	}
}

// Authentication middleware checks if the request has a valid session.
// TODO: Implement session validation.
func Authentication() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Implementation placeholder
			// Validate session cookie
			// Add user info to request context
			next.ServeHTTP(w, r)
		})
	}
}

// Authorization middleware checks if the user has the required permissions.
// TODO: Implement authorization checks.
func Authorization(requiredRole string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Implementation placeholder
			// Check user role from context
			// Reject if insufficient permissions
			next.ServeHTTP(w, r)
		})
	}
}
