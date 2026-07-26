package entity

import "errors"

var (
	ErrInvalidInput  = errors.New("invalid_input")
	ErrInvalidUpload = errors.New("invalid_upload")
	ErrNotFound      = errors.New("not_found")
	ErrUnauthorized  = errors.New("unauthorized")
)
