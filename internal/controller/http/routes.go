package controller

import "net/http"

func Routes(svc Service) http.Handler {
	mux := http.NewServeMux()

	handlers := NewHandlers(svc)

	mux.HandleFunc("POST /shorten", handlers.CreateShortURL)
	mux.HandleFunc("GET /{shortURL}", handlers.GetOriginalURL)

	return mux
}
