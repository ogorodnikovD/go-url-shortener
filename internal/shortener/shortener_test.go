package shortener

import (
	"strings"
	"testing"
)

func TestGenerateLength(t *testing.T) {
	s, err := Generate()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(s) != length {
		t.Errorf("got length %d, want %d", len(s), length)
	}
}

func TestGenerateAlphabet(t *testing.T) {
	s, err := Generate()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for i, ch := range s {
		if !strings.ContainsRune(alphabet, ch) {
			t.Errorf("char %q at position %d not in alphabet", ch, i)
		}
	}
}

