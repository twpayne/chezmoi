// Package chezmoitest contains test helper functions for chezmoi.
package chezmoitest

import (
	"fmt"
	"io/fs"
	"log/slog"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"filippo.io/age"
	"github.com/alecthomas/assert/v2"
	"github.com/google/renameio/v2/maybe"
	"github.com/twpayne/go-vfs/v5"
	"github.com/twpayne/go-vfs/v5/vfst"

	"chezmoi.io/chezmoi/v2/internal/chezmoilog"
)

// AgeGenerateKey generates an identity in identityFile and returns the
// recipient.
func AgeGenerateKey(identityFile string) (*age.HybridRecipient, error) {
	identity, err := age.GenerateHybridIdentity()
	if err != nil {
		return nil, err
	}
	if err := maybe.WriteFile(identityFile, []byte(identity.String()), 0o600); err != nil {
		return nil, err
	}
	return identity.Recipient(), nil
}

// GPGGenerateKey generates a GPG key in homeDir using command and returns the
// key and the passphrase.
func GPGGenerateKey(command, homeDir string) (key, passphrase string, err error) {
	key = "chezmoi-test-gpg-key"
	passphrase = "chezmoi-test-gpg-passphrase"
	cmd := exec.Command(
		command,
		"--batch",
		"--homedir", homeDir,
		"--no-tty",
		"--passphrase", passphrase,
		"--pinentry-mode", "loopback",
		"--quick-generate-key", key,
	)
	if output, err := chezmoilog.LogCmdCombinedOutput(slog.Default(), cmd); err != nil {
		return "", "", fmt.Errorf("%s: %w\n%s", command, err, output)
	}
	return key, passphrase, nil
}

// HomeDir returns the home directory.
func HomeDir() string {
	switch runtime.GOOS {
	case "windows":
		return "C:/home/user"
	default:
		return "/home/user"
	}
}

// JoinLines joins lines with newlines.
func JoinLines(lines ...string) string {
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n") + "\n"
}

// SkipUnlessGOOS skips tb if name ends with "_windows" and the tests are not
// running on Windows, or if name ends with "_unix" and the tests are running
// on Windows. Other names are not skipped.
func SkipUnlessGOOS(tb testing.TB, name string) {
	tb.Helper()
	switch {
	case strings.HasSuffix(name, "_windows") && runtime.GOOS != "windows":
		tb.Skip("skipping Windows test on UNIX")
	case strings.HasSuffix(name, "_unix") && runtime.GOOS == "windows":
		tb.Skip("skipping UNIX test on Windows")
	}
}

// WithTestFS calls f with a test filesystem populated with root.
func WithTestFS(tb testing.TB, root any, f func(vfs.FS)) {
	tb.Helper()
	fileSystem, cleanup, err := vfst.NewTestFS(root, vfst.BuilderUmask(Umask))
	assert.NoError(tb, err)
	tb.Cleanup(cleanup)
	f(fileSystem)
}

// mustParseFileMode parses s as a [fs.FileMode] and panics on any error.
func mustParseFileMode(s string) fs.FileMode {
	u, err := strconv.ParseUint(s, 0, 32)
	if err != nil {
		panic(err)
	}
	return fs.FileMode(uint32(u))
}
