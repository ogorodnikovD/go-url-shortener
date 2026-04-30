package domain

import "errors"

var (
	ErrNotFound             = errors.New("url not found")
	ErrAlreadyExists        = errors.New("url already exists")
	ErrCodeGenerationFailed = errors.New("failed to generate unique short code")
	ErrInvalidURL           = errors.New("invalid url")
)
