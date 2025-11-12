// Package domain contains the core business entities for the auth module.
// Domain entities represent the fundamental concepts of authentication and sessions.
package domain

import (
	"time"
)

// Session represents an authenticated user session.
// Sessions are created when a user logs in and expire after a certain duration.
type Session struct {
	ID        int       // Unique session identifier (auto-increment)
	UserID    int       // ID of the authenticated user
	Token     string    // Session token stored in cookie (UUID)
	ExpiresAt time.Time // Session expiration time
	CreatedAt time.Time // Session creation time
	IPAddress string    // IP address of the client
	UserAgent string    // User agent string of the client
}

// IsExpired checks if the session has expired.
func (s *Session) IsExpired() bool {
	return time.Now().After(s.ExpiresAt)
}

// IsValid checks if the session is valid (not expired and has required fields).
func (s *Session) IsValid() bool {
	return s.ID > 0 && s.UserID > 0 && s.Token != "" && !s.IsExpired()
}

// Credentials represents user credentials for authentication.
// Validation is performed in the application layer, not here.
type Credentials struct {
	Email    string // User's email address
	Password string // User's password (plaintext, will be hashed)
}
