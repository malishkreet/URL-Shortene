package service

import (
	"context"
	"errors"
	"testing"
	"url-Shortener/internal/storage"
	"url-Shortener/internal/storage/memory"
)

func TestService_CreateShortURL_Idempot(testing *testing.T) {
	ctx := context.Background()
	store := memory.NewMemoryStorage()

	calls := 0
	gen := func() (string, error) {
		calls++
		return "AAAAAAAAAA", nil
	}

	serviceGener := NewServiceGenerator(store, gen)
	originalUrl := "https://a.com"

	codeOne, err := serviceGener.CreateShortURL(ctx, originalUrl)
	if err != nil {
		testing.Fatal("CreateShortURL() return error:", err)
	}
	codeTwo, err := serviceGener.CreateShortURL(ctx, originalUrl)
	if err != nil {
		testing.Fatal("CreateShortURL() return error:", err)
	}
	if codeOne != codeTwo {
		testing.Fatal("the codes must match:", codeOne, codeTwo)
	}
	if calls != 1 {
		testing.Fatal("the generator must be called once, and it was called:", calls)
	}
}

func TestService_CreateShortURL_RetryOnCollision(testing *testing.T) {
	ctx := context.Background()
	store := memory.NewMemoryStorage()

	if err := store.SaveURL(ctx, "https://a.com", "AAAAAAAAAA"); err != nil {
		testing.Fatal("pre Put error:", err)
	}

	seq := []string{"AAAAAAAAAA", "BBBBBBBBBB"}
	index := 0
	gen := func() (string, error) {
		if index >= len(seq) {
			return "", errors.New("max of code")
		}
		c := seq[index]
		index++
		return c, nil
	}

	serviceGener := NewServiceGenerator(store, gen)
	code, err := serviceGener.CreateShortURL(ctx, "https://b.com")
	if err != nil {
		testing.Fatal("CreateShortURL() return error:", err)
	}
	if code != "BBBBBBBBBB" {
		testing.Fatal("invalid code:", code)
	}
}

func TestService_GetOriginalURL_NotFound(testing *testing.T) {
	ctx := context.Background()
	store := NewService(memory.NewMemoryStorage())

	_, err := store.GetOriginalURL(ctx, "NOPE")
	if !errors.Is(err, storage.ErrNotFound) {
		testing.Fatal("expected ErrNotFound, received:", err)
	}
}

func TestService_CreateShortURL_MaxAttempts(testing *testing.T) {
	ctx := context.Background()
	store := memory.NewMemoryStorage()

	if err := store.SaveURL(ctx, "https://a.com", "AAAAAAAAAA"); err != nil {
		testing.Fatal("pre SaveURL error:", err)
	}

	genCalls := 0
	gen := func() (string, error) {
		genCalls++
		return "AAAAAAAAAA", nil
	}

	serviceGener := NewServiceGenerator(store, gen)

	_, err := serviceGener.CreateShortURL(ctx, "https://b.com")
	if err == nil {
		testing.Fatal("i expected an error, but there wasn't one")
	}
	if genCalls != maxAttempts {
		testing.Fatal("the generator was called more than maxAttempts times:", genCalls)
	}
}
