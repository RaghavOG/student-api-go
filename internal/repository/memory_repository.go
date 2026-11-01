package repository

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"student-api/internal/domain"
)

// MemoryStudentRepository is an in-memory, thread-safe implementation of StudentRepository.
type MemoryStudentRepository struct {
	mu         sync.RWMutex
	students   map[string]*domain.Student
	emailIndex map[string]string // normalized lowercase email -> student ID
}

// NewMemoryStudentRepository instantiates an empty MemoryStudentRepository.
func NewMemoryStudentRepository() *MemoryStudentRepository {
	return &MemoryStudentRepository{
		students:   make(map[string]*domain.Student),
		emailIndex: make(map[string]string),
	}
}

// Create stores a new student record into memory.
func (r *MemoryStudentRepository) Create(ctx context.Context, s *domain.Student) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	normEmail := strings.ToLower(strings.TrimSpace(s.Email))
	if _, exists := r.emailIndex[normEmail]; exists {
		return domain.ErrConflict
	}
	if _, exists := r.students[s.ID]; exists {
		return domain.ErrConflict
	}

	clone := s.Clone()
	r.students[s.ID] = clone
	r.emailIndex[normEmail] = s.ID
	return nil
}

// GetByID returns a deep copy of the student with the given ID.
func (r *MemoryStudentRepository) GetByID(ctx context.Context, id string) (*domain.Student, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	student, found := r.students[id]
	if !found {
		return nil, domain.ErrNotFound
	}
	return student.Clone(), nil
}

// GetAll returns students matching the filter, along with total matching count.
func (r *MemoryStudentRepository) GetAll(ctx context.Context, filter StudentFilter) ([]domain.Student, int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var matched []*domain.Student

	searchLower := strings.ToLower(strings.TrimSpace(filter.Search))
	deptFilter := strings.ToLower(strings.TrimSpace(filter.Department))
	statusFilter := strings.ToLower(strings.TrimSpace(filter.Status))

	for _, s := range r.students {
		// Filter by Department
		if deptFilter != "" && strings.ToLower(s.Department) != deptFilter {
			continue
		}

		// Filter by Status
		if statusFilter != "" && strings.ToLower(string(s.Status)) != statusFilter {
			continue
		}

		// Search across firstName, lastName, email, department
		if searchLower != "" {
			fullName := strings.ToLower(s.FirstName + " " + s.LastName)
			email := strings.ToLower(s.Email)
			dept := strings.ToLower(s.Department)
			if !strings.Contains(fullName, searchLower) &&
				!strings.Contains(email, searchLower) &&
				!strings.Contains(dept, searchLower) {
				continue
			}
		}

		matched = append(matched, s)
	}

	total := len(matched)

	// Sort matched records
	sortMatched(matched, filter.SortBy, filter.SortOrder)

	// Apply pagination
	page := filter.Page
	if page < 1 {
		page = 1
	}
	limit := filter.Limit
	if limit < 1 {
		limit = 10
	} else if limit > 100 {
		limit = 100
	}

	offset := (page - 1) * limit
	if offset >= total {
		return []domain.Student{}, total, nil
	}

	end := offset + limit
	if end > total {
		end = total
	}

	paged := matched[offset:end]
	results := make([]domain.Student, len(paged))
	for i, s := range paged {
		results[i] = *s.Clone()
	}

	return results, total, nil
}

// Update replaces an existing student record in memory.
func (r *MemoryStudentRepository) Update(ctx context.Context, s *domain.Student) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	existing, found := r.students[s.ID]
	if !found {
		return domain.ErrNotFound
	}

	newEmail := strings.ToLower(strings.TrimSpace(s.Email))
	oldEmail := strings.ToLower(strings.TrimSpace(existing.Email))

	if newEmail != oldEmail {
		if ownerID, exists := r.emailIndex[newEmail]; exists && ownerID != s.ID {
			return domain.ErrConflict
		}
		delete(r.emailIndex, oldEmail)
		r.emailIndex[newEmail] = s.ID
	}

	r.students[s.ID] = s.Clone()
	return nil
}

// Delete removes a student from memory and cleans up email indexes.
func (r *MemoryStudentRepository) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	existing, found := r.students[id]
	if !found {
		return domain.ErrNotFound
	}

	delete(r.emailIndex, strings.ToLower(strings.TrimSpace(existing.Email)))
	delete(r.students, id)
	return nil
}

// ExistsByEmail checks if another student already possesses the given email.
func (r *MemoryStudentRepository) ExistsByEmail(ctx context.Context, email string, excludeID string) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	ownerID, found := r.emailIndex[strings.ToLower(strings.TrimSpace(email))]
	if !found {
		return false, nil
	}
	if excludeID != "" && ownerID == excludeID {
		return false, nil
	}
	return true, nil
}

// Seed populates the repository with initial data.
func (r *MemoryStudentRepository) Seed(students ...domain.Student) {
	for i := range students {
		s := students[i]
		if s.CreatedAt.IsZero() {
			s.CreatedAt = time.Now().UTC()
		}
		if s.UpdatedAt.IsZero() {
			s.UpdatedAt = time.Now().UTC()
		}
		_ = r.Create(context.Background(), &s)
	}
}

func sortMatched(students []*domain.Student, sortBy, sortOrder string) {
	isDesc := strings.ToLower(sortOrder) == "desc"
	sortBy = strings.ToLower(strings.TrimSpace(sortBy))

	sort.Slice(students, func(i, j int) bool {
		var less bool
		switch sortBy {
		case "name", "first_name":
			less = strings.ToLower(students[i].FirstName) < strings.ToLower(students[j].FirstName)
		case "last_name":
			less = strings.ToLower(students[i].LastName) < strings.ToLower(students[j].LastName)
		case "email":
			less = strings.ToLower(students[i].Email) < strings.ToLower(students[j].Email)
		case "gpa":
			less = students[i].GPA < students[j].GPA
		case "age":
			less = students[i].Age < students[j].Age
		case "department":
			less = strings.ToLower(students[i].Department) < strings.ToLower(students[j].Department)
		case "created_at":
			less = students[i].CreatedAt.Before(students[j].CreatedAt)
		default:
			// Default sort by CreatedAt descending
			less = students[i].CreatedAt.After(students[j].CreatedAt)
			return less
		}
		if isDesc {
			return !less
		}
		return less
	})
}
