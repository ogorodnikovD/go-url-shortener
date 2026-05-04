package controller

import (
	"context"

	"github.com/ogorodnikovD/go-url-shortener/internal/dto"
)

type createRequest struct {
	URL string `json:"url"`
}

type createResponse struct {
	ShortURL string `json:"short_url"`
}

type getResponse struct {
	OriginalURL string `json:"original_url"`
}

type errorResponse struct {
	Error string `json:"error"`
}

type Shortener interface {
	CreateShortURL(ctx context.Context, originalURL dto.CreateShortURLInput) (dto.CreateShortURLOutput, error)
	GetOriginalURL(ctx context.Context, shortURL dto.GetOriginalURLInput) (dto.GetOriginalURLOutput, error)
}

type Handlers struct {
	svc Shortener
}

func NewHandlers(svc Shortener) *Handlers {
	return &Handlers{
		svc: svc,
	}
}
