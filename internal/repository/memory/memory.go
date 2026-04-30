package memory

import (
	"context"
	"sync"

	"github.com/ogorodnikovD/go-url-shortener/internal/domain"
)

type Cache struct {
	mu         sync.RWMutex
	shortToURL map[string]string
	urlToShort map[string]string
}

func New() *Cache {
	return &Cache{
		shortToURL: make(map[string]string),
		urlToShort: make(map[string]string),
	}
}

func (s *Cache) Save(ctx context.Context, shortURL, originalURL string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, ok := s.urlToShort[originalURL]
	if ok {
		return domain.ErrAlreadyExists
	}
	_, ok = s.shortToURL[shortURL]
	if ok {
		return domain.ErrAlreadyExists
	}

	s.shortToURL[shortURL] = originalURL
	s.urlToShort[originalURL] = shortURL
	return nil
}

func (s *Cache) GetByShort(ctx context.Context, shortURL string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	originalURL, ok := s.shortToURL[shortURL]
	if !ok {
		return "", domain.ErrNotFound
	}
	return originalURL, nil
}

func (s *Cache) GetByOriginal(ctx context.Context, originalURL string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	shortURL, ok := s.urlToShort[originalURL]
	if !ok {
		return "", domain.ErrNotFound
	}
	return shortURL, nil
}
