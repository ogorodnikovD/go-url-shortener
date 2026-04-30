package controller

import (
	"encoding/json"
	"net/http"

	"github.com/ogorodnikovD/go-url-shortener/pkg/render"
)

func (h *Handlers) CreateShortURL(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil || req.URL == "" {
		render.JSON(w, http.StatusBadRequest, errorResponse{"invalid request body"})
		return
	}

	shortURL, err := h.svc.CreateShortURL(r.Context(), req.URL)
	if err != nil {
		//TODO: serverError(w, r, err)
		return
	}

	render.JSON(w, http.StatusCreated, createResponse{shortURL})
}
