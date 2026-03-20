package domain

import (
	"errors"
	"fmt"
)

var (
	ErrUnauthorizedUser = errors.New("unauthorized user")

	ErrInvalidUserID = errors.New("user_id is invalid")
)

// ValidationErr is the type for validation errors
type ValidationErr struct {
	Field string
}

func (e *ValidationErr) Error() string {
	return fmt.Sprintf("validation error for field: %s", e.Field)
}
