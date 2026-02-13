package storage

import (
	"context"
)

type Store interface {
	GetOriginal(ctx context.Context, code string) (string, error)
	GetCode(ctx context.Context, originalURL string) (string, error)
	SaveURL(ctx context.Context, originalURL, code string) error
	Close() error
}
