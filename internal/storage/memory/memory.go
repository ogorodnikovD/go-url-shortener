package memory

import (
	"sync"

	"github.com/ogorodnikovD/go-url-shortener/internal/storage"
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

func (s *Cache) Save(shortURL, originalURL string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, ok := s.urlToShort[originalURL]
	if ok {
		return storage.ErrAlreadyExists
	}
	_, ok = s.shortToURL[shortURL]
	if ok {
		return storage.ErrAlreadyExists
	}

	s.shortToURL[shortURL] = originalURL
	s.urlToShort[originalURL] = shortURL
	return nil
}

func (s *Cache) GetByShort(shortURL string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	originalURL, ok := s.shortToURL[shortURL]
	if !ok {
		return "", storage.ErrNotFound
	}
	return originalURL, nil
}

func (s *Cache) GetByOriginal(originalURL string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	shortURL, ok := s.urlToShort[originalURL]
	if !ok {
		return "", storage.ErrNotFound
	}
	return shortURL, nil
}
