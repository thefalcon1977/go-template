package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/thefalcon1977/go-template/configs"
	"github.com/thefalcon1977/go-template/pkg/database"
	"github.com/thefalcon1977/go-template/pkg/logger"
)

func main() {
	cfg, err := configs.Load()
	if err != nil {
		log.Fatalf("config error: %s", err)
	}

	l, err := logger.NewNamed(cfg.Logger.Level, cfg.Logger.Format, cfg.Logger.Dir, "core")
	if err != nil {
		log.Fatalf("logger error: %s", err)
	}
	defer l.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.NewPool(ctx, cfg.Database)
	if err != nil {
		l.Fatal(err)
	}
	defer pool.Close()

	l.Info(
		"app started env=%s addr=%s:%s db_ok=true",
		cfg.Environment,
		cfg.Server.Host,
		cfg.Server.Port,
	)

	<-ctx.Done()
	l.Info("app shutting down")
}
