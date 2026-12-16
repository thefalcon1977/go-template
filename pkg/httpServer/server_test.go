package httpserver

import (
	"io"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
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

	l, err := logger.New("error", "json", dir, "http-server-test")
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

func TestNew_AppliesOptions(t *testing.T) {
	gin.SetMode(gin.TestMode)

	engine := gin.New()
	s := New(
		testLogger(t),
		Port("9090"),
		Engine(engine),
		Prefork(true),
		ReadTimeout(time.Second),
		ReadHeaderTimeout(2*time.Second),
		WriteTimeout(3*time.Second),
		IdleTimeout(4*time.Second),
		ShutdownTimeout(5*time.Second),
	)

	require.Equal(t, ":9090", s.address)
	require.Same(t, engine, s.App)
	require.True(t, s.prefork)
	require.Equal(t, time.Second, s.readTimeout)
	require.Equal(t, 2*time.Second, s.readHeaderTimeout)
	require.Equal(t, 3*time.Second, s.writeTimeout)
	require.Equal(t, 4*time.Second, s.idleTimeout)
	require.Equal(t, 5*time.Second, s.shutdownTimeout)
}

func TestStart_NotifyOnListenError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	s := New(testLogger(t), Address("127.0.0.1:99999"))
	s.Start()

	select {
	case err := <-s.Notify():
		require.Error(t, err)
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for listen error")
	}
}

func TestShutdown_StopsServer(t *testing.T) {
	gin.SetMode(gin.TestMode)

	s := New(
		testLogger(t),
		Address(freeAddr(t)),
		ShutdownTimeout(time.Second),
		ReadHeaderTimeout(time.Second),
		ReadTimeout(time.Second),
		WriteTimeout(time.Second),
	)
	s.App.GET("/health", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})
	s.Start()

	require.Eventually(t, func() bool {
		resp, err := http.Get("http://" + s.address + "/health")
		if err != nil {
			return false
		}
		defer resp.Body.Close()
		_, _ = io.Copy(io.Discard, resp.Body)
		return resp.StatusCode == http.StatusNoContent
	}, 2*time.Second, 10*time.Millisecond)

	require.NoError(t, s.Shutdown())

	_, err := http.Get("http://" + s.address + "/health")
	require.Error(t, err)
}
