// Package application implements reaction service business logic.
package application

import (
	"context"
	"fmt"
	"forum/internal/modules/reaction/domain"
	"forum/internal/modules/reaction/ports"
)

// Service implements the ReactionService interface.
type Service struct {
	reactionRepo ports.ReactionRepository
}

// NewService creates a new reaction service.
func NewService(reactionRepo ports.ReactionRepository) *Service {
	return &Service{reactionRepo: reactionRepo}
}

// React adds or updates a user's reaction to a target.
// Implements toggle behavior: if user already has a different reaction, it's replaced.
func (s *Service) React(ctx context.Context, userID int, targetPublicID string, targetType string, reactionType domain.ReactionType) error {
	// Validate target type
	switch targetType {
	case "post", "comment":
		// Valid
	default:
		return domain.ErrInvalidTarget
	}

	// Validate reaction type
	switch reactionType {
	case domain.ReactionLike, domain.ReactionDislike:
		// Valid
	default:
		return domain.ErrInvalidReactionType
	}

	// Check if user already has a reaction on this target
	existingReaction, err := s.reactionRepo.GetByUserAndTargetPublicID(ctx, userID, targetPublicID, targetType)
	if err != nil && err != domain.ErrReactionNotFound {
		return err
	}

	// If no reaction exists, create the new reaction
	if existingReaction == nil {
		// The repository will handle resolving the public ID to internal ID during creation
		reaction := &domain.Reaction{
			UserID:       userID,
			PublicTargetID: targetPublicID,  // This will be used by the repository to resolve to TargetID
			TargetType:   targetType,
			Type:         reactionType,
		}
		return s.reactionRepo.Create(ctx, reaction)
	}

	// If the same reaction exists, remove it (toggle off)
	if existingReaction.Type == reactionType {
		return s.reactionRepo.DeleteByTargetPublicID(ctx, userID, targetPublicID, targetType)
	}

	// If different reaction exists, remove old and create new
	err = s.reactionRepo.DeleteByTargetPublicID(ctx, userID, targetPublicID, targetType)
	if err != nil {
		return err
	}

	// Create the new reaction
	newReaction := &domain.Reaction{
		UserID:       userID,
		PublicTargetID: targetPublicID,  // This will be used by the repository to resolve to TargetID
		TargetType:   targetType,
		Type:       reactionType,
	}
	return s.reactionRepo.Create(ctx, newReaction)
}

// RemoveReaction removes a user's reaction from a target.
func (s *Service) RemoveReaction(ctx context.Context, userID int, targetPublicID string, targetType string) error {
	return s.reactionRepo.DeleteByTargetPublicID(ctx, userID, targetPublicID, targetType)
}

// GetReactions retrieves all reactions for a target.
func (s *Service) GetReactions(ctx context.Context, targetPublicID string, targetType string) ([]*domain.Reaction, error) {
	return s.reactionRepo.GetByTargetPublicID(ctx, targetPublicID, targetType)
}

// CountReactions returns the count of likes and dislikes for a target.
func (s *Service) CountReactions(ctx context.Context, targetPublicID string, targetType string) (likes, dislikes int, err error) {
	// Count likes
	likes, err = s.reactionRepo.CountByTargetPublicID(ctx, targetPublicID, targetType, domain.ReactionLike)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to count likes: %w", err)
	}

	// Count dislikes
	dislikes, err = s.reactionRepo.CountByTargetPublicID(ctx, targetPublicID, targetType, domain.ReactionDislike)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to count dislikes: %w", err)
	}

	return likes, dislikes, nil
}
