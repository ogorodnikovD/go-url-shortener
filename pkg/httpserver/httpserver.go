package httpserver

import (
	"context"
	"net"
	"net/http"
	"time"
)

type Config struct {
	Port              string        `default:"8080" envconfig:"HTTP_PORT"`
	ReadHeaderTimeout time.Duration `default:"5s" envconfig:"HTTP_READ_HEADER_TIMEOUT"`
	ReadTimeout       time.Duration `default:"10s" envconfig:"HTTP_READ_TIMEOUT"`
	WriteTimeout      time.Duration `default:"10s" envconfig:"HTTP_WRITE_TIMEOUT"`
	IdleTimeout       time.Duration `default:"60s" envconfig:"HTTP_IDLE_TIMEOUT"`
}

type Server struct {
	server *http.Server
	notify chan error
}

func New(handler http.Handler, c Config) *Server {
	srv := &http.Server{
		Addr:              net.JoinHostPort("", c.Port),
		Handler:           handler,
		ReadHeaderTimeout: c.ReadHeaderTimeout,
		ReadTimeout:       c.ReadTimeout,
		WriteTimeout:      c.WriteTimeout,
		IdleTimeout:       c.IdleTimeout,
	}

	s := &Server{
		server: srv,
		notify: make(chan error, 1),
	}

	s.start()
	return s
}

func (s *Server) start() {
	go func() {
		s.notify <- s.server.ListenAndServe()
		close(s.notify)
	}()
}

func (s *Server) Notify() <-chan error {
	return s.notify
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}
