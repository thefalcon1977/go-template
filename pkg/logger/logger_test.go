package logger

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	errTest = errors.New("test error")
	ansi    = regexp.MustCompile(`\x1b\[[0-9;]*m`)
)

// New and newLogger set the process-wide zerolog level, so these tests stay sequential.

func setLoggerConfigEnv(t *testing.T, dir string) {
	t.Helper()

	t.Setenv("DB_URL", "postgres://postgres:password@localhost:5432/go-template")
	t.Setenv("DB_MAX_CONNS", "20")
	t.Setenv("DB_MIN_CONNS", "2")
	t.Setenv("LOG_LEVEL", "info")
	t.Setenv("LOG_FORMAT", "json")
	t.Setenv("LOG_DIR", dir)
}

func newBufferedLogger(level, format string) (*Logger, *bytes.Buffer) {
	buf := &bytes.Buffer{}
	return newLogger(level, format, buf, nil, "test"), buf
}

func decodeLogLines(t *testing.T, raw string) []map[string]any {
	t.Helper()

	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}

	var lines []map[string]any
	for line := range strings.SplitSeq(raw, "\n") {
		var entry map[string]any
		require.NoError(t, json.Unmarshal([]byte(line), &entry), "log line: %s", line)
		lines = append(lines, entry)
	}

	return lines
}

func TestNew_SetsGlobalLevel(t *testing.T) {
	cases := []struct {
		in   string
		want zerolog.Level
	}{
		{in: "debug", want: zerolog.DebugLevel},
		{in: "DEBUG", want: zerolog.DebugLevel},
		{in: "info", want: zerolog.InfoLevel},
		{in: "warn", want: zerolog.WarnLevel},
		{in: "WARN", want: zerolog.WarnLevel},
		{in: "error", want: zerolog.ErrorLevel},
		{in: "fatal", want: zerolog.InfoLevel},
		{in: "unknown", want: zerolog.InfoLevel},
		{in: "", want: zerolog.InfoLevel},
	}

	for _, tc := range cases {
		t.Run(tc.in, func(t *testing.T) {
			dir := t.TempDir()
			setLoggerConfigEnv(t, dir)

			l, err := New(tc.in, "json", dir, "core")
			require.NoError(t, err)
			t.Cleanup(func() {
				require.NoError(t, l.Close())
			})

			assert.Equal(t, tc.want, zerolog.GlobalLevel())
		})
	}
}

func TestNew_RequiresName(t *testing.T) {
	setLoggerConfigEnv(t, t.TempDir())

	for _, name := range []string{"", " ", "\t"} {
		l, err := New("info", "json", t.TempDir(), name)
		require.Error(t, err)
		assert.Nil(t, l)
		assert.ErrorContains(t, err, "logger name is required")
	}
}

func TestNew_TrimsNameAndWritesComponentLog(t *testing.T) {
	dir := t.TempDir()
	setLoggerConfigEnv(t, dir)

	l, err := New("info", "json", dir, "  core  ")
	require.NoError(t, err)

	l.Info("named file log")
	require.NoError(t, l.Close())
	require.NoError(t, l.Close())

	path := filepath.Join(dir, "core", "core.log")
	data, err := os.ReadFile(path)
	require.NoError(t, err)

	lines := decodeLogLines(t, string(data))
	require.Len(t, lines, 1)
	assert.Equal(t, "info", lines[0]["level"])
	assert.Equal(t, "named file log", lines[0]["message"])
	assert.Equal(t, "core", lines[0]["component"])
	assert.NotEmpty(t, lines[0]["time"])
	assert.NotEmpty(t, lines[0]["caller"])
}

func TestNew_FallsBackToConfig(t *testing.T) {
	dir := t.TempDir()
	setLoggerConfigEnv(t, dir)
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("LOG_FORMAT", "json")

	l, err := New("", "", "", "fallback")
	require.NoError(t, err)

	l.Debug("from-config")
	require.NoError(t, l.Close())

	data, err := os.ReadFile(filepath.Join(dir, "fallback", "fallback.log"))
	require.NoError(t, err)

	lines := decodeLogLines(t, string(data))
	require.Len(t, lines, 1)
	assert.Equal(t, "debug", lines[0]["level"])
	assert.Equal(t, "from-config", lines[0]["message"])
	assert.Equal(t, "fallback", lines[0]["component"])
	assert.Equal(t, zerolog.DebugLevel, zerolog.GlobalLevel())
}

func TestNew_ExplicitValuesOverrideConfig(t *testing.T) {
	dir := t.TempDir()
	setLoggerConfigEnv(t, dir)
	t.Setenv("LOG_LEVEL", "error")
	t.Setenv("LOG_FORMAT", "console")
	t.Setenv("LOG_DIR", t.TempDir())

	l, err := New("debug", "json", dir, "explicit")
	require.NoError(t, err)

	l.Debug("visible %s", "now")
	require.NoError(t, l.Close())

	data, err := os.ReadFile(filepath.Join(dir, "explicit", "explicit.log"))
	require.NoError(t, err)

	lines := decodeLogLines(t, string(data))
	require.Len(t, lines, 1)
	assert.Equal(t, "debug", lines[0]["level"])
	assert.Equal(t, "visible now", lines[0]["message"])
}

func TestNew_ConfigError(t *testing.T) {
	setLoggerConfigEnv(t, t.TempDir())
	t.Setenv("DB_MAX_CONNS", "nope")

	l, err := New("info", "json", t.TempDir(), "core")
	require.Error(t, err)
	assert.Nil(t, l)
	assert.ErrorContains(t, err, "config error")
}

func TestNew_CreateDirError(t *testing.T) {
	base := t.TempDir()
	setLoggerConfigEnv(t, base)

	blocker := filepath.Join(base, "blocked")
	require.NoError(t, os.WriteFile(blocker, []byte("x"), 0o644))

	l, err := New("info", "json", blocker, "core")
	require.Error(t, err)
	assert.Nil(t, l)
	assert.ErrorContains(t, err, "create log dir")
}

func TestNew_OpenFileError(t *testing.T) {
	dir := t.TempDir()
	setLoggerConfigEnv(t, dir)

	logFile := filepath.Join(dir, "core", "core.log")
	require.NoError(t, os.MkdirAll(logFile, 0o755))

	l, err := New("info", "json", dir, "core")
	require.Error(t, err)
	assert.Nil(t, l)
	assert.ErrorContains(t, err, "open log file")
}

func TestClose_NilLoggerAndNilFile(t *testing.T) {
	var l *Logger
	require.NoError(t, l.Close())

	l, _ = newBufferedLogger("info", "json")
	require.NoError(t, l.Close())
}

func TestInfoAndWarn_WithAndWithoutArgs(t *testing.T) {
	l, buf := newBufferedLogger("info", "json")

	l.Info("hello")
	l.Info("hello %s", "world")
	l.Warn("warn %d", 7)

	lines := decodeLogLines(t, buf.String())
	require.Len(t, lines, 3)

	assert.Equal(t, "info", lines[0]["level"])
	assert.Equal(t, "hello", lines[0]["message"])
	assert.Equal(t, "test", lines[0]["component"])
	assert.Equal(t, "hello world", lines[1]["message"])
	assert.Equal(t, "warn", lines[2]["level"])
	assert.Equal(t, "warn 7", lines[2]["message"])
}

func TestDebug_RespectsLevel(t *testing.T) {
	l, buf := newBufferedLogger("info", "json")
	l.Debug("dbg %d", 1)
	l.Debug(errTest)
	assert.Empty(t, buf.String())

	l, buf = newBufferedLogger("debug", "json")
	l.Debug("dbg %d", 2)
	l.Debug(errTest)

	lines := decodeLogLines(t, buf.String())
	require.Len(t, lines, 2)
	assert.Equal(t, "debug", lines[0]["level"])
	assert.Equal(t, "dbg 2", lines[0]["message"])
	assert.Equal(t, "debug", lines[1]["level"])
	assert.Equal(t, errTest.Error(), lines[1]["message"])
}

func TestError_LogsStringErrorAndUnknownType(t *testing.T) {
	l, buf := newBufferedLogger("info", "json")

	l.Error("boom")
	l.Error("boom %s", "now")
	l.Error(errTest)
	l.Error(12345)
	l.Debug("hidden")

	lines := decodeLogLines(t, buf.String())
	require.Len(t, lines, 4)
	assert.Equal(t, "error", lines[0]["level"])
	assert.Equal(t, "boom", lines[0]["message"])
	assert.Equal(t, "boom now", lines[1]["message"])
	assert.Equal(t, errTest.Error(), lines[2]["message"])
	assert.Equal(t, "error message 12345 has unknown type 12345", lines[3]["message"])
}

func TestLevelsFilterOutput(t *testing.T) {
	l, buf := newBufferedLogger("error", "json")
	l.Debug("debug-hidden")
	l.Info("info-hidden")
	l.Warn("warn-hidden")
	l.Error("error-visible")

	lines := decodeLogLines(t, buf.String())
	require.Len(t, lines, 1)
	assert.Equal(t, "error-visible", lines[0]["message"])

	l, buf = newBufferedLogger("warn", "json")
	l.Debug("debug-hidden")
	l.Info("info-hidden")
	l.Warn("warn-visible")
	l.Error("error-visible")

	lines = decodeLogLines(t, buf.String())
	require.Len(t, lines, 2)
	assert.Equal(t, "warn", lines[0]["level"])
	assert.Equal(t, "warn-visible", lines[0]["message"])
	assert.Equal(t, "error", lines[1]["level"])
	assert.Equal(t, "error-visible", lines[1]["message"])
}

func TestFormat_JSONAndConsole(t *testing.T) {
	for _, format := range []string{"json", "JSON", ""} {
		l, buf := newBufferedLogger("info", format)
		l.Info("hello")

		lines := decodeLogLines(t, buf.String())
		require.Len(t, lines, 1)
		assert.Equal(t, "hello", lines[0]["message"])
		assert.Equal(t, "test", lines[0]["component"])
	}

	for _, format := range []string{"text", "console", "TEXT", "Console"} {
		l, buf := newBufferedLogger("warn", format)
		l.Warn("careful")

		out := ansi.ReplaceAllString(buf.String(), "")
		assert.Contains(t, out, "WRN")
		assert.Contains(t, out, "careful")
		assert.Contains(t, out, "component=test")
		assert.False(t, json.Valid([]byte(strings.TrimSpace(out))))
	}
}

func TestNewLogger_OmitsEmptyComponent(t *testing.T) {
	buf := &bytes.Buffer{}
	l := newLogger("info", "json", buf, nil, "")
	l.Info("no-component")

	lines := decodeLogLines(t, buf.String())
	require.Len(t, lines, 1)
	assert.Equal(t, "no-component", lines[0]["message"])
	_, ok := lines[0]["component"]
	assert.False(t, ok)
}

func TestFatal_ExitsAndLogs(t *testing.T) {
	if os.Getenv("LOGGER_FATAL_SUBPROC") == "1" {
		l := newLogger("debug", "json", os.Stdout, nil, "fatal")
		l.Fatal("fatal now")
		return
	}

	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^"+t.Name()+"$") //nolint:gosec // re-exec this test to observe os.Exit
	cmd.Env = append(os.Environ(), "LOGGER_FATAL_SUBPROC=1")

	out, err := cmd.CombinedOutput()
	require.Error(t, err)

	var exitErr *exec.ExitError
	require.ErrorAs(t, err, &exitErr)
	assert.Equal(t, 1, exitErr.ExitCode())

	logs := decodeLogLines(t, string(out))
	require.NotEmpty(t, logs)

	last := logs[len(logs)-1]
	assert.Equal(t, "fatal", last["level"])
	assert.Equal(t, "fatal now", last["message"])
	assert.Equal(t, "fatal", last["component"])
}
