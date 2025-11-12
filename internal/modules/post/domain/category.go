// Package domain contains the core business entities for the post module.
package domain

import "time"

// Category represents a post category.
type Category struct {
	ID          string    // Unique category identifier (UUID)
	Name        string    // Category name (unique, used for filtering)
	Description string    // Category description
	CreatedAt   time.Time // Category creation timestamp
}

// Validate checks if the category is valid.
func (c *Category) Validate() error {
	if c.Name == "" {
		return ErrCategoryNotFound // Using generic error, could add ErrEmptyCategoryName
	}

	// Name length validation (max 100 characters)
	if len(c.Name) > 100 {
		return ErrCategoryNotFound // Using generic error, could add specific error
	}

	return nil
}
