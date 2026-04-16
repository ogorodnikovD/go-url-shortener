package memory

import (
	"errors"
	"testing"

	"github.com/ogorodnikovD/go-url-shortener/internal/storage"
)

func TestSaveAndGetByShort(t *testing.T) {
	c := New()

	err := c.Save("abc123", "https://example.com")
	if err != nil {
		t.Fatalf("unexpected error on Save: %v", err)
	}

	got, err := c.GetByShort("abc123")
	if err != nil {
		t.Fatalf("unexpected error on GetByShort: %v", err)
	}
	if got != "https://example.com" {
		t.Errorf("got %q, want %q", got, "https://example.com")
	}
}

func TestSaveAndGetByOriginal(t *testing.T) {
	c := New()

	err := c.Save("abc123", "https://example.com")
	if err != nil {
		t.Fatalf("unexpected error on Save: %v", err)
	}

	got, err := c.GetByOriginal("https://example.com")
	if err != nil {
		t.Fatalf("unexpected error on GetByOriginal: %v", err)
	}
	if got != "abc123" {
		t.Errorf("got %q, want %q", got, "abc123")
	}
}

func TestGetByShortNotFound(t *testing.T) {
	c := New()

	_, err := c.GetByShort("missing")
	if !errors.Is(err, storage.ErrNotFound) {
		t.Errorf("got error %v, want %v", err, storage.ErrNotFound)
	}
}

func TestGetByOriginalNotFound(t *testing.T) {
	c := New()

	_, err := c.GetByOriginal("https://missing.com")
	if !errors.Is(err, storage.ErrNotFound) {
		t.Errorf("got error %v, want %v", err, storage.ErrNotFound)
	}
}

func TestSaveDuplicateOriginal(t *testing.T) {
	c := New()

	err := c.Save("abc123", "https://example.com")
	if err != nil {
		t.Fatalf("first Save failed: %v", err)
	}

	err = c.Save("xyz789", "https://example.com")
	if !errors.Is(err, storage.ErrAlreadyExists) {
		t.Errorf("got error %v, want %v", err, storage.ErrAlreadyExists)
	}
}

func TestSaveDuplicateShort(t *testing.T) {
	c := New()

	err := c.Save("abc123", "https://example.com")
	if err != nil {
		t.Fatalf("first Save failed: %v", err)
	}

	err = c.Save("abc123", "https://other.com")
	if !errors.Is(err, storage.ErrAlreadyExists) {
		t.Errorf("got error %v, want %v", err, storage.ErrAlreadyExists)
	}
}
