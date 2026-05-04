package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/ogorodnikovD/go-url-shortener/config"
	controller "github.com/ogorodnikovD/go-url-shortener/internal/controller/http"
	"github.com/ogorodnikovD/go-url-shortener/internal/repository/memory"
	"github.com/ogorodnikovD/go-url-shortener/internal/repository/postgres"
	"github.com/ogorodnikovD/go-url-shortener/internal/shortener"
	"github.com/ogorodnikovD/go-url-shortener/internal/usecase"
	"github.com/ogorodnikovD/go-url-shortener/pkg/httpserver"
)

const shutdownTimeout = 10 * time.Second

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	cfg, err := config.InitConfig()
	if err != nil {
		log.Fatalf("init config: %v", err)
	}

	err = AppRun(ctx, cfg)
	if err != nil {
		log.Fatalf("app run: %v", err)
	}
}

func AppRun(ctx context.Context, cfg config.Config) error {
	repo, err := newStorage(ctx, cfg.Storage.Kind, cfg.Storage.DSN)
	if err != nil {
		return fmt.Errorf("init storage: %w", err)
	}
	if c, ok := repo.(io.Closer); ok {
		defer c.Close()
	}

	svc := usecase.New(repo, shortener.Generate)
	handler := controller.Routes(svc)
	srv := httpserver.New(handler, cfg.HTTP)

	select {
	case <-ctx.Done():
		log.Println("shutdown signal received")
	case err = <-srv.Notify():
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("server notify: %w", err)
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	err = srv.Shutdown(shutdownCtx)
	if err != nil {
		return fmt.Errorf("server shutdown: %w", err)
	}
	return nil
}

func newStorage(ctx context.Context, kind, dsn string) (usecase.Repository, error) {
	switch kind {
	case "memory":
		return memory.New(), nil
	case "postgres":
		if dsn == "" {
			return nil, fmt.Errorf("dsn is required when storage=postgres")
		}
		return postgres.New(ctx, dsn)
	default:
		return nil, fmt.Errorf("unknown storage %q (expected: memory | postgres)", kind)
	}
}
