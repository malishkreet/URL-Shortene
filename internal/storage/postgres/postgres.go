package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	pq "github.com/lib/pq"
	"url-Shortener/internal/storage"
)

type Storage struct {
	db *sql.DB
}

func NewPostgresStorege(ctx context.Context, dsn string) (*Storage, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("postgres: sql open: %w", err)
	}

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("postgres: db ping: %w", err)
	}

	store := &Storage{db: db}
	if err := store.ensureSchema(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}

	return store, nil
}

func (store *Storage) ensureSchema(ctx context.Context) error {
	const q = `
	CREATE TABLE IF NOT EXISTS urls (
  	short_code VARCHAR(10) PRIMARY KEY,
  	original_url TEXT NOT NULL UNIQUE,
  	CONSTRAINT urls_short_code_len_chk CHECK (char_length(short_code) = 10)
	);`
	_, err := store.db.ExecContext(ctx, q)
	if err != nil {
		return fmt.Errorf("postgres: ensure schema: %w", err)
	}
	return nil
}

func (store *Storage) GetOriginal(ctx context.Context, code string) (string, error) {
	const q = `SELECT original_url FROM urls WHERE short_code = $1`

	var originalUrl string
	err := store.db.QueryRowContext(ctx, q, code).Scan(&originalUrl)
	if err == nil {
		return originalUrl, nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return "", storage.ErrNotFound
	}
	return "", fmt.Errorf("postgres: get original: %w", err)
}

func (store *Storage) GetCode(ctx context.Context, originalUrl string) (string, error) {
	const q = `SELECT short_code FROM urls WHERE original_url = $1`

	var code string
	err := store.db.QueryRowContext(ctx, q, originalUrl).Scan(&code)
	if err == nil {
		return code, nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return "", storage.ErrNotFound
	}
	return "", fmt.Errorf("postgres: get code: %w", err)
}

func (store *Storage) SaveURL(ctx context.Context, originalUrl, code string) error {
	const q = `
		INSERT INTO urls (short_code, original_url)
		VALUES ($1, $2)
		ON CONFLICT (original_url) DO NOTHING
	`
	res, err := store.db.ExecContext(ctx, q, code, originalUrl)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && string(pqErr.Code) == "23505" {
			return storage.ErrCodeExists
		}
		return fmt.Errorf("postgres: save url: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("postgres: save url rows affected: %w", err)
	}
	if affected == 0 {
		return storage.ErrOriginalExists
	}
	return nil
}

func (store *Storage) Close() error {
	return store.db.Close()
}
