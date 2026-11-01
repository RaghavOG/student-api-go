package service

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"time"

	"student-api/internal/domain"
	"student-api/internal/dto"
	"student-api/internal/repository"
	"student-api/internal/validator"
	"student-api/pkg/idgen"
)

// ValidationError represents validation failures alongside field details.
type ValidationError struct {
	Errors map[string]string `json:"errors"`
}

func (e *ValidationError) Error() string {
	var msgs []string
	for k, v := range e.Errors {
		msgs = append(msgs, fmt.Sprintf("%s: %s", k, v))
	}
	return "validation error: " + strings.Join(msgs, "; ")
}

// StudentService orchestrates business rules for student management.
type StudentService struct {
	repo   repository.StudentRepository
	logger *slog.Logger
}

// NewStudentService constructs a new StudentService.
func NewStudentService(repo repository.StudentRepository, logger *slog.Logger) *StudentService {
	if logger == nil {
		logger = slog.Default()
	}
	return &StudentService{
		repo:   repo,
		logger: logger,
	}
}

// Create validates and saves a new student record.
func (s *StudentService) Create(ctx context.Context, req dto.CreateStudentRequest) (*domain.Student, error) {
	v := validator.New()
	req.Validate(v)
	if !v.Valid() {
		return nil, &ValidationError{Errors: v.Errors}
	}

	normEmail := strings.ToLower(strings.TrimSpace(req.Email))
	exists, err := s.repo.ExistsByEmail(ctx, normEmail, "")
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to check email uniqueness", "error", err, "email", normEmail)
		return nil, domain.ErrInternal
	}
	if exists {
		return nil, fmt.Errorf("%w: student with email '%s' already exists", domain.ErrConflict, normEmail)
	}

	status := domain.StatusActive
	if strings.TrimSpace(req.Status) != "" {
		status = domain.StudentStatus(strings.ToLower(strings.TrimSpace(req.Status)))
	}

	now := time.Now().UTC()
	student := &domain.Student{
		ID:             idgen.NewUUID(),
		FirstName:      strings.TrimSpace(req.FirstName),
		LastName:       strings.TrimSpace(req.LastName),
		Email:          normEmail,
		Age:            req.Age,
		Department:     strings.TrimSpace(req.Department),
		GPA:            req.GPA,
		Status:         status,
		EnrollmentDate: strings.TrimSpace(req.EnrollmentDate),
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := s.repo.Create(ctx, student); err != nil {
		s.logger.ErrorContext(ctx, "failed to create student", "error", err, "id", student.ID)
		return nil, err
	}

	s.logger.InfoContext(ctx, "student created successfully", "id", student.ID, "email", student.Email)
	return student, nil
}

// GetByID fetches a student by ID.
func (s *StudentService) GetByID(ctx context.Context, id string) (*domain.Student, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, domain.ErrInvalidInput
	}
	return s.repo.GetByID(ctx, id)
}

// GetAll retrieves students matching filter with pagination metadata.
func (s *StudentService) GetAll(ctx context.Context, filter repository.StudentFilter) ([]domain.Student, dto.PaginationMeta, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit < 1 {
		filter.Limit = 10
	} else if filter.Limit > 100 {
		filter.Limit = 100
	}

	students, total, err := s.repo.GetAll(ctx, filter)
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to retrieve students", "error", err)
		return nil, dto.PaginationMeta{}, domain.ErrInternal
	}

	totalPages := 0
	if total > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(filter.Limit)))
	}

	meta := dto.PaginationMeta{
		CurrentPage: filter.Page,
		Limit:       filter.Limit,
		TotalItems:  total,
		TotalPages:  totalPages,
		HasNext:     filter.Page < totalPages,
		HasPrevious: filter.Page > 1,
	}

	return students, meta, nil
}

// Update completely replaces a student record (PUT).
func (s *StudentService) Update(ctx context.Context, id string, req dto.UpdateStudentRequest) (*domain.Student, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, domain.ErrInvalidInput
	}

	v := validator.New()
	req.Validate(v)
	if !v.Valid() {
		return nil, &ValidationError{Errors: v.Errors}
	}

	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	normEmail := strings.ToLower(strings.TrimSpace(req.Email))
	conflict, err := s.repo.ExistsByEmail(ctx, normEmail, id)
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to check email uniqueness on update", "error", err)
		return nil, domain.ErrInternal
	}
	if conflict {
		return nil, fmt.Errorf("%w: student with email '%s' already exists", domain.ErrConflict, normEmail)
	}

	existing.FirstName = strings.TrimSpace(req.FirstName)
	existing.LastName = strings.TrimSpace(req.LastName)
	existing.Email = normEmail
	existing.Age = req.Age
	existing.Department = strings.TrimSpace(req.Department)
	existing.GPA = req.GPA
	existing.Status = domain.StudentStatus(strings.ToLower(strings.TrimSpace(req.Status)))
	existing.EnrollmentDate = strings.TrimSpace(req.EnrollmentDate)
	existing.UpdatedAt = time.Now().UTC()

	if err := s.repo.Update(ctx, existing); err != nil {
		s.logger.ErrorContext(ctx, "failed to update student", "error", err, "id", id)
		return nil, err
	}

	s.logger.InfoContext(ctx, "student fully updated", "id", id)
	return existing, nil
}

// Patch applies partial modifications to a student record (PATCH).
func (s *StudentService) Patch(ctx context.Context, id string, req dto.PatchStudentRequest) (*domain.Student, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, domain.ErrInvalidInput
	}

	v := validator.New()
	req.Validate(v)
	if !v.Valid() {
		return nil, &ValidationError{Errors: v.Errors}
	}

	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Email != nil {
		normEmail := strings.ToLower(strings.TrimSpace(*req.Email))
		conflict, err := s.repo.ExistsByEmail(ctx, normEmail, id)
		if err != nil {
			s.logger.ErrorContext(ctx, "failed to check email uniqueness on patch", "error", err)
			return nil, domain.ErrInternal
		}
		if conflict {
			return nil, fmt.Errorf("%w: student with email '%s' already exists", domain.ErrConflict, normEmail)
		}
		existing.Email = normEmail
	}

	if req.FirstName != nil {
		existing.FirstName = strings.TrimSpace(*req.FirstName)
	}
	if req.LastName != nil {
		existing.LastName = strings.TrimSpace(*req.LastName)
	}
	if req.Age != nil {
		existing.Age = *req.Age
	}
	if req.Department != nil {
		existing.Department = strings.TrimSpace(*req.Department)
	}
	if req.GPA != nil {
		existing.GPA = *req.GPA
	}
	if req.Status != nil {
		existing.Status = domain.StudentStatus(strings.ToLower(strings.TrimSpace(*req.Status)))
	}
	if req.EnrollmentDate != nil {
		existing.EnrollmentDate = strings.TrimSpace(*req.EnrollmentDate)
	}

	existing.UpdatedAt = time.Now().UTC()

	if err := s.repo.Update(ctx, existing); err != nil {
		s.logger.ErrorContext(ctx, "failed to patch student", "error", err, "id", id)
		return nil, err
	}

	s.logger.InfoContext(ctx, "student partially updated", "id", id)
	return existing, nil
}

// Delete removes a student by ID.
func (s *StudentService) Delete(ctx context.Context, id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return domain.ErrInvalidInput
	}

	// Verify existence first
	if _, err := s.repo.GetByID(ctx, id); err != nil {
		return err
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		s.logger.ErrorContext(ctx, "failed to delete student", "error", err, "id", id)
		return err
	}

	s.logger.InfoContext(ctx, "student deleted successfully", "id", id)
	return nil
}
