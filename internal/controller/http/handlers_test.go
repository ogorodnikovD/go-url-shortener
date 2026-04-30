package controller

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ogorodnikovD/go-url-shortener/internal/storage/memory"
)

func newTestApp() *application {
	return &application{
		logger:  slog.New(slog.NewJSONHandler(io.Discard, nil)),
		storage: memory.New(),
	}
}

func TestCreateShortURL_Statuses(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{
			name:       "valid url",
			body:       `{"url":"https://example.com"}`,
			wantStatus: http.StatusCreated,
		},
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
			name:       "missing url field",
			body:       `{}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "empty url field",
			body:       `{"url":""}`,
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			app := newTestApp()

			req := httptest.NewRequest(http.MethodPost, "/shorten", strings.NewReader(tc.body))
			rr := httptest.NewRecorder()

			app.routes().ServeHTTP(rr, req)

			if rr.Code != tc.wantStatus {
				t.Errorf("got status %d, want %d", rr.Code, tc.wantStatus)
			}
		})
	}
}

func TestCreateShortURL_ReturnsShortURL(t *testing.T) {
	app := newTestApp()

	req := httptest.NewRequest(http.MethodPost, "/shorten", strings.NewReader(`{"url":"https://example.com"}`))
	rr := httptest.NewRecorder()

	app.routes().ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("got status %d, want %d", rr.Code, http.StatusCreated)
	}

	var resp createResponse
	err := json.NewDecoder(rr.Body).Decode(&resp)
	if err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(resp.ShortURL) != 10 {
		t.Errorf("got short_url length %d, want 10", len(resp.ShortURL))
	}
}

func TestCreateShortURL_Idempotent(t *testing.T) {
	app := newTestApp()
	mux := app.routes()

	body := `{"url":"https://example.com"}`

	req1 := httptest.NewRequest(http.MethodPost, "/shorten", strings.NewReader(body))
	rr1 := httptest.NewRecorder()
	mux.ServeHTTP(rr1, req1)

	if rr1.Code != http.StatusCreated {
		t.Fatalf("first call: got status %d, want %d", rr1.Code, http.StatusCreated)
	}

	var resp1 createResponse
	err := json.NewDecoder(rr1.Body).Decode(&resp1)
	if err != nil {
		t.Fatalf("decode first response: %v", err)
	}

	req2 := httptest.NewRequest(http.MethodPost, "/shorten", strings.NewReader(body))
	rr2 := httptest.NewRecorder()
	mux.ServeHTTP(rr2, req2)

	if rr2.Code != http.StatusOK {
		t.Fatalf("second call: got status %d, want %d", rr2.Code, http.StatusOK)
	}

	var resp2 createResponse
	err = json.NewDecoder(rr2.Body).Decode(&resp2)
	if err != nil {
		t.Fatalf("decode second response: %v", err)
	}

	if resp1.ShortURL != resp2.ShortURL {
		t.Errorf("second call returned different short URL: %q vs %q", resp1.ShortURL, resp2.ShortURL)
	}
}

func TestGetOriginalURL(t *testing.T) {
	app := newTestApp()
	mux := app.routes()

	err := app.storage.Save("abc1234567", "https://example.com")
	if err != nil {
		t.Fatalf("preload storage: %v", err)
	}

	tests := []struct {
		name       string
		shortURL   string
		wantStatus int
		wantBody   string
	}{
		{
			name:       "existing short url",
			shortURL:   "abc1234567",
			wantStatus: http.StatusOK,
			wantBody:   "https://example.com",
		},
		{
			name:       "non-existent short url",
			shortURL:   "missing000",
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/shorten/"+tc.shortURL, nil)
			rr := httptest.NewRecorder()

			mux.ServeHTTP(rr, req)

			if rr.Code != tc.wantStatus {
				t.Errorf("got status %d, want %d", rr.Code, tc.wantStatus)
			}
			if tc.wantBody == "" {
				return
			}
			var resp getResponse
			err := json.NewDecoder(rr.Body).Decode(&resp)
			if err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if resp.OriginalURL != tc.wantBody {
				t.Errorf("got %q, want %q", resp.OriginalURL, tc.wantBody)
			}
		})
	}
}
