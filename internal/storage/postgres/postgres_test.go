package postgres

import (
	"context"
	"errors"
	"testing"
	"github.com/DATA-DOG/go-sqlmock"
	pq "github.com/lib/pq"
	"url-Shortener/internal/storage"
)

const saveURLZapros = `
	INSERT INTO urls (short_code, original_url)
	VALUES ($1, $2)
	ON CONFLICT (original_url) DO NOTHING
`

func TestSaveURL(testing *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		testing.Fatal("sqlmock.New:", err)
	}
	defer db.Close()

	store := &Storage{db: db}

	code := "AAAAAAAAAA"
	originalUrl := "https://a.com/"

	mock.ExpectExec(saveURLZapros).
		WithArgs(code, originalUrl).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := store.SaveURL(context.Background(), originalUrl, code); err != nil {
		testing.Fatal("expected nil, got:", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		testing.Fatal("expectations:", err)
	}
}

func TestSaveURL_Conf(testing *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		testing.Fatal("sqlmock.New return error:", err)
	}
	defer db.Close()

	store := &Storage{db: db}

	mock.ExpectExec(saveURLZapros).
		WithArgs("AAAAAAAAAA", "https://a.com/").
		WillReturnError(&pq.Error{Code: "23505"})

	err = store.SaveURL(context.Background(), "https://a.com/", "AAAAAAAAAA")
	if !errors.Is(err, storage.ErrCodeExists) {
		testing.Fatal("expected ErrCodeExists, received:", err)
	}

	mock.ExpectExec(saveURLZapros).
		WithArgs("BBBBBBBBBB", "https://a.com/").
		WillReturnResult(sqlmock.NewResult(0, 0))

	err = store.SaveURL(context.Background(), "https://a.com/", "BBBBBBBBBB")
	if !errors.Is(err, storage.ErrOriginalExists) {
		testing.Fatal("expected ErrOriginalExists, received:", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		testing.Fatal("sqlmock expectations did not match:", err)
	}
}
