package dto

import (
	"strings"

	"student-api/internal/domain"
	"student-api/internal/validator"
)

// CreateStudentRequest defines payload for POST /api/v1/students.
type CreateStudentRequest struct {
	FirstName      string  `json:"first_name"`
	LastName       string  `json:"last_name"`
	Email          string  `json:"email"`
	Age            int     `json:"age"`
	Department     string  `json:"department"`
	GPA            float64 `json:"gpa"`
	Status         string  `json:"status"` // Optional, defaults to "active"
	EnrollmentDate string  `json:"enrollment_date"`
}

// Validate validates CreateStudentRequest.
func (r *CreateStudentRequest) Validate(v *validator.Validator) {
	v.RequiredString(r.FirstName, "first_name")
	v.StringLength(r.FirstName, "first_name", 2, 50)

	v.RequiredString(r.LastName, "last_name")
	v.StringLength(r.LastName, "last_name", 2, 50)

	v.RequiredString(r.Email, "email")
	v.Email(r.Email, "email")

	v.RangeInt(r.Age, "age", 16, 100)

	v.RequiredString(r.Department, "department")
	v.StringLength(r.Department, "department", 2, 100)

	v.RangeFloat(r.GPA, "gpa", 0.0, 4.0)

	if strings.TrimSpace(r.Status) != "" {
		st := domain.StudentStatus(strings.ToLower(strings.TrimSpace(r.Status)))
		v.Check(st.IsValid(), "status", "must be one of: active, inactive, suspended, graduated")
	}

	v.RequiredString(r.EnrollmentDate, "enrollment_date")
	v.DateFormat(r.EnrollmentDate, "enrollment_date")
}

// UpdateStudentRequest defines payload for PUT /api/v1/students/{id} (full replacement).
type UpdateStudentRequest struct {
	FirstName      string  `json:"first_name"`
	LastName       string  `json:"last_name"`
	Email          string  `json:"email"`
	Age            int     `json:"age"`
	Department     string  `json:"department"`
	GPA            float64 `json:"gpa"`
	Status         string  `json:"status"`
	EnrollmentDate string  `json:"enrollment_date"`
}

// Validate validates UpdateStudentRequest.
func (r *UpdateStudentRequest) Validate(v *validator.Validator) {
	v.RequiredString(r.FirstName, "first_name")
	v.StringLength(r.FirstName, "first_name", 2, 50)

	v.RequiredString(r.LastName, "last_name")
	v.StringLength(r.LastName, "last_name", 2, 50)

	v.RequiredString(r.Email, "email")
	v.Email(r.Email, "email")

	v.RangeInt(r.Age, "age", 16, 100)

	v.RequiredString(r.Department, "department")
	v.StringLength(r.Department, "department", 2, 100)

	v.RangeFloat(r.GPA, "gpa", 0.0, 4.0)

	v.RequiredString(r.Status, "status")
	st := domain.StudentStatus(strings.ToLower(strings.TrimSpace(r.Status)))
	v.Check(st.IsValid(), "status", "must be one of: active, inactive, suspended, graduated")

	v.RequiredString(r.EnrollmentDate, "enrollment_date")
	v.DateFormat(r.EnrollmentDate, "enrollment_date")
}

// PatchStudentRequest defines payload for PATCH /api/v1/students/{id} (partial update).
type PatchStudentRequest struct {
	FirstName      *string  `json:"first_name"`
	LastName       *string  `json:"last_name"`
	Email          *string  `json:"email"`
	Age            *int     `json:"age"`
	Department     *string  `json:"department"`
	GPA            *float64 `json:"gpa"`
	Status         *string  `json:"status"`
	EnrollmentDate *string  `json:"enrollment_date"`
}

// HasUpdates checks if at least one field is provided in the patch payload.
func (r *PatchStudentRequest) HasUpdates() bool {
	return r.FirstName != nil ||
		r.LastName != nil ||
		r.Email != nil ||
		r.Age != nil ||
		r.Department != nil ||
		r.GPA != nil ||
		r.Status != nil ||
		r.EnrollmentDate != nil
}

// Validate validates only the non-nil fields in the patch request.
func (r *PatchStudentRequest) Validate(v *validator.Validator) {
	v.Check(r.HasUpdates(), "patch", "at least one field must be provided for update")

	if r.FirstName != nil {
		v.RequiredString(*r.FirstName, "first_name")
		v.StringLength(*r.FirstName, "first_name", 2, 50)
	}

	if r.LastName != nil {
		v.RequiredString(*r.LastName, "last_name")
		v.StringLength(*r.LastName, "last_name", 2, 50)
	}

	if r.Email != nil {
		v.RequiredString(*r.Email, "email")
		v.Email(*r.Email, "email")
	}

	if r.Age != nil {
		v.RangeInt(*r.Age, "age", 16, 100)
	}

	if r.Department != nil {
		v.RequiredString(*r.Department, "department")
		v.StringLength(*r.Department, "department", 2, 100)
	}

	if r.GPA != nil {
		v.RangeFloat(*r.GPA, "gpa", 0.0, 4.0)
	}

	if r.Status != nil {
		st := domain.StudentStatus(strings.ToLower(strings.TrimSpace(*r.Status)))
		v.Check(st.IsValid(), "status", "must be one of: active, inactive, suspended, graduated")
	}

	if r.EnrollmentDate != nil {
		v.RequiredString(*r.EnrollmentDate, "enrollment_date")
		v.DateFormat(*r.EnrollmentDate, "enrollment_date")
	}
}

// PaginationMeta contains metadata about paginated responses.
type PaginationMeta struct {
	CurrentPage int  `json:"current_page"`
	Limit       int  `json:"limit"`
	TotalItems  int  `json:"total_items"`
	TotalPages  int  `json:"total_pages"`
	HasNext     bool `json:"has_next"`
	HasPrevious bool `json:"has_previous"`
}
