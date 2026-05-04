package usecase

import (
	"context"
	"errors"

	"github.com/ogorodnikovD/go-url-shortener/internal/domain"
	"github.com/ogorodnikovD/go-url-shortener/internal/dto"
)

func (s *Shortener) CreateShortURL(ctx context.Context, input dto.CreateShortURLInput) (dto.CreateShortURLOutput, error) {
	var output dto.CreateShortURLOutput

	u := domain.URL{
		Original: input.Original,
	}

	err := u.Normalize()
	if err != nil {
		return output, err
	}

	err = u.ValidateOriginal()
	if err != nil {
		return output, err
	}

	existing, err := s.repo.GetByOriginal(ctx, u.Original)
	if err == nil {
		return dto.CreateShortURLOutput{Short: existing}, nil
	}
	if !errors.Is(err, domain.ErrNotFound) {
		return output, err
	}

	for i := 0; i < maxGenerationAttempts; i++ {
		if err := ctx.Err(); err != nil {
			return output, err
		}

		u.Short, err = s.gen()
		if err != nil {
			return output, err
		}

		err = s.repo.Save(ctx, u)
		if err == nil {
			return dto.CreateShortURLOutput{Short: u.Short}, nil
		}

		if !errors.Is(err, domain.ErrAlreadyExists) {
			return output, err
		}
	}

	return output, domain.ErrCodeGenerationFailed
}
