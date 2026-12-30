// lint-txtar lints txtar files.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/google/renameio/v2/maybe"
	"github.com/rogpeppe/go-internal/txtar"

	"chezmoi.io/chezmoi/v2/internal/chezmoierrors"
	set "chezmoi.io/chezmoi/v2/internal/chezmoiset"
)

var emptyFilenameRegexp = regexp.MustCompile(`(?m)^-- (?:[ \t]* )?--\r?$`)

// lintMarkers returns an error for each file marker in data with an empty
// filename. This must be checked before parsing because txtar.Parse either
// treats such markers as file content or panics.
func lintMarkers(archiveFilename string, data []byte) error {
	var errs []error //nolint:prealloc
	for _, loc := range emptyFilenameRegexp.FindAllIndex(data, -1) {
		line := 1 + bytes.Count(data[:loc[0]], []byte("\n"))
		errs = append(errs, fmt.Errorf("%s:%d: empty filename", archiveFilename, line))
	}
	return errors.Join(errs...)
}

func lintFilenames(archiveFilename string, archive *txtar.Archive) error {
	var errs []error
	filenames := set.Of[string]()
	for _, file := range archive.Files {
		if filenames.Contains(file.Name) {
			errs = append(errs, fmt.Errorf("%s: %s: duplicate filename", archiveFilename, file.Name))
		}
		filenames.Insert(file.Name)
	}
	return errors.Join(errs...)
}

func sortFilesFunc(file1, file2 txtar.File) int {
	fileComponents1 := strings.Split(file1.Name, "/")
	fileComponents2 := strings.Split(file2.Name, "/")
	return slices.Compare(fileComponents1, fileComponents2)
}

func tidyTxtar(archiveFilename string, rewrite bool) error {
	data, err := os.ReadFile(archiveFilename)
	if err != nil {
		return err
	}

	if err := lintMarkers(archiveFilename, data); err != nil {
		return err
	}

	archive := txtar.Parse(data)

	if err := lintFilenames(archiveFilename, archive); err != nil {
		return err
	}

	if slices.IsSortedFunc(archive.Files, sortFilesFunc) {
		return nil
	}

	if rewrite {
		slices.SortFunc(archive.Files, sortFilesFunc)
		return maybe.WriteFile(archiveFilename, txtar.Format(archive), 0o644)
	}

	return fmt.Errorf("%s: files are not sorted", archiveFilename)
}

func run() error {
	rewrite := flag.Bool("w", false, "rewrite archives")
	flag.Parse()

	errs := make([]error, 0, flag.NArg())
	for _, arg := range flag.Args() {
		errs = append(errs, tidyTxtar(arg, *rewrite))
	}
	return chezmoierrors.Combine(errs...)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
