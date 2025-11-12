// Package httpserver provides HTTP server setup and middleware management.
package httpserver

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"runtime/debug"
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
					// Log the panic with stack trace
					log.Printf("PANIC: %v\n%s", err, debug.Stack())

					// Return 500 Internal Server Error
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusInternalServerError)
					fmt.Fprintf(w, `{"error":"Internal server error"}`)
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
			start := time.Now()

			// Create a response writer wrapper to capture status code
			wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

			// Process request
			next.ServeHTTP(wrapped, r)

			// Log request details
			duration := time.Since(start)
			log.Printf(
				"%s %s %d %v %s",
				r.Method,
				r.RequestURI,
				wrapped.statusCode,
				duration,
				r.RemoteAddr,
			)
		})
	}
}

// responseWriter wraps http.ResponseWriter to capture status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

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
			}

			// Handle preflight requests
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusOK)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// RateLimit middleware limits the number of requests per time window.
func RateLimit(requests int, windowSeconds int) Middleware {
	// Create a rate limiter with token bucket algorithm
	type visitor struct {
		tokens    int
		lastReset time.Time
	}

	var (
		visitors = make(map[string]*visitor)
		mu       sync.Mutex
	)

	// Cleanup expired visitors every minute
	go func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			mu.Lock()
			for ip, v := range visitors {
				if time.Since(v.lastReset) > time.Duration(windowSeconds)*time.Second*2 {
					delete(visitors, ip)
				}
			}
			mu.Unlock()
		}
	}()

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := r.RemoteAddr

			mu.Lock()
			v, exists := visitors[ip]
			if !exists {
				visitors[ip] = &visitor{
					tokens:    requests,
					lastReset: time.Now(),
				}
				v = visitors[ip]
			}

			// Reset tokens if window has passed
			if time.Since(v.lastReset) > time.Duration(windowSeconds)*time.Second {
				v.tokens = requests
				v.lastReset = time.Now()
			}

			// Check if tokens are available
			if v.tokens <= 0 {
				mu.Unlock()
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusTooManyRequests)
				fmt.Fprintf(w, `{"error":"Rate limit exceeded"}`)
				return
			}

			// Consume a token
			v.tokens--
			mu.Unlock()

			next.ServeHTTP(w, r)
		})
	}
}

// AuthenticationProvider defines the interface for session validation.
// This allows the middleware to be decoupled from specific auth implementations.
type AuthenticationProvider interface {
	ValidateSessionToken(ctx context.Context, token string) (userID int, username, email string, role string, err error)
}

// Authentication middleware checks if the request has a valid session.
// It validates the session token from the cookie and adds user info to the request context.
// If no valid session is found, the request continues but without user context (guest access).
func Authentication(authProvider AuthenticationProvider) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Get session token from cookie
			cookie, err := r.Cookie("session_token")
			if err != nil || cookie.Value == "" {
				// No session token, continue as guest
				next.ServeHTTP(w, r)
				return
			}

			// Validate session token
			userID, username, email, role, err := authProvider.ValidateSessionToken(r.Context(), cookie.Value)
			if err != nil {
				// Invalid or expired session, continue as guest
				// Optionally clear the invalid cookie
				http.SetCookie(w, &http.Cookie{
					Name:     "session_token",
					Value:    "",
					Path:     "/",
					MaxAge:   -1,
					HttpOnly: true,
					SameSite: http.SameSiteLaxMode,
				})
				next.ServeHTTP(w, r)
				return
			}

			// Add user info to context using views package helper
			// Note: This requires importing views package, but for modularity
			// we'll use a simple context key approach here
			type contextKey string
			const userKey contextKey = "user"

			userInfo := map[string]interface{}{
				"id":       userID,
				"username": username,
				"email":    email,
				"role":     role,
			}

			ctx := context.WithValue(r.Context(), userKey, userInfo)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireAuth middleware ensures the request has a valid authenticated session.
// If not authenticated, it returns 401 Unauthorized.
func RequireAuth() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Check if user is in context
			type contextKey string
			const userKey contextKey = "user"

			user := r.Context().Value(userKey)
			if user == nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				fmt.Fprintf(w, `{"error":"Authentication required"}`)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// Authorization middleware checks if the user has the required permissions.
// It checks user role from context and rejects if insufficient permissions.
func Authorization(requiredRoles ...string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Get user from context
			type contextKey string
			const userKey contextKey = "user"

			userVal := r.Context().Value(userKey)
			if userVal == nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				fmt.Fprintf(w, `{"error":"Authentication required"}`)
				return
			}

			userInfo, ok := userVal.(map[string]interface{})
			if !ok {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				fmt.Fprintf(w, `{"error":"Invalid user context"}`)
				return
			}

			userRole, ok := userInfo["role"].(string)
			if !ok {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				fmt.Fprintf(w, `{"error":"Invalid user role"}`)
				return
			}

			// Check if user's role is in the list of required roles
			hasPermission := false
			for _, role := range requiredRoles {
				if userRole == role {
					hasPermission = true
					break
				}
			}

			if !hasPermission {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusForbidden)
				fmt.Fprintf(w, `{"error":"Insufficient permissions"}`)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
