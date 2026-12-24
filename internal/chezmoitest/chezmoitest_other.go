//go:build !unix && !windows

package chezmoitest

var (
	// umaskStr is the umask used in tests represented as a string so it can be
	// set with the
	//   -ldflags="-X chezmoi.io/chezmoi/v2/internal/chezmoitest.umaskStr=..."
	// option to go build and go test.
	umaskStr = "0"

	// Umask is the umask used in tests.
	//
	// On platforms other than UNIX and Windows, Umask is zero and is not
	// applied to the process.
	Umask = mustParseFileMode(umaskStr)
)
