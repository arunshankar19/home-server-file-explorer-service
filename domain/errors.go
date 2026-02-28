package domain

import "errors"

var (
	ErrUnauthorizedUser = errors.New("unauthorized user")

	ErrInvalidUserID = errors.New("user_id is invalid")
)
