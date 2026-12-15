package app

import (
	"context"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/thefalcon1977/go-template/pkg/logger"
)

func testLogger(t *testing.T) *logger.Logger {
	t.Helper()

	dir := t.TempDir()
	t.Setenv("DB_URL", "postgres://postgres:password@localhost:5432/go-template")
	t.Setenv("DB_MAX_CONNS", "20")
	t.Setenv("DB_MIN_CONNS", "2")
	t.Setenv("LOG_LEVEL", "error")
	t.Setenv("LOG_FORMAT", "json")
	t.Setenv("LOG_DIR", dir)

	l, err := logger.New("error", "json", dir, "app-test")
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, l.Close())
	})

	return l
}

func freeAddr(t *testing.T) string {
	t.Helper()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := ln.Addr().String()
	require.NoError(t, ln.Close())

	return addr
}

func TestRun_RequiresContextAndConfig(t *testing.T) {
	require.Error(t, Run(nil, nil))
	require.Error(t, Run(context.Background(), nil))
}

func TestServe_ListenError(t *testing.T) {
	l := testLogger(t)
	srv := &http.Server{
		Addr:              "127.0.0.1:99999",
		Handler:           http.NewServeMux(),
		ReadHeaderTimeout: time.Second,
	}

	err := serve(context.Background(), srv, l)
	require.Error(t, err)
	require.ErrorContains(t, err, "listen")
}

func TestServe_ShutsDownWhenContextCanceled(t *testing.T) {
	l := testLogger(t)
	srv := &http.Server{
		Addr: freeAddr(t),
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		}),
		ReadHeaderTimeout: time.Second,
	}

	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- serve(ctx, srv, l)
	}()

	require.Eventually(t, func() bool {
		resp, err := http.Get("http://" + srv.Addr)
		if err != nil {
			return false
		}
		defer resp.Body.Close()
		return resp.StatusCode == http.StatusNoContent
	}, 2*time.Second, 10*time.Millisecond)

	cancel()

	select {
	case err := <-errCh:
		require.NoError(t, err)
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for shutdown")
	}
}
