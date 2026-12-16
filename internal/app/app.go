package app

import (
	"context"
	"fmt"
	"net"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/thefalcon1977/go-template/configs"
	"github.com/thefalcon1977/go-template/db/sqlc"
	"github.com/thefalcon1977/go-template/internal/controller/restapi"
	"github.com/thefalcon1977/go-template/internal/controller/restapi/account/auth/v1/handlers"
	"github.com/thefalcon1977/go-template/internal/repository/data_access_layer"
	"github.com/thefalcon1977/go-template/pkg/database"
	httpserver "github.com/thefalcon1977/go-template/pkg/httpServer"
	"github.com/thefalcon1977/go-template/pkg/logger"
)

const shutdownTimeout = 10 * time.Second

// Run wires application dependencies, serves HTTP, and returns when ctx is canceled.
func Run(ctx context.Context, cfg *configs.Config) error {
	if ctx == nil {
		return fmt.Errorf("context is required")
	}
	if cfg == nil {
		return fmt.Errorf("config is required")
	}

	l, err := logger.New(cfg.Logger.Level, cfg.Logger.Format, cfg.Logger.Dir, "core")
	if err != nil {
		return fmt.Errorf("create logger: %w", err)
	}
	defer l.Close()

	if err := run(ctx, cfg, l); err != nil {
		return err
	}

	return nil
}

func run(ctx context.Context, cfg *configs.Config, l *logger.Logger) error {
	pool, err := database.NewPool(ctx, cfg.Database)
	if err != nil {
		return fmt.Errorf("create database pool: %w", err)
	}
	defer pool.Close()

	if cfg.Environment == "production" || cfg.Environment == "staging" {
		gin.SetMode(gin.ReleaseMode)
	}

	queries := sqlc.New(pool)
	users := dataaccesslayer.NewUserRepository(queries)
	router := restapi.NewRouter(handlers.NewUserHandler(users))

	addr := net.JoinHostPort(cfg.Server.Host, cfg.Server.Port)
	srv := httpserver.New(
		l,
		httpserver.Engine(router),
		httpserver.Address(addr),
		httpserver.BaseContext(ctx),
		httpserver.ReadHeaderTimeout(5*time.Second),
		httpserver.ReadTimeout(15*time.Second),
		httpserver.WriteTimeout(15*time.Second),
		httpserver.IdleTimeout(60*time.Second),
		httpserver.ShutdownTimeout(shutdownTimeout),
	)

	srv.Start()
	l.Info("app started env=%s addr=%s", cfg.Environment, addr)

	select {
	case err := <-srv.Notify():
		if err != nil {
			return fmt.Errorf("serve http: %w", err)
		}
		return nil
	case <-ctx.Done():
	}

	l.Info("app shutting down")

	if err := srv.Shutdown(); err != nil {
		return fmt.Errorf("shutdown http server: %w", err)
	}

	return nil
}
