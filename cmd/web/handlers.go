package main

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/ogorodnikovD/go-url-shortener/internal/shortener"
	"github.com/ogorodnikovD/go-url-shortener/internal/storage"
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

func (app *application) CreateShortURL(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil || req.URL == "" {
		writeJSON(w, http.StatusBadRequest, errorResponse{"invalid request body"})
		return
	}

	existing, err := app.storage.GetByOriginal(req.URL)
	if err == nil {
		writeJSON(w, http.StatusOK, createResponse{existing})
		return
	}
	if !errors.Is(err, storage.ErrNotFound) {
		app.serverError(w, r, err)
		return
	}

	var shortURL string
	for {
		shortURL, err = shortener.Generate()
		if err != nil {
			app.serverError(w, r, err)
			return
		}
		_, err = app.storage.GetByShort(shortURL)
		if errors.Is(err, storage.ErrNotFound) {
			break
		}
		if err != nil {
			app.serverError(w, r, err)
			return
		}
	}

	if err = app.storage.Save(shortURL, req.URL); err != nil {
		app.serverError(w, r, err)
		return
	}

	writeJSON(w, http.StatusCreated, createResponse{shortURL})
}

func (app *application) GetOriginalURL(w http.ResponseWriter, r *http.Request) {
	shortURL := r.PathValue("shortURL")

	originalURL, err := app.storage.GetByShort(shortURL)
	if errors.Is(err, storage.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, errorResponse{"not found"})
		return
	}
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, getResponse{originalURL})
}
