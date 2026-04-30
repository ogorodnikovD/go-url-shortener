package main

import (
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/ogorodnikovD/go-url-shortener/internal/repository/memory"
	"github.com/ogorodnikovD/go-url-shortener/internal/repository/postgres"
	"golang.org/x/mod/sumdb/storage"
)

func main() {
	storageType := flag.String("storage", "memory", "storage backend: memory | postgres")
	dsn := flag.String("dsn", "", "postgres connection string (required when -storage=postgres)")
	addr := flag.String("addr", ":8080", "HTTP network address")
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	stor, err := newStorage(*storageType, *dsn)
	if err != nil {
		logger.Error("failed to init storage", "error", err)
		os.Exit(1)
	}

	logger.Info("starting server", "addr", *addr, "storage", *storageType)

	err = http.ListenAndServe(*addr, app.routes())
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
}

func newStorage(kind, dsn string) (storage.Storage, error) {
	switch kind {
	case "memory":
		return memory.New(), nil
	case "postgres":
		if dsn == "" {
			return nil, fmt.Errorf("-dsn is required when -storage=postgres")
		}
		return postgres.New(dsn)
	default:
		return nil, fmt.Errorf("unknown storage %q (expected: memory | postgres)", kind)
	}
}
