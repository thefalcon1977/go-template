package main

import (
	"log"

	"github.com/thefalcon1977/go-template/configs"
	"github.com/thefalcon1977/go-template/pkg/logger"
)

func main() {
	cfg, err := configs.Load()
	if err != nil {
		log.Fatalf("config error: %s", err)
	}

	l := logger.New(cfg.Logger.Level, cfg.Logger.Format)
	l.Info(
		"config loaded env=%s addr=%s:%s log_level=%s log_format=%s",
		cfg.Environment,
		cfg.Server.Host,
		cfg.Server.Port,
		cfg.Logger.Level,
		cfg.Logger.Format,
	)
}
