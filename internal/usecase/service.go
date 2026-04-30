package usecase

import (
	"context"
	"errors"

	"github.com/ogorodnikovD/go-url-shortener/internal/domain"
)

const (
	maxGenerationAttempts = 5
)

type Repository interface {
	Save(ctx context.Context, shortURL, originalURL string) error
	GetByShort(ctx context.Context, shortURL string) (string, error)
	GetByOriginal(ctx context.Context, originalURL string) (string, error)
}

type CodeGenerator func() (string, error)

type Shortener struct {
	repo Repository
	gen  CodeGenerator
}

func New(repo Repository, gen CodeGenerator) *Shortener {
	return &Shortener{
		repo: repo,
		gen:  gen,
	}
}

func (s *Shortener) CreateShortURL(ctx context.Context, originalURL string) (string, error) {
	existing, err := s.repo.GetByOriginal(ctx, originalURL)
	if err == nil {
		return existing, nil
	}
	if !errors.Is(err, domain.ErrNotFound) {
		return "", err
	}

	for i := 0; i < maxGenerationAttempts; i++ {
		if err := ctx.Err(); err != nil {
			return "", ctx.Err()
		}

		shortURL, err := s.gen()
		if err != nil {
			return "", err
		}

		err = s.repo.Save(ctx, shortURL, originalURL)
		if err == nil {
			return shortURL, nil
		}

		if !errors.Is(err, domain.ErrAlreadyExists) {
			return "", err
		}
	}

	return "", domain.ErrCodeGenerationFailed
}

func (s *Shortener) GetOriginalURL(ctx context.Context, shortURL string) (string, error) {
	return s.repo.GetByShort(ctx, shortURL)
}
