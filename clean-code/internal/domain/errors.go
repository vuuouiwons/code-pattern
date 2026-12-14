package domain

import "errors"

// Sentinel domain errors shared across layers.
// Outer layers translate these into transport-specific responses (e.g., HTTP status codes).
var (
	ErrNotFound           = errors.New("resource not found")
	ErrDuplicateEmail     = errors.New("email already exists")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInvalidInput       = errors.New("invalid input")
	ErrInvalidToken       = errors.New("invalid or expired token")
)
