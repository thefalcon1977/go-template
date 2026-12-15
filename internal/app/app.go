package app

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/thefalcon1977/go-template/configs"
	"github.com/thefalcon1977/go-template/db/sqlc"
	"github.com/thefalcon1977/go-template/internal/controller/restapi"
	"github.com/thefalcon1977/go-template/internal/controller/restapi/account/auth/v1/handlers"
	"github.com/thefalcon1977/go-template/internal/repository/data_access_layer"
	"github.com/thefalcon1977/go-template/pkg/database"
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

	srv := &http.Server{
		Addr:              net.JoinHostPort(cfg.Server.Host, cfg.Server.Port),
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		BaseContext: func(net.Listener) context.Context {
			return ctx
		},
	}

	l.Info("app started env=%s addr=%s", cfg.Environment, srv.Addr)

	return serve(ctx, srv, l)
}

func serve(ctx context.Context, srv *http.Server, l *logger.Logger) error {
	ln, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", srv.Addr, err)
	}

	errCh := make(chan error, 1)
	go func() {
		serveErr := srv.Serve(ln)
		if serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			errCh <- serveErr
			return
		}
		errCh <- nil
	}()

	select {
	case err := <-errCh:
		if err != nil {
			return fmt.Errorf("serve http: %w", err)
		}
		return nil
	case <-ctx.Done():
	}

	l.Info("app shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown http server: %w", err)
	}

	if err := <-errCh; err != nil {
		return fmt.Errorf("serve http: %w", err)
	}

	return nil
}
