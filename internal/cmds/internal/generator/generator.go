// Package generator contains functions shared by the generate-* commands.
package generator

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"strconv"
	"strings"

	"github.com/google/renameio/v2/maybe"
)

// SplitAndQuoteLines returns s as a Go expression that concatenates one quoted
// string per line.
func SplitAndQuoteLines(s string) string {
	lines := strings.SplitAfter(s, "\n")
	quotedLines := make([]string, len(lines))
	for i, line := range lines {
		quotedLines[i] = strconv.Quote(line)
	}
	return strings.Join(quotedLines, " +\n")
}

// WriteOutput writes data to filename, or to stdout if filename is empty or
// "-". If filename already contains data then it is not modified.
func WriteOutput(filename string, data []byte) error {
	if filename == "" || filename == "-" {
		_, err := os.Stdout.Write(data)
		return err
	}

	switch existingData, err := os.ReadFile(filename); {
	case err != nil && !errors.Is(err, fs.ErrNotExist):
		return err
	case err == nil && bytes.Equal(existingData, data):
		return nil
	default:
		return maybe.WriteFile(filename, data, 0o644)
	}
}
