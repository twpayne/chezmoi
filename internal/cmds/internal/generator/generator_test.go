package generator

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/alecthomas/assert/v2"
)

func TestSplitAndQuoteLines(t *testing.T) {
	for _, tc := range []struct {
		s        string
		expected string
	}{
		{s: "", expected: `""`},
		{s: "a", expected: `"a"`},
		{s: "a\n", expected: `"a\n"` + " +\n" + `""`},
		{s: "a\n\"b\"", expected: `"a\n"` + " +\n" + `"\"b\""`},
	} {
		assert.Equal(t, tc.expected, SplitAndQuoteLines(tc.s))
	}
}

func TestWriteOutput(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "output")
	for _, data := range []string{"new", "new", "changed"} {
		assert.NoError(t, WriteOutput(filename, []byte(data)))
		actual, err := os.ReadFile(filename)
		assert.NoError(t, err)
		assert.Equal(t, data, string(actual))
	}
}
