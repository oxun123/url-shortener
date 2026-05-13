package store

import (
	"errors"
	"sync"
	"url-shortener-go/internal/models"
)

type Store struct {
	mu   sync.RWMutex
	urls map[string]*models.URL
}

func New() *Store {
	return &Store{
		urls: make(map[string]*models.URL),
	}
}

func (s *Store) Save(url *models.URL) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.urls[url.Code]; exists {
		return errors.New("code already exists")
	}

	s.urls[url.Code] = url
	return nil
}

func (s *Store) GetByCode(code string) (*models.URL, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	url, exists := s.urls[code]
	if !exists {
		return nil, errors.New("url not found")
	}

	return url, nil
}

func (s *Store) IncrementClicks(code string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if url, exists := s.urls[code]; exists {
		url.Clicks++
	}
}

func (s *Store) GetAll() []*models.URL {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*models.URL, 0, len(s.urls))
	for _, url := range s.urls {
		result = append(result, url)
	}

	return result
}
