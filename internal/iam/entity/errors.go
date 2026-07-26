package entity

import "errors"

var (
	ErrEmailInUse         = errors.New("email_in_use")
	ErrInvalidCredentials = errors.New("invalid_credentials")
	ErrInvalidProduct     = errors.New("invalid_product")
	ErrInvalidRequest     = errors.New("invalid_request")
	ErrNotFound           = errors.New("not_found")
	ErrUnauthorized       = errors.New("unauthorized")
	ErrForbidden          = errors.New("forbidden")
)
