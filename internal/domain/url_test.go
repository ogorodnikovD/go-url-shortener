package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestURL_Normalize(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		want     string
		wantErr  bool
	}{
		{
			name:  "lowercases scheme and host",
			input: "HTTPS://Example.COM/Path",
			want:  "https://example.com/Path",
		},
		{
			name:  "preserves path case",
			input: "https://example.com/Foo/Bar",
			want:  "https://example.com/Foo/Bar",
		},
		{
			name:  "adds root path when missing",
			input: "https://example.com",
			want:  "https://example.com/",
		},
		{
			name:  "preserves query and fragment",
			input: "https://example.com/path?q=1&x=Y#frag",
			want:  "https://example.com/path?q=1&x=Y#frag",
		},
		{
			name:  "accepts http",
			input: "http://example.com/",
			want:  "http://example.com/",
		},
		{
			name:    "rejects unsupported scheme",
			input:   "ftp://example.com/",
			wantErr: true,
		},
		{
			name:    "rejects empty host",
			input:   "https://",
			wantErr: true,
		},
		{
			name:    "rejects relative path",
			input:   "/foo",
			wantErr: true,
		},
		{
			name:    "rejects garbage",
			input:   "://broken",
			wantErr: true,
		},
		{
			name:    "rejects empty",
			input:   "",
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			u := URL{Original: tc.input}
			err := u.Normalize()

			if tc.wantErr {
				if !errors.Is(err, ErrInvalidURL) {
					t.Errorf("got error %v, want %v", err, ErrInvalidURL)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if u.Original != tc.want {
				t.Errorf("got %q, want %q", u.Original, tc.want)
			}
		})
	}
}

func TestURL_ValidateOriginal(t *testing.T) {
	tests := []struct {
		name     string
		original string
		wantErr  bool
	}{
		{name: "valid https", original: "https://example.com/", wantErr: false},
		{name: "valid http", original: "http://example.com/path", wantErr: false},
		{name: "empty", original: "", wantErr: true},
		{name: "not http", original: "ftp://example.com/", wantErr: true},
		{name: "too long", original: "https://example.com/" + strings.Repeat("a", 2048), wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			u := URL{Original: tc.original}
			err := u.ValidateOriginal()

			if tc.wantErr {
				if !errors.Is(err, ErrInvalidURL) {
					t.Errorf("got error %v, want %v", err, ErrInvalidURL)
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestURL_ValidateShort(t *testing.T) {
	tests := []struct {
		name    string
		short   string
		wantErr bool
	}{
		{name: "valid alphanum", short: "abc1234567", wantErr: false},
		{name: "valid mixed case", short: "AbC123", wantErr: false},
		{name: "empty", short: "", wantErr: true},
		{name: "too long", short: "abcdefghijk", wantErr: true},
		{name: "with dash", short: "abc-123", wantErr: true},
		{name: "with underscore", short: "abc_123", wantErr: true},
		{name: "with space", short: "abc 123", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			u := URL{Short: tc.short}
			err := u.ValidateShort()

			if tc.wantErr {
				if !errors.Is(err, ErrInvalidURL) {
					t.Errorf("got error %v, want %v", err, ErrInvalidURL)
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}
