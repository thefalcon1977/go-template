// Package httpserver implements HTTP server.
package httpserver

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/sync/errgroup"

	"github.com/thefalcon1977/go-template/pkg/logger"
)

const (
	defaultAddr              = ":80"
	defaultReadTimeout       = 5 * time.Second
	defaultWriteTimeout      = 5 * time.Second
	defaultReadHeaderTimeout = 5 * time.Second
	defaultIdleTimeout       = 60 * time.Second
	defaultShutdownTimeout   = 3 * time.Second
)

// Server -.
type Server struct {
	eg   *errgroup.Group
	http *http.Server

	App    *gin.Engine
	notify chan error

	address           string
	prefork           bool
	readTimeout       time.Duration
	writeTimeout      time.Duration
	readHeaderTimeout time.Duration
	idleTimeout       time.Duration
	shutdownTimeout   time.Duration
	baseCtx           context.Context

	logger logger.Interface
}

// New -.
func New(l logger.Interface, opts ...Option) *Server {
	s := &Server{
		App:               gin.New(),
		notify:            make(chan error, 1),
		address:           defaultAddr,
		readTimeout:       defaultReadTimeout,
		writeTimeout:      defaultWriteTimeout,
		readHeaderTimeout: defaultReadHeaderTimeout,
		idleTimeout:       defaultIdleTimeout,
		shutdownTimeout:   defaultShutdownTimeout,
		logger:            l,
	}

	for _, opt := range opts {
		opt(s)
	}

	if s.App == nil {
		s.App = gin.New()
	}

	return s
}

// Start -.
func (s *Server) Start() {
	group, _ := errgroup.WithContext(context.Background())
	group.SetLimit(1)
	s.eg = group

	base := s.baseCtx
	if base == nil {
		base = context.Background()
	}

	s.http = &http.Server{
		Addr:              s.address,
		Handler:           s.App,
		ReadHeaderTimeout: s.readHeaderTimeout,
		ReadTimeout:       s.readTimeout,
		WriteTimeout:      s.writeTimeout,
		IdleTimeout:       s.idleTimeout,
		BaseContext: func(net.Listener) context.Context {
			return base
		},
	}

	if s.prefork {
		s.logger.Warn("http server prefork is not supported")
	}

	s.eg.Go(func() error {
		err := s.http.ListenAndServe()
		if err == nil || errors.Is(err, http.ErrServerClosed) {
			return nil
		}

		s.notify <- err
		return err
	})

	s.logger.Info("http server listening addr=%s", s.address)
}

// Notify -.
func (s *Server) Notify() <-chan error {
	return s.notify
}

// Shutdown -.
func (s *Server) Shutdown() error {
	var shutdownErrors []error

	if s.http != nil {
		ctx, cancel := context.WithTimeout(context.Background(), s.shutdownTimeout)
		defer cancel()

		err := s.http.Shutdown(ctx)
		if err != nil && !errors.Is(err, http.ErrServerClosed) && !errors.Is(err, context.Canceled) {
			s.logger.Error("http server shutdown: %v", err)
			shutdownErrors = append(shutdownErrors, err)
		}
	}

	if s.eg != nil {
		err := s.eg.Wait()
		if err != nil && !errors.Is(err, context.Canceled) {
			s.logger.Error("http server wait: %v", err)
			shutdownErrors = append(shutdownErrors, err)
		}
	}

	s.logger.Info("http server stopped")

	return errors.Join(shutdownErrors...)
}
