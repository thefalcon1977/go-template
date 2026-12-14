package main

import (
	"log"

	"github.com/thefalcon1977/go-template/configs"

)

func main() {
	// Configuration
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatalf("Config error: %s", err)
	}

	// Run
	app.Run(cfg)
}