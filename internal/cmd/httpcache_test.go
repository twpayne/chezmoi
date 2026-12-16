package cmd

import (
	"net/url"
	"testing"

	"github.com/alecthomas/assert/v2"
)

func TestHTTPCacheBaseDir(t *testing.T) {
	for _, tc := range []struct {
		name     string
		baseDir  string
		expected string
	}{
		{
			name:     "unix",
			baseDir:  "/home/user/.cache/chezmoi",
			expected: "/home/user/.cache/chezmoi",
		},
		{
			name:     "windows_drive",
			baseDir:  "C:/Users/user/.cache/chezmoi",
			expected: "C:/Users/user/.cache/chezmoi",
		},
		{
			name:     "windows_unc",
			baseDir:  "//server/share/.cache/chezmoi",
			expected: "//server/share/.cache/chezmoi",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u, err := url.Parse(httpCacheScheme + "://" + tc.baseDir)
			assert.NoError(t, err)
			assert.Equal(t, tc.expected, httpCacheBaseDir(u))
		})
	}
}
