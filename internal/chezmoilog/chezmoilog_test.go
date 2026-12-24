package chezmoilog

import (
	"bytes"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os/exec"
	"runtime"
	"strings"
	"testing"

	"github.com/alecthomas/assert/v2"
)

func TestOSExecCmdLogValuer(t *testing.T) {
	cmd := exec.Command("echo", "hello")
	cmd.Dir = "/tmp"
	cmd.Env = []string{"SECRET_TOKEN=hunter2"}

	var _ slog.LogValuer = OSExecCmdLogValuer{}

	logger, buffer := newTestLogger()
	logger.Info("msg", slog.Any("cmd", OSExecCmdLogValuer{Cmd: cmd}))
	output := buffer.String()
	if runtime.GOOS != "windows" {
		// On Windows, backslashes in paths cause lots of escape characters.
		assert.Contains(t, output, "cmd.path="+cmd.Path)
	}
	assert.Contains(t, output, `cmd.args="[echo hello]"`)
	assert.Contains(t, output, "cmd.dir=/tmp")
	assert.NotContains(t, output, "SECRET_TOKEN")
	assert.NotContains(t, output, "hunter2")
}

func TestLogCmdOutputSuccess(t *testing.T) {
	skipIfNoSh(t)
	logger, buffer := newTestLogger()
	output, err := LogCmdOutput(logger, exec.Command("sh", "-c", "echo hello"))
	assert.NoError(t, err)
	assert.Equal(t, "hello\n", string(output))
	logOutput := buffer.String()
	assert.Contains(t, logOutput, "level=INFO")
	assert.Contains(t, logOutput, `output="hello\n"`)
	assert.NotContains(t, logOutput, "err=")
}

func TestLogCmdOutputExitError(t *testing.T) {
	skipIfNoSh(t)
	logger, buffer := newTestLogger()
	_, err := LogCmdOutput(logger, exec.Command("sh", "-c", "echo oops >&2; exit 3"))
	assert.Error(t, err)
	logOutput := buffer.String()
	assert.Contains(t, logOutput, "level=ERROR")
	assert.Contains(t, logOutput, "exitCode=3")
	assert.Contains(t, logOutput, `stderr="oops\n"`)
	assert.Equal(t, 1, strings.Count(logOutput, " err="))
}

func TestLogCmdRunNotFound(t *testing.T) {
	logger, buffer := newTestLogger()
	err := LogCmdRun(logger, exec.Command("/nonexistent/command"))
	assert.Error(t, err)
	logOutput := buffer.String()
	assert.Contains(t, logOutput, "level=ERROR")
	assert.Equal(t, 1, strings.Count(logOutput, " err="))
}

func TestAppendExitErrorAttrs(t *testing.T) {
	attrs := []slog.Attr{slog.String("key", "value")}
	assert.Equal(t, attrs, AppendExitErrorAttrs(attrs, nil))
	assert.Equal(t, attrs, AppendExitErrorAttrs(attrs, errors.New("error")))
}

func TestLogHTTPRequestRedactsPassword(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer server.Close()
	serverURL, err := url.Parse(server.URL)
	assert.NoError(t, err)
	serverURL.User = url.UserPassword("user", "s3cret")
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, serverURL.String(), http.NoBody)
	assert.NoError(t, err)

	logger, buffer := newTestLogger()
	resp, err := LogHTTPRequest(t.Context(), logger, server.Client(), req)
	assert.NoError(t, err)
	assert.NoError(t, resp.Body.Close())
	logOutput := buffer.String()
	assert.Contains(t, logOutput, "statusCode=200")
	assert.Contains(t, logOutput, "user:xxxxx@")
	assert.NotContains(t, logOutput, "s3cret")
}

func TestInfoOrError(t *testing.T) {
	assert.NotPanics(t, func() {
		InfoOrError(nil, "msg", errors.New("error"))
	})

	logger, buffer := newTestLogger()
	InfoOrError(logger, "msg", nil, slog.String("key", "value"))
	assert.Equal(t, "level=INFO msg=msg key=value\n", buffer.String())

	buffer.Reset()
	InfoOrError(logger, "msg", errors.New("error"), slog.String("key", "value"))
	assert.Equal(t, "level=ERROR msg=msg err=error key=value\n", buffer.String())
}

func TestFirstFewBytesHelper(t *testing.T) {
	for _, tc := range []struct {
		name     string
		data     []byte
		expected []byte
	}{
		{
			name:     "short",
			data:     []byte("hello"),
			expected: []byte("hello"),
		},
		{
			name:     "exactly_few",
			data:     bytes.Repeat([]byte("a"), few),
			expected: bytes.Repeat([]byte("a"), few),
		},
		{
			name:     "long",
			data:     bytes.Repeat([]byte("a"), few+1),
			expected: append(bytes.Repeat([]byte("a"), few), "..."...),
		},
		{
			name:     "multibyte_rune_at_boundary",
			data:     append(bytes.Repeat([]byte("a"), few-1), "éé"...),
			expected: append(bytes.Repeat([]byte("a"), few-1), "..."...),
		},
		{
			name:     "invalid_utf8",
			data:     bytes.Repeat([]byte{0x80}, few+1),
			expected: append(bytes.Repeat([]byte{0x80}, few), "..."...),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			original := bytes.Clone(tc.data)
			actual := firstFewBytesHelper(tc.data)
			assert.Equal(t, tc.expected, actual)
			assert.Equal(t, original, tc.data)
		})
	}
}

// newTestLogger returns a logger that writes text records, without timestamps,
// to the returned buffer.
func newTestLogger() (*slog.Logger, *bytes.Buffer) {
	buffer := &bytes.Buffer{}
	handler := slog.NewTextHandler(buffer, &slog.HandlerOptions{
		ReplaceAttr: func(groups []string, attr slog.Attr) slog.Attr {
			if len(groups) == 0 && attr.Key == slog.TimeKey {
				return slog.Attr{}
			}
			return attr
		},
	})
	return slog.New(handler), buffer
}

func skipIfNoSh(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh not found in $PATH")
	}
}
