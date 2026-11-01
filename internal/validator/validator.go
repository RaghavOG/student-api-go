package validator

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Email regex pattern following RFC 5322 standard basics.
var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

// Validator holds validation errors collected during schema inspection.
type Validator struct {
	Errors map[string]string `json:"errors"`
}

// New creates a new initialized Validator.
func New() *Validator {
	return &Validator{Errors: make(map[string]string)}
}

// Valid returns true if no errors were recorded.
func (v *Validator) Valid() bool {
	return len(v.Errors) == 0
}

// AddError records an error for a given field if not already present.
func (v *Validator) AddError(field, message string) {
	if _, exists := v.Errors[field]; !exists {
		v.Errors[field] = message
	}
}

// Check evaluates a condition and records the message if false.
func (v *Validator) Check(ok bool, field, message string) {
	if !ok {
		v.AddError(field, message)
	}
}

// RequiredString verifies the string is not empty or pure whitespace.
func (v *Validator) RequiredString(value, field string) {
	v.Check(strings.TrimSpace(value) != "", field, "field is required")
}

// StringLength checks if the string length is between min and max characters inclusive.
func (v *Validator) StringLength(value, field string, min, max int) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return // Handled by RequiredString if required
	}
	v.Check(len(trimmed) >= min && len(trimmed) <= max, field,
		fmt.Sprintf("length must be between %d and %d characters", min, max))
}

// Email verifies the format of the provided email address.
func (v *Validator) Email(email, field string) {
	trimmed := strings.TrimSpace(email)
	if trimmed == "" {
		return
	}
	v.Check(emailRegex.MatchString(trimmed), field, "must be a valid email address")
}

// RangeInt verifies integer is within [min, max].
func (v *Validator) RangeInt(value int, field string, min, max int) {
	v.Check(value >= min && value <= max, field, fmt.Sprintf("value must be between %d and %d", min, max))
}

// RangeFloat verifies float64 is within [min, max].
func (v *Validator) RangeFloat(value float64, field string, min, max float64) {
	v.Check(value >= min && value <= max, field, fmt.Sprintf("value must be between %.1f and %.1f", min, max))
}

// DateFormat verifies that dateStr conforms to "2006-01-02".
func (v *Validator) DateFormat(dateStr, field string) {
	if strings.TrimSpace(dateStr) == "" {
		return
	}
	_, err := time.Parse("2006-01-02", strings.TrimSpace(dateStr))
	v.Check(err == nil, field, "must follow format YYYY-MM-DD")
}
