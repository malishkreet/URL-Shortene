package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"url-Shortener/internal/shortcode"
	"url-Shortener/internal/storage"
)

type CodeGenFunc func() (string, error)

type Service struct {
	store storage.Store
	gen   CodeGenFunc
}

const maxAttempts = 10

func NewService(store storage.Store) *Service {
	return NewServiceGenerator(store, shortcode.Generate)
}

func NewServiceGenerator(store storage.Store, gen CodeGenFunc) *Service {
	if gen == nil {
		gen = shortcode.Generate
	}
	return &Service{
		store: store,
		gen:   gen,
	}
}

func (service *Service) CreateShortURL(ctx context.Context, originalUrl string) (string, error) {
	originalUrl = strings.TrimSpace(originalUrl)
	if originalUrl == "" {
		return "", storage.ErrEmptyURL
	}

	if existing, err := service.store.GetCode(ctx, originalUrl); err == nil {
		return existing, nil
	} else if !errors.Is(err, storage.ErrNotFound) {
		return "", fmt.Errorf("get code: %w", err)
	}

	for i := 0; i < maxAttempts; i++ {
		c, err := service.gen()
		if err != nil {
			return "", fmt.Errorf("generate code: %w", err)
		}

		err = service.store.SaveURL(ctx, originalUrl, c)

		if err == nil {
			return c, nil
		}

		if errors.Is(err, storage.ErrOriginalExists) {
			existing, err2 := service.store.GetCode(ctx, originalUrl)
			if err2 != nil {
				return "", fmt.Errorf("get code after original exists: %w", err2)
			}
			return existing, nil
		}

		if errors.Is(err, storage.ErrCodeExists) {
			continue
		}

		return "", fmt.Errorf("save url: %w", err)
	}

	return "", fmt.Errorf("failed to generate unique code")
}

func (service *Service) GetOriginalURL(ctx context.Context, code string) (string, error) {
	originalUrl, err := service.store.GetOriginal(ctx, code)
	if err == nil {
		return originalUrl, nil
	}
	if errors.Is(err, storage.ErrNotFound) {
		return "", err
	}
	return "", fmt.Errorf("get original: %w", err)
}
