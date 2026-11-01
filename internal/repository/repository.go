package repository

import (
	"context"

	"student-api/internal/domain"
)

// StudentFilter specifies criteria for listing and filtering students.
type StudentFilter struct {
	Page       int
	Limit      int
	Search     string
	Department string
	Status     string
	SortBy     string
	SortOrder  string // "asc" or "desc"
}

// StudentRepository defines the contract for student persistence operations.
type StudentRepository interface {
	// Create stores a new student record. Returns domain.ErrConflict if email exists.
	Create(ctx context.Context, student *domain.Student) error

	// GetByID retrieves a student by ID. Returns domain.ErrNotFound if not found.
	GetByID(ctx context.Context, id string) (*domain.Student, error)

	// GetAll retrieves students matching the filter, along with the total count matching filter.
	GetAll(ctx context.Context, filter StudentFilter) ([]domain.Student, int, error)

	// Update replaces an existing student record.
	Update(ctx context.Context, student *domain.Student) error

	// Delete removes a student record by ID. Returns domain.ErrNotFound if not found.
	Delete(ctx context.Context, id string) error

	// ExistsByEmail checks if an email is in use by another student (excluding excludeID).
	ExistsByEmail(ctx context.Context, email string, excludeID string) (bool, error)
}
