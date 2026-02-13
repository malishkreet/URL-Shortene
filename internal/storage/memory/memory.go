package memory

import (
	"context"
	"sync"
	"url-Shortener/internal/storage"
)

type Storage struct {
	mu        sync.RWMutex
	codeToURL map[string]string
	urlToCode map[string]string
}

func NewMemoryStorage() *Storage {
	return &Storage{
		codeToURL: make(map[string]string),
		urlToCode: make(map[string]string),
	}
}

func (store *Storage) GetOriginal(ctx context.Context, code string) (string, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	originalURL, ok := store.codeToURL[code]
	if !ok {
		return "", storage.ErrNotFound
	}
	return originalURL, nil
}

func (store *Storage) GetCode(ctx context.Context, originalUrl string) (string, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	code, ok := store.urlToCode[originalUrl]
	if !ok {
		return "", storage.ErrNotFound
	}
	return code, nil
}

func (store *Storage) SaveURL(ctx context.Context, originalUrl, code string) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	if _, ok := store.urlToCode[originalUrl]; ok {
		return storage.ErrOriginalExists
	}
	if _, ok := store.codeToURL[code]; ok {
		return storage.ErrCodeExists
	}
	store.urlToCode[originalUrl] = code
	store.codeToURL[code] = originalUrl
	return nil
}

func (store *Storage) Close() error {
	return nil
}
