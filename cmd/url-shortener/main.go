package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"url-Shortener/app"
	"url-Shortener/config"
)

func main() {
	appCfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("config error: ", err)
	}

	appCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := app.RunApp(appCtx, appCfg); err != nil {
		log.Fatal("fatal: ", err)
	}
}
