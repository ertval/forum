// Package application implements the post service business logic.
package application

import (
	"context"
	"fmt"
	"time"

	"github.com/gofrs/uuid/v5"

	"forum/internal/modules/post/domain"
	"forum/internal/modules/post/ports"
)

// Service implements the PostService interface.
type Service struct {
	postRepo     ports.PostRepository
	categoryRepo ports.CategoryRepository
}

// NewService creates a new post service.
func NewService(postRepo ports.PostRepository, categoryRepo ports.CategoryRepository) *Service {
	return &Service{
		postRepo:     postRepo,
		categoryRepo: categoryRepo,
	}
}

// CategoryService implements the CategoryService interface.
type CategoryService struct {
	categoryRepo ports.CategoryRepository
}

// NewCategoryService creates a new category service.
func NewCategoryService(categoryRepo ports.CategoryRepository) ports.CategoryService {
	return &CategoryService{
		categoryRepo: categoryRepo,
	}
}

// Create creates a new category.
func (s *CategoryService) Create(ctx context.Context, name, description string) (*domain.Category, error) {
	// Generate UUID for category
	id, err := uuid.NewV4()
	if err != nil {
		return nil, fmt.Errorf("failed to generate category ID: %w", err)
	}

	category := &domain.Category{
		ID:          id.String(),
		Name:        name,
		Description: description,
		CreatedAt:   time.Now(),
	}

	// Validate category
	if err := category.Validate(); err != nil {
		return nil, err
	}

	if err := s.categoryRepo.Create(ctx, category); err != nil {
		return nil, err
	}

	return category, nil
}

// Get retrieves a category by ID.
func (s *CategoryService) Get(ctx context.Context, categoryID string) (*domain.Category, error) {
	return s.categoryRepo.GetByID(ctx, categoryID)
}

// List retrieves all categories.
func (s *CategoryService) List(ctx context.Context) ([]*domain.Category, error) {
	return s.categoryRepo.List(ctx)
}

// Delete deletes a category.
func (s *CategoryService) Delete(ctx context.Context, categoryID string) error {
	return s.categoryRepo.Delete(ctx, categoryID)
}

// CreatePost creates a new post.
func (s *Service) CreatePost(ctx context.Context, userID string, title, content string, categories []string, image []byte) (*domain.Post, error) {
	// 1. Generate UUID for post
	id, err := uuid.NewV4()
	if err != nil {
		return nil, fmt.Errorf("failed to generate post ID: %w", err)
	}

	// 2. Create post entity
	now := time.Now()
	post := &domain.Post{
		ID:         id.String(),
		UserID:     userID,
		Title:      title,
		Content:    content,
		Categories: categories,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	// 3. Validate post
	if err := post.Validate(); err != nil {
		return nil, err
	}

	// 4. Verify categories exist in database
	for _, categoryName := range categories {
		_, err := s.categoryRepo.GetByName(ctx, categoryName)
		if err != nil {
			return nil, fmt.Errorf("category '%s' not found: %w", categoryName, domain.ErrCategoryNotFound)
		}
	}

	// 5. Handle image upload if provided
	// TODO: Implement image validation and storage
	// For now, we'll skip image handling in the initial implementation
	// This will be added in a future iteration with proper file handling

	// 6. Save to repository
	if err := s.postRepo.Create(ctx, post); err != nil {
		return nil, err
	}

	return post, nil
}

// GetPost retrieves a post by ID.
func (s *Service) GetPost(ctx context.Context, postID string) (*domain.Post, error) {
	return s.postRepo.GetByID(ctx, postID)
}

// UpdatePost updates a post.
func (s *Service) UpdatePost(ctx context.Context, postID string, title, content string) error {
	// 1. Retrieve existing post
	post, err := s.postRepo.GetByID(ctx, postID)
	if err != nil {
		return err
	}

	// 2. Update fields
	post.Title = title
	post.Content = content
	post.UpdatedAt = time.Now()

	// 3. Validate updated post
	if err := post.Validate(); err != nil {
		return err
	}

	// 4. Save to repository
	return s.postRepo.Update(ctx, post)
}

// DeletePost deletes a post.
func (s *Service) DeletePost(ctx context.Context, postID string) error {
	return s.postRepo.Delete(ctx, postID)
}

// ListPosts lists posts with optional filters.
func (s *Service) ListPosts(ctx context.Context, filter ports.PostFilter) ([]*domain.Post, error) {
	// Set default pagination if not specified
	if filter.Limit <= 0 {
		filter.Limit = 20 // Default limit
	}
	if filter.Limit > 100 {
		filter.Limit = 100 // Max limit
	}

	return s.postRepo.List(ctx, filter)
}
