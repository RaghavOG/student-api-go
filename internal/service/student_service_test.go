package service_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"student-api/internal/domain"
	"student-api/internal/dto"
	"student-api/internal/repository"
	"student-api/internal/service"
)

func setupTestService() (*service.StudentService, *repository.MemoryStudentRepository) {
	repo := repository.NewMemoryStudentRepository()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	svc := service.NewStudentService(repo, logger)
	return svc, repo
}

func TestStudentService_Create(t *testing.T) {
	svc, _ := setupTestService()
	ctx := context.Background()

	req := dto.CreateStudentRequest{
		FirstName:      "Jane",
		LastName:       "Doe",
		Email:          "Jane.Doe@Example.com", // should be normalized to lowercase
		Age:            21,
		Department:     "Electrical Engineering",
		GPA:            3.85,
		EnrollmentDate: "2023-08-20",
	}

	created, err := svc.Create(ctx, req)
	if err != nil {
		t.Fatalf("unexpected error creating student: %v", err)
	}

	if created.ID == "" {
		t.Fatal("expected student ID to be generated")
	}
	if created.Email != "jane.doe@example.com" {
		t.Fatalf("expected normalized email, got %s", created.Email)
	}
	if created.Status != domain.StatusActive {
		t.Fatalf("expected default active status, got %s", created.Status)
	}

	// Conflict test with case insensitive check
	_, err = svc.Create(ctx, req)
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("expected ErrConflict, got: %v", err)
	}
}

func TestStudentService_Create_ValidationFailure(t *testing.T) {
	svc, _ := setupTestService()
	ctx := context.Background()

	req := dto.CreateStudentRequest{
		FirstName: "", // invalid empty
		LastName:  "Doe",
		Email:     "invalid-email", // invalid format
		Age:       12,              // below 16
		GPA:       5.5,             // above 4.0
	}

	_, err := svc.Create(ctx, req)
	if err == nil {
		t.Fatal("expected validation error, got nil")
	}

	var valErr *service.ValidationError
	if !errors.As(err, &valErr) {
		t.Fatalf("expected ValidationError type, got: %T", err)
	}

	if _, ok := valErr.Errors["first_name"]; !ok {
		t.Error("expected error for first_name")
	}
	if _, ok := valErr.Errors["email"]; !ok {
		t.Error("expected error for email")
	}
	if _, ok := valErr.Errors["age"]; !ok {
		t.Error("expected error for age")
	}
	if _, ok := valErr.Errors["gpa"]; !ok {
		t.Error("expected error for gpa")
	}
}

func TestStudentService_Update_PUT(t *testing.T) {
	svc, _ := setupTestService()
	ctx := context.Background()

	created, _ := svc.Create(ctx, dto.CreateStudentRequest{
		FirstName:      "John",
		LastName:       "Smith",
		Email:          "john.smith@example.com",
		Age:            20,
		Department:     "Physics",
		GPA:            3.2,
		EnrollmentDate: "2022-09-01",
	})

	updateReq := dto.UpdateStudentRequest{
		FirstName:      "Johnny",
		LastName:       "Smithson",
		Email:          "johnny.smithson@example.com",
		Age:            21,
		Department:     "Applied Physics",
		GPA:            3.7,
		Status:         "graduated",
		EnrollmentDate: "2022-09-01",
	}

	updated, err := svc.Update(ctx, created.ID, updateReq)
	if err != nil {
		t.Fatalf("unexpected error updating: %v", err)
	}

	if updated.FirstName != "Johnny" || updated.Status != domain.StatusGraduated || updated.GPA != 3.7 {
		t.Fatalf("updated student data mismatch: %+v", updated)
	}
}

func TestStudentService_Patch(t *testing.T) {
	svc, _ := setupTestService()
	ctx := context.Background()

	created, _ := svc.Create(ctx, dto.CreateStudentRequest{
		FirstName:      "Robert",
		LastName:       "Taylor",
		Email:          "robert@example.com",
		Age:            22,
		Department:     "Chemistry",
		GPA:            3.1,
		EnrollmentDate: "2021-09-01",
	})

	// Patch only GPA and Department
	newGPA := 3.9
	newDept := "Biochemistry"
	patchReq := dto.PatchStudentRequest{
		GPA:        &newGPA,
		Department: &newDept,
	}

	patched, err := svc.Patch(ctx, created.ID, patchReq)
	if err != nil {
		t.Fatalf("unexpected error patching: %v", err)
	}

	// Verify only patched fields changed, others preserved
	if patched.GPA != 3.9 {
		t.Errorf("expected GPA 3.9, got %.2f", patched.GPA)
	}
	if patched.Department != "Biochemistry" {
		t.Errorf("expected Department Biochemistry, got %s", patched.Department)
	}
	if patched.FirstName != "Robert" {
		t.Errorf("expected FirstName preserved as Robert, got %s", patched.FirstName)
	}
	if patched.Email != "robert@example.com" {
		t.Errorf("expected Email preserved, got %s", patched.Email)
	}
}

func TestStudentService_Delete(t *testing.T) {
	svc, _ := setupTestService()
	ctx := context.Background()

	created, _ := svc.Create(ctx, dto.CreateStudentRequest{
		FirstName:      "Sam",
		LastName:       "Wilson",
		Email:          "sam@example.com",
		Age:            25,
		Department:     "History",
		GPA:            3.5,
		EnrollmentDate: "2020-09-01",
	})

	if err := svc.Delete(ctx, created.ID); err != nil {
		t.Fatalf("unexpected delete error: %v", err)
	}

	_, err := svc.GetByID(ctx, created.ID)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got: %v", err)
	}
}
