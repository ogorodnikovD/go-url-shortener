package main

import "net/http"

func (app *application) routes() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /shorten", app.CreateShortURL)
	mux.HandleFunc("GET /shorten/{shortURL}", app.GetOriginalURL)

	return mux
}
