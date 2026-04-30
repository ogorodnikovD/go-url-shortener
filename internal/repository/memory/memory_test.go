package memory

import (
	"errors"
	"testing"

	"github.com/ogorodnikovD/go-url-shortener/internal/domain"
)

//TODO: table-driven tests

func TestSaveAndGetByShort(t *testing.T) {
	c := New()

	err := c.Save(t.Context(), "abc123", "https://example.com")
	if err != nil {
		t.Fatalf("unexpected error on Save: %v", err)
	}

	got, err := c.GetByShort(t.Context(), "abc123")
	if err != nil {
		t.Fatalf("unexpected error on GetByShort: %v", err)
	}
	if got != "https://example.com" {
		t.Errorf("got %q, want %q", got, "https://example.com")
	}
}

func TestSaveAndGetByOriginal(t *testing.T) {
	c := New()

	err := c.Save(t.Context(), "abc123", "https://example.com")
	if err != nil {
		t.Fatalf("unexpected error on Save: %v", err)
	}

	got, err := c.GetByOriginal(t.Context(), "https://example.com")
	if err != nil {
		t.Fatalf("unexpected error on GetByOriginal: %v", err)
	}
	if got != "abc123" {
		t.Errorf("got %q, want %q", got, "abc123")
	}
}

func TestGetByShortNotFound(t *testing.T) {
	c := New()

	_, err := c.GetByShort(t.Context(), "missing")
	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("got error %v, want %v", err, domain.ErrNotFound)
	}
}

func TestGetByOriginalNotFound(t *testing.T) {
	c := New()

	_, err := c.GetByOriginal(t.Context(), "https://missing.com")
	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("got error %v, want %v", err, domain.ErrNotFound)
	}
}

func TestSaveDuplicateOriginal(t *testing.T) {
	c := New()

	err := c.Save(t.Context(), "abc123", "https://example.com")
	if err != nil {
		t.Fatalf("first Save failed: %v", err)
	}

	err = c.Save(t.Context(), "xyz789", "https://example.com")
	if !errors.Is(err, domain.ErrAlreadyExists) {
		t.Errorf("got error %v, want %v", err, domain.ErrAlreadyExists)
	}
}

func TestSaveDuplicateShort(t *testing.T) {
	c := New()

	err := c.Save(t.Context(), "abc123", "https://example.com")
	if err != nil {
		t.Fatalf("first Save failed: %v", err)
	}

	err = c.Save(t.Context(), "abc123", "https://other.com")
	if !errors.Is(err, domain.ErrAlreadyExists) {
		t.Errorf("got error %v, want %v", err, domain.ErrAlreadyExists)
	}
}
