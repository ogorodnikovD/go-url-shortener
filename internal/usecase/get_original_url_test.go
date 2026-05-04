package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/ogorodnikovD/go-url-shortener/internal/domain"
	"github.com/ogorodnikovD/go-url-shortener/internal/dto"
)

func TestGetOriginalURL_Success(t *testing.T) {
	repo := &mockRepo{
		getByShortFn: func(ctx context.Context, shortURL string) (string, error) {
			if shortURL != "abc1234567" {
				t.Errorf("repo got short %q, want %q", shortURL, "abc1234567")
			}
			return "https://example.com", nil
		},
	}

	s := New(repo, nil)

	out, err := s.GetOriginalURL(t.Context(), dto.GetOriginalURLInput{Short: "abc1234567"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Original != "https://example.com" {
		t.Errorf("got original %q, want %q", out.Original, "https://example.com")
	}
}

func TestGetOriginalURL_InvalidShort(t *testing.T) {
	tests := []struct {
		name  string
		short string
	}{
		{name: "empty", short: ""},
		{name: "too long", short: "abcdefghijk"},
		{name: "non-alphanum", short: "abc-123"},
	}

	repo := &mockRepo{
		getByShortFn: func(ctx context.Context, shortURL string) (string, error) {
			t.Fatalf("repo must not be called for invalid short")
			return "", nil
		},
	}

	s := New(repo, nil)

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := s.GetOriginalURL(t.Context(), dto.GetOriginalURLInput{Short: tc.short})
			if !errors.Is(err, domain.ErrInvalidURL) {
				t.Errorf("got error %v, want %v", err, domain.ErrInvalidURL)
			}
		})
	}
}

func TestGetOriginalURL_NotFound(t *testing.T) {
	repo := &mockRepo{
		getByShortFn: func(ctx context.Context, shortURL string) (string, error) {
			return "", domain.ErrNotFound
		},
	}

	s := New(repo, nil)

	_, err := s.GetOriginalURL(t.Context(), dto.GetOriginalURLInput{Short: "missing000"})
	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("got error %v, want %v", err, domain.ErrNotFound)
	}
}

func TestGetOriginalURL_RepoError(t *testing.T) {
	boom := errors.New("boom")
	repo := &mockRepo{
		getByShortFn: func(ctx context.Context, shortURL string) (string, error) {
			return "", boom
		},
	}

	s := New(repo, nil)

	_, err := s.GetOriginalURL(t.Context(), dto.GetOriginalURLInput{Short: "abc1234567"})
	if !errors.Is(err, boom) {
		t.Errorf("got error %v, want %v", err, boom)
	}
}
