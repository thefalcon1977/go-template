package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/thefalcon1977/go-template/configs"
	"github.com/thefalcon1977/go-template/db/sqlc"
	datagenerator "github.com/thefalcon1977/go-template/internal/repository/data_generator"
	"github.com/thefalcon1977/go-template/pkg/database"
)

func main() {
	limit := flag.Int("limit", 0, "number of users to generate")
	flag.Parse()

	if *limit <= 0 {
		fmt.Fprintln(os.Stderr, "usage: generate -limit=N")
		os.Exit(2)
	}

	cfg, err := configs.Load()
	if err != nil {
		log.Fatalf("config error: %s", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.NewPool(ctx, cfg.Database)
	if err != nil {
		log.Fatalf("database: %s", err)
	}
	defer pool.Close()

	created, err := datagenerator.GenerateUsers(ctx, sqlc.New(pool), *limit)
	if err != nil {
		log.Fatalf("generate users: created=%d err=%s", created, err)
	}

	log.Printf("generated %d users (password=%q)", created, datagenerator.DefaultPassword())
}
