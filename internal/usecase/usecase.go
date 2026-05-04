package usecase

import (
	"context"

	"github.com/ogorodnikovD/go-url-shortener/internal/domain"
)

const (
	maxGenerationAttempts = 5
)

type Repository interface {
	Save(ctx context.Context, u domain.URL) error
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
