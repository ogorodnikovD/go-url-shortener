package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/ogorodnikovD/go-url-shortener/internal/domain"
	"github.com/ogorodnikovD/go-url-shortener/internal/dto"
)

type mockRepo struct {
	saveFn          func(ctx context.Context, u domain.URL) error
	getByShortFn    func(ctx context.Context, shortURL string) (string, error)
	getByOriginalFn func(ctx context.Context, originalURL string) (string, error)
}

func (m *mockRepo) Save(ctx context.Context, u domain.URL) error {
	return m.saveFn(ctx, u)
}

func (m *mockRepo) GetByShort(ctx context.Context, shortURL string) (string, error) {
	return m.getByShortFn(ctx, shortURL)
}

func (m *mockRepo) GetByOriginal(ctx context.Context, originalURL string) (string, error) {
	return m.getByOriginalFn(ctx, originalURL)
}

func staticGen(code string) CodeGenerator {
	return func() (string, error) {
		return code, nil
	}
}

func TestCreateShortURL_Success(t *testing.T) {
	var saved domain.URL
	repo := &mockRepo{
		getByOriginalFn: func(ctx context.Context, originalURL string) (string, error) {
			return "", domain.ErrNotFound
		},
		saveFn: func(ctx context.Context, u domain.URL) error {
			saved = u
			return nil
		},
	}

	s := New(repo, staticGen("abc1234567"))

	out, err := s.CreateShortURL(t.Context(), dto.CreateShortURLInput{Original: "https://example.com"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Short != "abc1234567" {
		t.Errorf("got short %q, want %q", out.Short, "abc1234567")
	}
	if saved.Short != "abc1234567" {
		t.Errorf("saved short %q, want %q", saved.Short, "abc1234567")
	}
	if saved.Original != "https://example.com/" {
		t.Errorf("saved original %q, want %q (after normalize)", saved.Original, "https://example.com/")
	}
}

func TestCreateShortURL_Idempotent(t *testing.T) {
	repo := &mockRepo{
		getByOriginalFn: func(ctx context.Context, originalURL string) (string, error) {
			return "existing00", nil
		},
		saveFn: func(ctx context.Context, u domain.URL) error {
			t.Fatalf("Save must not be called when original already exists")
			return nil
		},
	}

	s := New(repo, staticGen("never-used"))

	out, err := s.CreateShortURL(t.Context(), dto.CreateShortURLInput{Original: "https://example.com"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Short != "existing00" {
		t.Errorf("got short %q, want %q", out.Short, "existing00")
	}
}

func TestCreateShortURL_InvalidInput(t *testing.T) {
	tests := []struct {
		name     string
		original string
	}{
		{name: "empty", original: ""},
		{name: "not absolute", original: "/foo"},
		{name: "unsupported scheme", original: "ftp://example.com"},
		{name: "no host", original: "https://"},
		{name: "garbage", original: "://broken"},
	}

	repo := &mockRepo{
		getByOriginalFn: func(ctx context.Context, originalURL string) (string, error) {
			t.Fatalf("repo must not be called for invalid input")
			return "", nil
		},
	}

	s := New(repo, staticGen("abc1234567"))

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := s.CreateShortURL(t.Context(), dto.CreateShortURLInput{Original: tc.original})
			if !errors.Is(err, domain.ErrInvalidURL) {
				t.Errorf("got error %v, want %v", err, domain.ErrInvalidURL)
			}
		})
	}
}

func TestCreateShortURL_RetryOnCollision(t *testing.T) {
	gens := []string{"dup0000000", "dup0000000", "fresh00000"}
	i := 0
	gen := func() (string, error) {
		s := gens[i]
		i++
		return s, nil
	}

	saveCalls := 0
	repo := &mockRepo{
		getByOriginalFn: func(ctx context.Context, originalURL string) (string, error) {
			return "", domain.ErrNotFound
		},
		saveFn: func(ctx context.Context, u domain.URL) error {
			saveCalls++
			if u.Short == "fresh00000" {
				return nil
			}
			return domain.ErrAlreadyExists
		},
	}

	s := New(repo, gen)

	out, err := s.CreateShortURL(t.Context(), dto.CreateShortURLInput{Original: "https://example.com"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Short != "fresh00000" {
		t.Errorf("got short %q, want %q", out.Short, "fresh00000")
	}
	if saveCalls != 3 {
		t.Errorf("got %d Save calls, want 3", saveCalls)
	}
}

func TestCreateShortURL_GenerationExhausted(t *testing.T) {
	repo := &mockRepo{
		getByOriginalFn: func(ctx context.Context, originalURL string) (string, error) {
			return "", domain.ErrNotFound
		},
		saveFn: func(ctx context.Context, u domain.URL) error {
			return domain.ErrAlreadyExists
		},
	}

	s := New(repo, staticGen("collide000"))

	_, err := s.CreateShortURL(t.Context(), dto.CreateShortURLInput{Original: "https://example.com"})
	if !errors.Is(err, domain.ErrCodeGenerationFailed) {
		t.Errorf("got error %v, want %v", err, domain.ErrCodeGenerationFailed)
	}
}

func TestCreateShortURL_PropagatesErrors(t *testing.T) {
	boom := errors.New("boom")

	tests := []struct {
		name string
		repo *mockRepo
		gen  CodeGenerator
	}{
		{
			name: "GetByOriginal fails",
			repo: &mockRepo{
				getByOriginalFn: func(ctx context.Context, originalURL string) (string, error) {
					return "", boom
				},
			},
			gen: staticGen("abc1234567"),
		},
		{
			name: "generator fails",
			repo: &mockRepo{
				getByOriginalFn: func(ctx context.Context, originalURL string) (string, error) {
					return "", domain.ErrNotFound
				},
			},
			gen: func() (string, error) { return "", boom },
		},
		{
			name: "Save fails with non-domain error",
			repo: &mockRepo{
				getByOriginalFn: func(ctx context.Context, originalURL string) (string, error) {
					return "", domain.ErrNotFound
				},
				saveFn: func(ctx context.Context, u domain.URL) error {
					return boom
				},
			},
			gen: staticGen("abc1234567"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := New(tc.repo, tc.gen)

			_, err := s.CreateShortURL(t.Context(), dto.CreateShortURLInput{Original: "https://example.com"})
			if !errors.Is(err, boom) {
				t.Errorf("got error %v, want %v", err, boom)
			}
		})
	}
}

func TestCreateShortURL_ContextCanceled(t *testing.T) {
	repo := &mockRepo{
		getByOriginalFn: func(ctx context.Context, originalURL string) (string, error) {
			return "", domain.ErrNotFound
		},
		saveFn: func(ctx context.Context, u domain.URL) error {
			return domain.ErrAlreadyExists
		},
	}

	s := New(repo, staticGen("collide000"))

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := s.CreateShortURL(ctx, dto.CreateShortURLInput{Original: "https://example.com"})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("got error %v, want %v", err, context.Canceled)
	}
}
