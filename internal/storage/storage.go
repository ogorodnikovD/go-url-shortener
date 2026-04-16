package storage

import "errors"

var ErrNotFound = errors.New("url not found")
var ErrAlreadyExists = errors.New("url already exists")

type Storage interface {
	Save(shortURL, originalURL string) error

	GetByShort(shortURL string) (string, error)

	GetByOriginal(originalURL string) (string, error)
}
