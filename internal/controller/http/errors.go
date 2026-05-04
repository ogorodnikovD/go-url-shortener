package controller

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/ogorodnikovD/go-url-shortener/internal/domain"
	"github.com/ogorodnikovD/go-url-shortener/pkg/render"
)

func clientError(w http.ResponseWriter, status int, msg string) {
	render.JSON(w, status, errorResponse{Error: msg})
}

func serverError(w http.ResponseWriter, r *http.Request, err error) {
	slog.Error("server error",
		"method", r.Method,
		"path", r.URL.Path,
		"err", err,
	)
	render.JSON(w, http.StatusInternalServerError, errorResponse{Error: "internal server error"})
}

func handleUsecaseError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidURL):
		clientError(w, http.StatusBadRequest, domain.ErrInvalidURL.Error())
	case errors.Is(err, domain.ErrNotFound):
		clientError(w, http.StatusNotFound, "not found")
	default:
		serverError(w, r, err)
	}
}
