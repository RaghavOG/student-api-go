package validator_test

import (
	"testing"

	"student-api/internal/validator"
)

func TestValidator_Rules(t *testing.T) {
	v := validator.New()

	v.RequiredString("", "name")
	if v.Valid() {
		t.Error("expected error for empty name")
	}

	v = validator.New()
	v.Email("not-an-email", "email")
	if v.Valid() {
		t.Error("expected error for invalid email")
	}

	v = validator.New()
	v.Email("valid.student@domain.edu", "email")
	if !v.Valid() {
		t.Errorf("expected valid email, got errors: %v", v.Errors)
	}

	v = validator.New()
	v.RangeInt(15, "age", 18, 65)
	if v.Valid() {
		t.Error("expected error for age 15 outside [18, 65]")
	}

	v = validator.New()
	v.RangeFloat(4.5, "gpa", 0.0, 4.0)
	if v.Valid() {
		t.Error("expected error for GPA 4.5 outside [0.0, 4.0]")
	}

	v = validator.New()
	v.DateFormat("2024/01/01", "date")
	if v.Valid() {
		t.Error("expected error for incorrect date format")
	}

	v = validator.New()
	v.DateFormat("2024-09-01", "date")
	if !v.Valid() {
		t.Errorf("expected valid date, got errors: %v", v.Errors)
	}
}
