// Package chezmoilog contains support for chezmoi logging.
package chezmoilog

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"time"
	"unicode/utf8"
)

const few = 64

// An OSExecCmdLogValuer wraps an [*os/exec.Cmd] and adds [log/slog.LogValuer]
// functionality.
type OSExecCmdLogValuer struct {
	*exec.Cmd
}

// An OSProcessStateLogValuer wraps an [*os.ProcessState] and adds
// [log/slog.LogValuer] functionality.
type OSProcessStateLogValuer struct {
	*os.ProcessState
}

// LogValue implements [log/slog.LogValuer.LogValue].
func (cmd OSExecCmdLogValuer) LogValue() slog.Value {
	var attrs []slog.Attr
	if cmd.Path != "" {
		attrs = append(attrs, slog.String("path", cmd.Path))
	}
	if len(cmd.Args) != 0 {
		attrs = append(attrs, slog.Any("args", cmd.Args))
	}
	if cmd.Dir != "" {
		attrs = append(attrs, slog.String("dir", cmd.Dir))
	}
	return slog.GroupValue(attrs...)
}

// LogValue implements [log/slog.LogValuer.LogValue].
func (p OSProcessStateLogValuer) LogValue() slog.Value {
	var attrs []slog.Attr
	if p.ProcessState != nil {
		if p.Exited() {
			if !p.Success() {
				attrs = append(attrs, slog.Int("exitCode", p.ExitCode()))
			}
		} else {
			attrs = append(attrs, slog.Int("pid", p.Pid()))
		}
		if userTime := p.UserTime(); userTime != 0 {
			attrs = append(attrs, slog.Duration("userTime", userTime))
		}
		if systemTime := p.SystemTime(); systemTime != 0 {
			attrs = append(attrs, slog.Duration("systemTime", systemTime))
		}
	}
	return slog.GroupValue(attrs...)
}

// AppendExitErrorAttrs appends attributes describing err to attrs, if err is
// an [*os/exec.ExitError]: the exit code or pid, the user and system time,
// and the first few bytes of any captured stderr. Otherwise, it returns attrs
// unchanged; the error itself is logged by [InfoOrError].
func AppendExitErrorAttrs(attrs []slog.Attr, err error) []slog.Attr {
	exitError, ok := errors.AsType[*exec.ExitError](err)
	if !ok {
		return attrs
	}

	if exitError.ProcessState != nil {
		if exitError.Exited() {
			attrs = append(attrs, slog.Int("exitCode", exitError.ExitCode()))
		} else {
			attrs = append(attrs, slog.Int("pid", exitError.Pid()))
		}
		if userTime := exitError.UserTime(); userTime != 0 {
			attrs = append(attrs, slog.Duration("userTime", userTime))
		}
		if systemTime := exitError.SystemTime(); systemTime != 0 {
			attrs = append(attrs, slog.Duration("systemTime", systemTime))
		}
	}
	if len(exitError.Stderr) != 0 {
		attrs = append(attrs, FirstFewBytes("stderr", exitError.Stderr))
	}

	return attrs
}

// Bytes returns an [slog.Attr] with the value data.
func Bytes(key string, data []byte) slog.Attr {
	return slog.String(key, string(data))
}

// FirstFewBytes returns an [slog.Attr] with the value of the first few bytes of
// data.
func FirstFewBytes(key string, data []byte) slog.Attr {
	return slog.String(key, string(firstFewBytesHelper(data)))
}

// LogHTTPRequest calls client.Do, logs the result to logger, and returns the
// result. Any password in the URL is redacted.
func LogHTTPRequest(ctx context.Context, logger *slog.Logger, client *http.Client, req *http.Request) (*http.Response, error) {
	start := time.Now()
	resp, err := client.Do(req)
	attrs := []slog.Attr{
		slog.Duration("duration", time.Since(start)),
		slog.String("method", req.Method),
		slog.String("url", req.URL.Redacted()),
	}
	if resp != nil {
		attrs = append(attrs,
			slog.Int("statusCode", resp.StatusCode),
			slog.String("status", resp.Status),
			slog.Int("contentLength", int(resp.ContentLength)),
		)
	}
	InfoOrErrorContext(ctx, logger, "HTTPRequest", err, attrs...)
	return resp, err
}

// LogCmdCombinedOutput calls cmd.CombinedOutput, logs the result, and returns
// the result.
func LogCmdCombinedOutput(logger *slog.Logger, cmd *exec.Cmd) ([]byte, error) {
	start := time.Now()
	combinedOutput, err := cmd.CombinedOutput()
	attrs := []slog.Attr{
		slog.Any("cmd", OSExecCmdLogValuer{Cmd: cmd}),
		slog.Duration("duration", time.Since(start)),
		slog.Int("size", len(combinedOutput)),
		FirstFewBytes("combinedOutput", combinedOutput),
	}
	attrs = AppendExitErrorAttrs(attrs, err)
	InfoOrErrorContext(context.Background(), logger, "Output", err, attrs...)
	return combinedOutput, err
}

// LogCmdOutput calls cmd.Output, logs the result, and returns the result.
func LogCmdOutput(logger *slog.Logger, cmd *exec.Cmd) ([]byte, error) {
	start := time.Now()
	output, err := cmd.Output()
	attrs := []slog.Attr{
		slog.Any("cmd", OSExecCmdLogValuer{Cmd: cmd}),
		slog.Duration("duration", time.Since(start)),
		slog.Int("size", len(output)),
		FirstFewBytes("output", output),
	}
	attrs = AppendExitErrorAttrs(attrs, err)
	InfoOrErrorContext(context.Background(), logger, "Output", err, attrs...)
	return output, err
}

// LogCmdRun calls cmd.Run, logs the result, and returns the result.
func LogCmdRun(logger *slog.Logger, cmd *exec.Cmd) error {
	start := time.Now()
	err := cmd.Run()
	attrs := []slog.Attr{
		slog.Any("cmd", OSExecCmdLogValuer{Cmd: cmd}),
		slog.Duration("duration", time.Since(start)),
	}
	attrs = AppendExitErrorAttrs(attrs, err)
	InfoOrErrorContext(context.Background(), logger, "Run", err, attrs...)
	return err
}

// LogCmdStart calls cmd.Start, logs the result, and returns the result.
func LogCmdStart(logger *slog.Logger, cmd *exec.Cmd) error {
	start := time.Now()
	err := cmd.Start()
	attrs := []slog.Attr{
		slog.Any("cmd", OSExecCmdLogValuer{Cmd: cmd}),
		slog.Time("start", start),
	}
	attrs = AppendExitErrorAttrs(attrs, err)
	InfoOrErrorContext(context.Background(), logger, "Start", err, attrs...)
	return err
}

// LogCmdWait calls cmd.Wait, logs the result, and returns the result.
func LogCmdWait(logger *slog.Logger, cmd *exec.Cmd) error {
	err := cmd.Wait()
	end := time.Now()
	attrs := []slog.Attr{
		slog.Any("cmd", OSExecCmdLogValuer{Cmd: cmd}),
		slog.Time("end", end),
	}
	attrs = AppendExitErrorAttrs(attrs, err)
	InfoOrError(logger, "Wait", err, attrs...)
	return err
}

// InfoOrError logs msg and attrs to logger at info level if err is nil,
// otherwise at error level with err. If logger is nil then nothing is logged.
func InfoOrError(logger *slog.Logger, msg string, err error, attrs ...slog.Attr) {
	InfoOrErrorContext(context.Background(), logger, msg, err, attrs...)
}

// InfoOrErrorContext is like [InfoOrError] but takes a context.
func InfoOrErrorContext(ctx context.Context, logger *slog.Logger, msg string, err error, attrs ...slog.Attr) {
	if logger == nil {
		return
	}
	args := make([]any, 0, len(attrs)+1)
	if err != nil {
		args = append(args, slog.Any("err", err))
	}
	for _, attr := range attrs {
		args = append(args, attr)
	}
	level := slog.LevelInfo
	if err != nil {
		level = slog.LevelError
	}
	logger.Log(ctx, level, msg, args...)
}

// Stringer returns an [slog.Attr] with value.
func Stringer(key string, value fmt.Stringer) slog.Attr {
	return slog.String(key, value.String())
}

// firstFewBytesHelper returns the first few bytes of data, followed by an
// ellipsis if data was truncated. It avoids splitting a UTF-8 encoded rune.
func firstFewBytesHelper(data []byte) []byte {
	if len(data) <= few {
		return data
	}
	n := few
	for i := 0; i < utf8.UTFMax-1 && n > 0 && !utf8.RuneStart(data[n]); i++ {
		n--
	}
	if !utf8.RuneStart(data[n]) {
		n = few // Not valid UTF-8, so cut at few bytes.
	}
	result := make([]byte, n, n+3)
	copy(result, data[:n])
	return append(result, '.', '.', '.')
}
