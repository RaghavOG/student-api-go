package repository_test

import (
	"context"
	"testing"
	"time"

	"student-api/internal/domain"
	"student-api/internal/repository"
)

func TestMemoryStudentRepository_CRUD(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewMemoryStudentRepository()

	student := &domain.Student{
		ID:             "std-1",
		FirstName:      "John",
		LastName:       "Doe",
		Email:          "john.doe@example.com",
		Age:            20,
		Department:     "Computer Science",
		GPA:            3.8,
		Status:         domain.StatusActive,
		EnrollmentDate: "2023-09-01",
		CreatedAt:      time.Now().UTC(),
		UpdatedAt:      time.Now().UTC(),
	}

	// 1. Create
	if err := repo.Create(ctx, student); err != nil {
		t.Fatalf("unexpected error on Create: %v", err)
	}

	// 2. Duplicate email error
	dup := *student
	dup.ID = "std-2"
	if err := repo.Create(ctx, &dup); err != domain.ErrConflict {
		t.Fatalf("expected ErrConflict on duplicate email, got: %v", err)
	}

	// 3. GetByID
	got, err := repo.GetByID(ctx, "std-1")
	if err != nil {
		t.Fatalf("unexpected error on GetByID: %v", err)
	}
	if got.FirstName != "John" || got.Email != "john.doe@example.com" {
		t.Fatalf("unexpected student data: %+v", got)
	}

	// 4. Update
	got.FirstName = "Jonathan"
	if err := repo.Update(ctx, got); err != nil {
		t.Fatalf("unexpected error on Update: %v", err)
	}
	updated, _ := repo.GetByID(ctx, "std-1")
	if updated.FirstName != "Jonathan" {
		t.Fatalf("expected updated name Jonathan, got %s", updated.FirstName)
	}

	// 5. ExistsByEmail
	exists, err := repo.ExistsByEmail(ctx, "john.doe@example.com", "")
	if err != nil || !exists {
		t.Fatalf("expected email to exist, got %v, err: %v", exists, err)
	}
	existsExcludingSelf, err := repo.ExistsByEmail(ctx, "john.doe@example.com", "std-1")
	if err != nil || existsExcludingSelf {
		t.Fatalf("expected email to not exist when excluding self, got %v", existsExcludingSelf)
	}

	// 6. Delete
	if err := repo.Delete(ctx, "std-1"); err != nil {
		t.Fatalf("unexpected error on Delete: %v", err)
	}
	_, err = repo.GetByID(ctx, "std-1")
	if err != domain.ErrNotFound {
		t.Fatalf("expected ErrNotFound after deletion, got: %v", err)
	}
}

func TestMemoryStudentRepository_GetAll_FiltersAndPagination(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewMemoryStudentRepository()

	repo.Seed(
		domain.Student{ID: "1", FirstName: "Alice", LastName: "Smith", Email: "alice@example.com", Department: "Computer Science", Status: domain.StatusActive, GPA: 3.9, Age: 21},
		domain.Student{ID: "2", FirstName: "Bob", LastName: "Brown", Email: "bob@example.com", Department: "Mathematics", Status: domain.StatusActive, GPA: 3.4, Age: 22},
		domain.Student{ID: "3", FirstName: "Charlie", LastName: "Davis", Email: "charlie@example.com", Department: "Computer Science", Status: domain.StatusInactive, GPA: 2.8, Age: 23},
	)

	// Filter by Department
	list, total, err := repo.GetAll(ctx, repository.StudentFilter{Department: "Computer Science"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total != 2 || len(list) != 2 {
		t.Fatalf("expected 2 CS students, got total=%d len=%d", total, len(list))
	}

	// Filter by Status
	list, total, err = repo.GetAll(ctx, repository.StudentFilter{Status: "inactive"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total != 1 || list[0].FirstName != "Charlie" {
		t.Fatalf("expected 1 inactive student (Charlie), got %v", list)
	}

	// Search
	list, total, err = repo.GetAll(ctx, repository.StudentFilter{Search: "smith"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total != 1 || list[0].FirstName != "Alice" {
		t.Fatalf("expected Alice for search 'smith', got %v", list)
	}

	// Pagination
	list, total, err = repo.GetAll(ctx, repository.StudentFilter{Page: 1, Limit: 2})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total != 3 || len(list) != 2 {
		t.Fatalf("expected total 3, page length 2, got total=%d len=%d", total, len(list))
	}
}
