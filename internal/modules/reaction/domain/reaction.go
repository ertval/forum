// Package domain contains core entities for the reaction module.
package domain

import "time"

// ReactionType represents the type of reaction (like or dislike).
type ReactionType string

const (
	// ReactionLike represents a positive reaction.
	ReactionLike ReactionType = "like"

	// ReactionDislike represents a negative reaction.
	ReactionDislike ReactionType = "dislike"
)

// Reaction represents a user's reaction to a post or comment.
type Reaction struct {
	ID         int          `json:"-"`           // Internal unique identifier (INT PRIMARY KEY)
	PublicID   string       `json:"id"`          // Public UUID identifier (exposed in API)
	UserID     int          `json:"-"`           // Internal ID of the user who reacted
	TargetID   int          `json:"-"`           // Internal ID of the target (post or comment)
	TargetType string       `json:"target_type"` // Type of target: "post" or "comment"
	Type       ReactionType `json:"type"`        // Type of reaction: like or dislike
	CreatedAt  time.Time    `json:"created_at"`  // Reaction creation timestamp
	// For API responses - public UUIDs of related entities
	PublicUserID   string `json:"user_id,omitempty"`   // Public UUID of the user
	PublicTargetID string `json:"target_id,omitempty"` // Public UUID of target
}

// IsValid checks if the reaction is valid.
func (r *Reaction) IsValid() bool {
	// Check target type is "post" or "comment"
	if r.TargetType != "post" && r.TargetType != "comment" {
		return false
	}

	// Check reaction type is "like" or "dislike"
	if r.Type != ReactionLike && r.Type != ReactionDislike {
		return false
	}

	// Check that required fields are not empty
	if r.UserID == 0 || r.TargetID == 0 {
		return false
	}

	return true
}
