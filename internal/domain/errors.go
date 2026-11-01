package domain

import "errors"

var (
	// ErrNotFound is returned when a requested resource does not exist.
	ErrNotFound = errors.New("resource not found")

	// ErrConflict is returned when an entity violates uniqueness (e.g., duplicate email).
	ErrConflict = errors.New("resource conflict")

	// ErrInvalidInput is returned when client input fails business or schema validation.
	ErrInvalidInput = errors.New("invalid input data")

	// ErrInternal is returned when an unhandled system failure occurs.
	ErrInternal = errors.New("internal server error")
)
