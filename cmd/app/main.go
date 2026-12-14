package main

import (
	"github.com/thefalcon1977/go-template/configs"
	"github.com/thefalcon1977/go-template/pkg/logger"
)

func main() {
	cfg, err := configs.Load()

	logger := logger.New(cfg.Logger.Level)

	if err != nil {
		logger.Error(err)
	}

	logger.Info(
		"config loaded env=%s addr=%s:%s",
		cfg.Environment,
		cfg.Server.Host,
		cfg.Server.Port,
	)
}
