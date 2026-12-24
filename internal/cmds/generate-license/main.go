// generate-license generates internal/cmd/license.gen.go.
package main

import (
	"bytes"
	_ "embed"
	"flag"
	"fmt"
	"go/format"
	"os"
	"regexp"
	"strings"
	"text/template"

	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/glamour/styles"

	"chezmoi.io/chezmoi/v2/assets/chezmoi.io/docs"
	"chezmoi.io/chezmoi/v2/internal/cmds/internal/generator"
)

//go:embed license.go.tmpl
var licenseGoTmpl string

var trailingSpaceRegexp = regexp.MustCompile(` +\n`)

func run() error {
	outputFilename := flag.String("o", "", "output filename")
	flag.Parse()

	renderer, err := glamour.NewTermRenderer(
		glamour.WithStyles(styles.ASCIIStyleConfig),
		glamour.WithWordWrap(80),
	)
	if err != nil {
		return err
	}

	licenseMarkdown := strings.TrimPrefix(docs.License, "# License\n\n")
	license, err := renderer.Render(licenseMarkdown)
	if err != nil {
		return err
	}
	license = trailingSpaceRegexp.ReplaceAllString(license, "\n")

	licenseGoTemplate, err := template.New("license.go.tmpl").Funcs(template.FuncMap{
		"splitAndQuoteLines": generator.SplitAndQuoteLines,
	}).Parse(licenseGoTmpl)
	if err != nil {
		return err
	}

	var buffer bytes.Buffer
	if err := licenseGoTemplate.ExecuteTemplate(&buffer, "license.go.tmpl", license); err != nil {
		return err
	}

	outputBytes := buffer.Bytes()
	// Try to format the output. If the output cannot be formatted, preserve the
	// output instead of reporting the error to assist debugging.
	if formattedOutput, err := format.Source(outputBytes); err == nil {
		outputBytes = formattedOutput
	}

	return generator.WriteOutput(*outputFilename, outputBytes)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
