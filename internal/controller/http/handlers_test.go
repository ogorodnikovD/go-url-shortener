package controller

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ogorodnikovD/go-url-shortener/internal/domain"
	"github.com/ogorodnikovD/go-url-shortener/internal/dto"
)

type mockShortener struct {
	createFn func(ctx context.Context, in dto.CreateShortURLInput) (dto.CreateShortURLOutput, error)
	getFn    func(ctx context.Context, in dto.GetOriginalURLInput) (dto.GetOriginalURLOutput, error)
}

func (m *mockShortener) CreateShortURL(ctx context.Context, in dto.CreateShortURLInput) (dto.CreateShortURLOutput, error) {
	return m.createFn(ctx, in)
}

func (m *mockShortener) GetOriginalURL(ctx context.Context, in dto.GetOriginalURLInput) (dto.GetOriginalURLOutput, error) {
	return m.getFn(ctx, in)
}

func TestCreateShortURL_Decode(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{
			name:       "empty body",
			body:       ``,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid json",
			body:       `not json`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "wrong type",
			body:       `{"url": 123}`,
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := &mockShortener{
				createFn: func(ctx context.Context, in dto.CreateShortURLInput) (dto.CreateShortURLOutput, error) {
					t.Fatalf("usecase should not be called for malformed body")
					return dto.CreateShortURLOutput{}, nil
				},
			}
			rr := doRequest(svc, http.MethodPost, "/shorten", tc.body)

			if rr.Code != tc.wantStatus {
				t.Errorf("got status %d, want %d", rr.Code, tc.wantStatus)
			}
		})
	}
}

func TestCreateShortURL_Success(t *testing.T) {
	svc := &mockShortener{
		createFn: func(ctx context.Context, in dto.CreateShortURLInput) (dto.CreateShortURLOutput, error) {
			if in.Original != "https://example.com" {
				t.Errorf("usecase got Original=%q, want %q", in.Original, "https://example.com")
			}
			return dto.CreateShortURLOutput{Short: "abc1234567"}, nil
		},
	}

	rr := doRequest(svc, http.MethodPost, "/shorten", `{"url":"https://example.com"}`)

	if rr.Code != http.StatusCreated {
		t.Fatalf("got status %d, want %d", rr.Code, http.StatusCreated)
	}

	var resp createResponse
	err := json.NewDecoder(rr.Body).Decode(&resp)
	if err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.ShortURL != "abc1234567" {
		t.Errorf("got short_url %q, want %q", resp.ShortURL, "abc1234567")
	}
}

func TestCreateShortURL_UsecaseErrors(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{
			name:       "invalid url",
			err:        domain.ErrInvalidURL,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "code generation failed",
			err:        domain.ErrCodeGenerationFailed,
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:       "unexpected error",
			err:        errors.New("boom"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := &mockShortener{
				createFn: func(ctx context.Context, in dto.CreateShortURLInput) (dto.CreateShortURLOutput, error) {
					return dto.CreateShortURLOutput{}, tc.err
				},
			}

			rr := doRequest(svc, http.MethodPost, "/shorten", `{"url":"https://example.com"}`)

			if rr.Code != tc.wantStatus {
				t.Errorf("got status %d, want %d", rr.Code, tc.wantStatus)
			}
		})
	}
}

func TestGetOriginalURL_Success(t *testing.T) {
	svc := &mockShortener{
		getFn: func(ctx context.Context, in dto.GetOriginalURLInput) (dto.GetOriginalURLOutput, error) {
			if in.Short != "abc1234567" {
				t.Errorf("usecase got Short=%q, want %q", in.Short, "abc1234567")
			}
			return dto.GetOriginalURLOutput{Original: "https://example.com"}, nil
		},
	}

	rr := doRequest(svc, http.MethodGet, "/abc1234567", "")

	if rr.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d", rr.Code, http.StatusOK)
	}

	var resp getResponse
	err := json.NewDecoder(rr.Body).Decode(&resp)
	if err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.OriginalURL != "https://example.com" {
		t.Errorf("got original_url %q, want %q", resp.OriginalURL, "https://example.com")
	}
}

func TestGetOriginalURL_UsecaseErrors(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{
			name:       "not found",
			err:        domain.ErrNotFound,
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "invalid url",
			err:        domain.ErrInvalidURL,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "unexpected error",
			err:        errors.New("boom"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := &mockShortener{
				getFn: func(ctx context.Context, in dto.GetOriginalURLInput) (dto.GetOriginalURLOutput, error) {
					return dto.GetOriginalURLOutput{}, tc.err
				},
			}

			rr := doRequest(svc, http.MethodGet, "/abc1234567", "")

			if rr.Code != tc.wantStatus {
				t.Errorf("got status %d, want %d", rr.Code, tc.wantStatus)
			}
		})
	}
}

func doRequest(svc Shortener, method, target, body string) *httptest.ResponseRecorder {
	var reader *strings.Reader
	if body != "" {
		reader = strings.NewReader(body)
	} else {
		reader = strings.NewReader("")
	}

	req := httptest.NewRequest(method, target, reader)
	rr := httptest.NewRecorder()
	Routes(svc).ServeHTTP(rr, req)
	return rr
}
