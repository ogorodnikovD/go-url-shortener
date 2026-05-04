package usecase

import (
	"context"

	"github.com/ogorodnikovD/go-url-shortener/internal/domain"
	"github.com/ogorodnikovD/go-url-shortener/internal/dto"
)

func (s *Shortener) GetOriginalURL(ctx context.Context, input dto.GetOriginalURLInput) (dto.GetOriginalURLOutput, error) {
	var output dto.GetOriginalURLOutput

	u := domain.URL{
		Short: input.Short,
	}

	err := u.ValidateShort()
	if err != nil {
		return output, err
	}

	originalURL, err := s.repo.GetByShort(ctx, u.Short)
	if err != nil {
		return output, err
	}

	return dto.GetOriginalURLOutput{
		Original: originalURL,
	}, nil
}
