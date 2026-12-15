package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/thefalcon1977/go-template/configs"
	"github.com/thefalcon1977/go-template/internal/app"
)

func main() {
	cfg, err := configs.Load()
	if err != nil {
		log.Fatalf("config error: %s", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := app.Run(ctx, cfg); err != nil {
		log.Fatalf("app: %s", err)
	}
}
