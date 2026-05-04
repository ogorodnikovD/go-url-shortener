package controller

import (
	"encoding/json"
	"net/http"

	"github.com/ogorodnikovD/go-url-shortener/internal/dto"
	"github.com/ogorodnikovD/go-url-shortener/pkg/render"
)

func (h *Handlers) CreateShortURL(w http.ResponseWriter, r *http.Request) {
	var req createRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		clientError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	output, err := h.svc.CreateShortURL(r.Context(), dto.CreateShortURLInput{Original: req.URL})
	if err != nil {
		handleUsecaseError(w, r, err)
		return
	}

	render.JSON(w, http.StatusCreated, createResponse{ShortURL: output.Short})
}
