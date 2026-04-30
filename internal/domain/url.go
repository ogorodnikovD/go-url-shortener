package domain

import (
	"fmt"

	"github.com/go-playground/validator/v10"
)

type URL struct {
	Short    string `json:"short" validate:"required,alphanum,max=10"`
	Original string `json:"original" validate:"required,http_url,max=2048"`
}

var validate = validator.New(validator.WithRequiredStructEnabled())

func (u URL) Validate() error {
	err := validate.Struct(u)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidURL, err)
	}
	return nil
}
