// Package adapters provides implementations for authentication middleware.
package adapters

import (
	"context"
	"forum/internal/modules/auth/ports"
	userPorts "forum/internal/modules/user/ports"
)

// AuthProvider implements the AuthenticationProvider interface for the middleware.
// It bridges the auth service to the HTTP middleware layer.
type AuthProvider struct {
	authService ports.AuthService
	userService userPorts.UserService
}

// NewAuthProvider creates a new authentication provider for middleware.
func NewAuthProvider(authService ports.AuthService, userService userPorts.UserService) *AuthProvider {
	return &AuthProvider{
		authService: authService,
		userService: userService,
	}
}

// ValidateSessionToken validates a session token and returns user information.
// This is used by the Authentication middleware to populate request context.
func (p *AuthProvider) ValidateSessionToken(ctx context.Context, token string) (userID int, username, email string, role string, err error) {
	// Validate session using auth service
	session, err := p.authService.ValidateSession(ctx, token)
	if err != nil {
		return 0, "", "", "", err
	}

	// Get user details using user service
	user, err := p.userService.GetByID(ctx, session.UserID)
	if err != nil {
		return 0, "", "", "", err
	}

	return user.ID, user.Username, user.Email, string(user.Role), nil
}
