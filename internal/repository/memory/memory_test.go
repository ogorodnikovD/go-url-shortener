package memory

import (
	"errors"
	"testing"

	"github.com/ogorodnikovD/go-url-shortener/internal/domain"
)

func TestSaveAndGet(t *testing.T) {
	c := New()

	err := c.Save(t.Context(), domain.URL{Short: "abc123", Original: "https://example.com"})
	if err != nil {
		t.Fatalf("unexpected error on Save: %v", err)
	}

	gotOriginal, err := c.GetByShort(t.Context(), "abc123")
	if err != nil {
		t.Fatalf("unexpected error on GetByShort: %v", err)
	}
	if gotOriginal != "https://example.com" {
		t.Errorf("GetByShort: got %q, want %q", gotOriginal, "https://example.com")
	}

	gotShort, err := c.GetByOriginal(t.Context(), "https://example.com")
	if err != nil {
		t.Fatalf("unexpected error on GetByOriginal: %v", err)
	}
	if gotShort != "abc123" {
		t.Errorf("GetByOriginal: got %q, want %q", gotShort, "abc123")
	}
}

func TestGetNotFound(t *testing.T) {
	tests := []struct {
		name string
		fn   func(c *Cache) error
	}{
		{
			name: "GetByShort missing",
			fn: func(c *Cache) error {
				_, err := c.GetByShort(t.Context(), "missing")
				return err
			},
		},
		{
			name: "GetByOriginal missing",
			fn: func(c *Cache) error {
				_, err := c.GetByOriginal(t.Context(), "https://missing.com")
				return err
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := New()

			err := tc.fn(c)
			if !errors.Is(err, domain.ErrNotFound) {
				t.Errorf("got error %v, want %v", err, domain.ErrNotFound)
			}
		})
	}
}

func TestSaveDuplicate(t *testing.T) {
	tests := []struct {
		name   string
		first  domain.URL
		second domain.URL
	}{
		{
			name:   "duplicate original",
			first:  domain.URL{Short: "abc123", Original: "https://example.com"},
			second: domain.URL{Short: "xyz789", Original: "https://example.com"},
		},
		{
			name:   "duplicate short",
			first:  domain.URL{Short: "abc123", Original: "https://example.com"},
			second: domain.URL{Short: "abc123", Original: "https://other.com"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := New()

			err := c.Save(t.Context(), tc.first)
			if err != nil {
				t.Fatalf("first Save failed: %v", err)
			}

			err = c.Save(t.Context(), tc.second)
			if !errors.Is(err, domain.ErrAlreadyExists) {
				t.Errorf("got error %v, want %v", err, domain.ErrAlreadyExists)
			}
		})
	}
}
