// OUTPUT ADAPTER - SQLite Repository
// Package adapters implements the SQLite repository for reactions.
package adapters

import (
	"context"
	"database/sql"
	"fmt"
	"forum/internal/modules/reaction/domain"
	"forum/internal/modules/reaction/ports"
	"github.com/gofrs/uuid/v5"
)

// SQLiteReactionRepository implements the ReactionRepository interface using SQLite.
type SQLiteReactionRepository struct {
	db *sql.DB
}

// NewSQLiteReactionRepository creates a new SQLite reaction repository.
func NewSQLiteReactionRepository(db *sql.DB) ports.ReactionRepository {
	return &SQLiteReactionRepository{db: db}
}

// Create stores a new reaction in the database.
func (r *SQLiteReactionRepository) Create(ctx context.Context, reaction *domain.Reaction) error {
	// Resolve the public target ID to internal target ID if PublicTargetID is provided
	if reaction.PublicTargetID != "" {
		var query string
		switch reaction.TargetType {
		case "post":
			query = "SELECT id FROM posts WHERE public_id = ?"
		case "comment":
			query = "SELECT id FROM comments WHERE public_id = ?"
		default:
			return domain.ErrInvalidTarget
		}

		var targetID int
		err := r.db.QueryRowContext(ctx, query, reaction.PublicTargetID).Scan(&targetID)
		if err != nil {
			if err == sql.ErrNoRows {
				return domain.ErrReactionNotFound // Target doesn't exist
			}
			return err
		}
		reaction.TargetID = targetID
	} else if reaction.TargetID == 0 {
		// If no public target ID is provided, TargetID must be set
		return fmt.Errorf("either PublicTargetID or TargetID must be set")
	}

	// Generate UUID for PublicID
	u, err := uuid.NewV4()
	if err != nil {
		return err
	}
	publicID := u.String()
	reaction.PublicID = publicID

	// Execute the insert query
	_, err = r.db.ExecContext(ctx, `
		INSERT INTO reactions (public_id, user_id, target_id, target_type, type, created_at)
		VALUES (?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
	`, publicID, reaction.UserID, reaction.TargetID, reaction.TargetType, string(reaction.Type))

	return err
}

// DeleteByTargetPublicID removes a user's reaction from a target by target's public UUID.
func (r *SQLiteReactionRepository) DeleteByTargetPublicID(ctx context.Context, userID int, targetPublicID string, targetType string) error {
	// Get internal target ID based on the target type
	var targetID int
	var query string
	switch targetType {
	case "post":
		query = "SELECT id FROM posts WHERE public_id = ?"
	case "comment":
		query = "SELECT id FROM comments WHERE public_id = ?"
	default:
		return domain.ErrInvalidTarget
	}

	err := r.db.QueryRowContext(ctx, query, targetPublicID).Scan(&targetID)
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.ErrReactionNotFound
		}
		return err
	}

	// Delete the reaction
	_, err = r.db.ExecContext(ctx, `
		DELETE FROM reactions
		WHERE user_id = ? AND target_id = ? AND target_type = ?
	`, userID, targetID, targetType)

	return err
}

// GetByTargetPublicID retrieves all reactions for a specific target by its public UUID.
func (r *SQLiteReactionRepository) GetByTargetPublicID(ctx context.Context, targetPublicID string, targetType string) ([]*domain.Reaction, error) {
	// Get internal target ID based on the target type
	var targetID int
	var query string
	switch targetType {
	case "post":
		query = "SELECT id FROM posts WHERE public_id = ?"
	case "comment":
		query = "SELECT id FROM comments WHERE public_id = ?"
	default:
		return nil, domain.ErrInvalidTarget
	}

	err := r.db.QueryRowContext(ctx, query, targetPublicID).Scan(&targetID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrReactionNotFound
		}
		return nil, err
	}

	// Query reactions for the target
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, public_id, user_id, target_id, target_type, type, created_at
		FROM reactions
		WHERE target_id = ? AND target_type = ?
	`, targetID, targetType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reactions []*domain.Reaction
	for rows.Next() {
		var reaction domain.Reaction
		err := rows.Scan(
			&reaction.ID,
			&reaction.PublicID,
			&reaction.UserID,
			&reaction.TargetID,
			&reaction.TargetType,
			&reaction.Type,
			&reaction.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		reactions = append(reactions, &reaction)
	}

	return reactions, nil
}

// GetByUserAndTargetPublicID retrieves a user's reaction for a specific target by target's public UUID.
func (r *SQLiteReactionRepository) GetByUserAndTargetPublicID(ctx context.Context, userID int, targetPublicID string, targetType string) (*domain.Reaction, error) {
	// Get internal target ID based on the target type
	var targetID int
	var query string
	switch targetType {
	case "post":
		query = "SELECT id FROM posts WHERE public_id = ?"
	case "comment":
		query = "SELECT id FROM comments WHERE public_id = ?"
	default:
		return nil, domain.ErrInvalidTarget
	}

	err := r.db.QueryRowContext(ctx, query, targetPublicID).Scan(&targetID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrReactionNotFound
		}
		return nil, err
	}

	// Query for the user's reaction to this target
	row := r.db.QueryRowContext(ctx, `
		SELECT id, public_id, user_id, target_id, target_type, type, created_at
		FROM reactions
		WHERE user_id = ? AND target_id = ? AND target_type = ?
	`, userID, targetID, targetType)

	var reaction domain.Reaction
	err = row.Scan(
		&reaction.ID,
		&reaction.PublicID,
		&reaction.UserID,
		&reaction.TargetID,
		&reaction.TargetType,
		&reaction.Type,
		&reaction.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrReactionNotFound
		}
		return nil, err
	}

	return &reaction, nil
}

// CountByTargetPublicID returns the number of reactions of a specific type for a target by its public UUID.
func (r *SQLiteReactionRepository) CountByTargetPublicID(ctx context.Context, targetPublicID string, targetType string, reactionType domain.ReactionType) (int, error) {
	// Validate reaction type
	if reactionType != domain.ReactionLike && reactionType != domain.ReactionDislike {
		return 0, domain.ErrInvalidReactionType
	}

	// Get internal target ID based on the target type
	var targetID int
	var query string
	switch targetType {
	case "post":
		query = "SELECT id FROM posts WHERE public_id = ?"
	case "comment":
		query = "SELECT id FROM comments WHERE public_id = ?"
	default:
		return 0, domain.ErrInvalidTarget
	}

	err := r.db.QueryRowContext(ctx, query, targetPublicID).Scan(&targetID)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, nil // Return 0 if target doesn't exist, rather than error
		}
		return 0, err
	}

	// Count the reactions
	var count int
	err = r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM reactions
		WHERE target_id = ? AND target_type = ? AND type = ?
	`, targetID, targetType, string(reactionType)).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}
