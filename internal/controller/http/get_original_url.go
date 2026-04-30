package controller

import (
	"errors"
	"net/http"

	"github.com/ogorodnikovD/go-url-shortener/internal/domain"
	"github.com/ogorodnikovD/go-url-shortener/pkg/render"
)

func (h *Handlers) GetOriginalURL(w http.ResponseWriter, r *http.Request) {
	shortURL := r.PathValue("shortURL")

	originalURL, err := h.svc.GetOriginalURL(r.Context(), shortURL)
	if errors.Is(err, domain.ErrNotFound) {
		render.JSON(w, http.StatusNotFound, errorResponse{"not found"})
		return
	}
	if err != nil {
		//TODO: serverError(w, r, err)
		return
	}

	render.JSON(w, http.StatusOK, getResponse{originalURL})
}
