package config

import "testing"

func resetEnv(testing *testing.T) {
	testing.Helper()
	testing.Setenv("ADDR", "")
	testing.Setenv("STORAGE", "")
	testing.Setenv("DATABASE_URL", "")
}

func TestLoad_Def(testing *testing.T) {
	resetEnv(testing)

	cfgStore, err := LoadConfig()
	if err != nil {
		testing.Fatal("Load() get error:", err)
	}
	if cfgStore.Addr != ":8080" {
		testing.Fatal("incorrect ADDR:", cfgStore.Addr)
	}
	if cfgStore.Storage != "memory" {
		testing.Fatal("incorrect Storage:", cfgStore.Storage)
	}
}

func TestLoad_Trims(testing *testing.T) {
	resetEnv(testing)

	testing.Setenv("ADDR", "  :9090  ")
	testing.Setenv("STORAGE", "  postgres  ")
	testing.Setenv("DATABASE_URL", "  postgres://u:p@h:5432/db?sslmode=disable  ")

	cfgStore, err := LoadConfig()
	if err != nil {
		testing.Fatal("Load() get error:", err)
	}
	if cfgStore.Addr != ":9090" {
		testing.Fatal("incorrect ADDR:", cfgStore.Addr)
	}
	if cfgStore.Storage != "postgres" {
		testing.Fatal("incorrect Storage:", cfgStore.Storage)
	}
	if cfgStore.DatabaseURL != "postgres://u:p@h:5432/db?sslmode=disable" {
		testing.Fatal("incorrect DATABASE_URL:", cfgStore.DatabaseURL)
	}
}

func TestLoad_InvalidStorage(testing *testing.T) {
	resetEnv(testing)

	testing.Setenv("STORAGE", "redis")
	_, err := LoadConfig()
	if err == nil {
		testing.Fatal("expected error")
	}
}

func TestLoad_PostgresRequiresDB_URL(testing *testing.T) {
	resetEnv(testing)

	testing.Setenv("STORAGE", "postgres")
	testing.Setenv("DATABASE_URL", "")
	_, err := LoadConfig()
	if err == nil {
		testing.Fatal("expected error")
	}
}
