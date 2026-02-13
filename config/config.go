package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	Addr        string
	Storage     string
	DatabaseURL string
}

func LoadConfig() (Config, error) {
	cfg := Config{
		Addr:        strings.TrimSpace(os.Getenv("ADDR")),
		Storage:     strings.TrimSpace(os.Getenv("STORAGE")),
		DatabaseURL: strings.TrimSpace(os.Getenv("DATABASE_URL")),
	}

	if cfg.Addr == "" {
		cfg.Addr = ":8080"
	}
	if cfg.Storage == "" {
		cfg.Storage = "memory"
	}
	if cfg.Storage != "memory" && cfg.Storage != "postgres" {
		return Config{}, fmt.Errorf("unknown STORAGE=%q (allowed: memory, postgres)", cfg.Storage)
	}

	if cfg.Storage == "postgres" && cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required when STORAGE=postgres")
	}

	return cfg, nil
}