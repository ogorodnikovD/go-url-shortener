package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/ogorodnikovD/go-url-shortener/internal/domain"
)

const uniqueViolationCode = "23505"

type Postgres struct {
	db *sql.DB
}

func New(ctx context.Context, dsn string) (*Postgres, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	err = db.PingContext(pingCtx)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("ping db: %w", err)
	}

	return &Postgres{db: db}, nil
}

func (p *Postgres) Close() error {
	return p.db.Close()
}

func (p *Postgres) Save(ctx context.Context, shortURL, originalURL string) error {
	const query = `INSERT INTO urls (short_url, original_url) VALUES ($1, $2)`

	_, err := p.db.ExecContext(ctx, query, shortURL, originalURL)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolationCode {
			return domain.ErrAlreadyExists
		}
		return err
	}
	return nil
}

func (p *Postgres) GetByShort(ctx context.Context, shortURL string) (string, error) {
	const query = `SELECT original_url FROM urls WHERE short_url = $1`

	var originalURL string
	err := p.db.QueryRowContext(ctx, query, shortURL).Scan(&originalURL)
	if errors.Is(err, sql.ErrNoRows) {
		return "", domain.ErrNotFound
	}
	if err != nil {
		return "", err
	}
	return originalURL, nil
}

func (p *Postgres) GetByOriginal(ctx context.Context, originalURL string) (string, error) {
	const query = `SELECT short_url FROM urls WHERE original_url = $1`

	var shortURL string
	err := p.db.QueryRowContext(ctx, query, originalURL).Scan(&shortURL)
	if errors.Is(err, sql.ErrNoRows) {
		return "", domain.ErrNotFound
	}
	if err != nil {
		return "", err
	}
	return shortURL, nil
}
