// Package views provides centralized HTTP page handlers for the frontend.
// It separates page rendering concerns from API endpoint logic.
package views

import (
	"context"
	"forum/internal/modules/user/domain"
)

// contextKey is a private type for context keys to avoid collisions.
type contextKey string

const (
	// userContextKey is the key for storing user info in request context.
	userContextKey contextKey = "user"
)

// ContextUser represents minimal user information stored in request context.
type ContextUser struct {
	ID       int
	Username string
	Email    string
	Role     domain.UserRole
}

// WithUser adds user information to the request context.
func WithUser(ctx context.Context, user *ContextUser) context.Context {
	return context.WithValue(ctx, userContextKey, user)
}

// GetUser retrieves user information from the request context.
// Returns nil if no user is authenticated.
func GetUser(ctx context.Context) *ContextUser {
	user, ok := ctx.Value(userContextKey).(*ContextUser)
	if !ok {
		return nil
	}
	return user
}

// IsAuthenticated checks if a user is authenticated in the context.
func IsAuthenticated(ctx context.Context) bool {
	return GetUser(ctx) != nil
}
