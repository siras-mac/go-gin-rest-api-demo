package domain

import "errors"

// Domain-level sentinel errors, mapped to HTTP status codes in the handler layer.
var (
	ErrNotFound           = errors.New("resource not found")
	ErrConflict           = errors.New("resource conflict")
	ErrInvalidCredentials = errors.New("invalid credentials")
)
