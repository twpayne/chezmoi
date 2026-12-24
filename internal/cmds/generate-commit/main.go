// generate-commit generates the COMMIT file.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"chezmoi.io/chezmoi/v2/internal/cmds/internal/generator"
)

func run() error {
	outputFilename := flag.String("o", "", "output filename")
	flag.Parse()

	b := strings.Builder{}
	sha, err := exec.Command("git", "rev-parse", "HEAD").Output()
	if err != nil {
		return err
	}
	b.Write(bytes.TrimSpace(sha))
	if err := exec.Command("git", "diff-index", "--quiet", "HEAD").Run(); err != nil {
		// git diff-index --quiet exits with status 1 if there are differences.
		// Any other error is a genuine failure.
		var exitError *exec.ExitError
		if !errors.As(err, &exitError) || exitError.ExitCode() != 1 {
			return err
		}
		b.WriteString("-dirty")
	}
	commitData := []byte(b.String())

	if *outputFilename == "" {
		_, err := fmt.Println(string(commitData))
		return err
	}

	return generator.WriteOutput(*outputFilename, commitData)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
