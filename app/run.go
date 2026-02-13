package app

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"url-Shortener/config"
	"url-Shortener/internal/http"
	"url-Shortener/internal/service"
	"url-Shortener/internal/storage"
	"url-Shortener/internal/storage/memory"
	"url-Shortener/internal/storage/postgres"
)

func RunApp(ctx context.Context, cfgStore config.Config) error {
	var store storage.Store

	if cfgStore.Storage == "postgres" {
		pg, err := postgres.NewPostgresStorege(ctx, cfgStore.DatabaseURL)
		if err != nil {
			return err
		}
		store = pg
	} else {
		store = memory.NewMemoryStorage()
	}
	defer func() { _ = store.Close() }()

	svcStore := service.NewService(store)
	handler := httpapi.NewHandler(svcStore)

	httpServer := &http.Server{
		Addr:    cfgStore.Addr,
		Handler: handler,
	}

	listenNet, err := net.Listen("tcp", cfgStore.Addr)
	if err != nil {
		return err
	}
	log.Printf("listening on %s (storage=%s)", cfgStore.Addr, cfgStore.Storage)

	errCh := make(chan error, 1)
	go func() {
		errCh <- httpServer.Serve(listenNet)
	}()

	select {
	case <-ctx.Done():
		_ = httpServer.Close()
		return nil
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}
