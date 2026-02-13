package storage

import "errors"

var (
	ErrNotFound       = errors.New("not found")
	ErrOriginalExists = errors.New("original already exists")
	ErrCodeExists     = errors.New("code already exists")
	ErrEmptyURL       = errors.New("url is empty")
)
