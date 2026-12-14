package service

import "errors"

var (
	// ErrEmailAlreadyExists is returned when registering with an already taken email.
	ErrEmailAlreadyExists = errors.New("email already exists")
	// ErrInvalidCredentials is returned when login email or password is incorrect.
	ErrInvalidCredentials = errors.New("invalid email or password")
	// ErrInvalidToken is returned when a JWT is missing, malformed, or expired.
	ErrInvalidToken = errors.New("invalid or expired token")
	// ErrDataNotFound is returned when a requested Data record cannot be found.
	ErrDataNotFound = errors.New("data record not found")
)
