package controller

import (
	"net/http"

	"github.com/ogorodnikovD/go-url-shortener/internal/dto"
	"github.com/ogorodnikovD/go-url-shortener/pkg/render"
)

func (h *Handlers) GetOriginalURL(w http.ResponseWriter, r *http.Request) {
	input := dto.GetOriginalURLInput{
		Short: r.PathValue("shortURL"),
	}

	output, err := h.svc.GetOriginalURL(r.Context(), input)
	if err != nil {
		handleUsecaseError(w, r, err)
		return
	}

	render.JSON(w, http.StatusOK, getResponse{output.Original})
}
