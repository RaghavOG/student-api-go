package domain

import "time"

// StudentStatus represents the academic status of a student.
type StudentStatus string

const (
	StatusActive    StudentStatus = "active"
	StatusInactive  StudentStatus = "inactive"
	StatusSuspended StudentStatus = "suspended"
	StatusGraduated StudentStatus = "graduated"
)

// IsValid checks if the student status is one of the allowed enum values.
func (s StudentStatus) IsValid() bool {
	switch s {
	case StatusActive, StatusInactive, StatusSuspended, StatusGraduated:
		return true
	default:
		return false
	}
}

// Student represents the core student business entity.
type Student struct {
	ID             string        `json:"id"`
	FirstName      string        `json:"first_name"`
	LastName       string        `json:"last_name"`
	Email          string        `json:"email"`
	Age            int           `json:"age"`
	Department     string        `json:"department"`
	GPA            float64       `json:"gpa"`
	Status         StudentStatus `json:"status"`
	EnrollmentDate string        `json:"enrollment_date"` // Format: YYYY-MM-DD
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
}

// Clone creates a deep copy of a Student struct to guarantee thread safety.
func (s *Student) Clone() *Student {
	if s == nil {
		return nil
	}
	cpy := *s
	return &cpy
}
