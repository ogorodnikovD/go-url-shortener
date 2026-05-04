package domain

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/go-playground/validator/v10"
)

type URL struct {
	Short    string `json:"short" validate:"required,alphanum,max=10"`
	Original string `json:"original" validate:"required,http_url,max=2048"`
}

var validate = validator.New(validator.WithRequiredStructEnabled())

func (u URL) ValidateShort() error {
	err := validate.StructPartial(u, "Short")
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidURL, err)
	}
	return nil
}

func (u URL) ValidateOriginal() error {
	err := validate.StructPartial(u, "Original")
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidURL, err)
	}
	return nil
}

func (u *URL) Normalize() error {
	parsed, err := url.ParseRequestURI(u.Original)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidURL, err)
	}

	parsed.Scheme = strings.ToLower(parsed.Scheme)
	if parsed.Scheme != "https" && parsed.Scheme != "http" {
		return fmt.Errorf("%w: unsupported scheme %q", ErrInvalidURL, parsed.Scheme)
	}

	if parsed.Host == "" {
		return fmt.Errorf("%w: empty host", ErrInvalidURL)
	}
	parsed.Host = strings.ToLower(parsed.Host)

	if parsed.Path == "" {
		parsed.Path = "/"
	}

	u.Original = parsed.String()
	return nil
}
