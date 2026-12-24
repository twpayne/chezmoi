// generate-install.sh generates assets/scripts/install.sh and
// assets/scripts/install-local-bin.sh.
package main

import (
	"bytes"
	"cmp"
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"text/template"

	"github.com/goccy/go-yaml"

	set "chezmoi.io/chezmoi/v2/internal/chezmoiset"
	"chezmoi.io/chezmoi/v2/internal/cmds/internal/generator"
)

//go:embed install.sh.tmpl
var installShTmpl string

type platform struct {
	GOOS   string
	GOARCH string
}

func newPlatform(goos, goarch string) platform {
	return platform{
		GOOS:   goos,
		GOARCH: goarch,
	}
}

func (p platform) String() string {
	return p.GOOS + "/" + p.GOARCH
}

func goToolDistList() (set.Set[platform], error) {
	cmd := exec.Command("go", "tool", "dist", "list", "-json")
	cmd.Stderr = os.Stderr
	data, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	var platforms []platform
	if err := json.Unmarshal(data, &platforms); err != nil {
		return nil, err
	}
	return set.Of(platforms...), nil
}

func run() error {
	binDir := flag.String("b", "bin", "binary directory")
	outputFilename := flag.String("o", "", "output filename")
	flag.Parse()

	// Read goreleaser config.
	data, err := os.ReadFile(".config/goreleaser.yaml")
	if err != nil {
		return err
	}
	var goreleaserConfig struct {
		Builds []struct {
			GOOS   []string   `yaml:"goos"`
			GOARCH []string   `yaml:"goarch"`
			Ignore []platform `yaml:"ignore"`
		} `yaml:"builds"`
	}
	if err := yaml.Unmarshal(data, &goreleaserConfig); err != nil {
		return err
	}

	// Read list of supported platforms.
	supportedPlatforms, err := goToolDistList()
	if err != nil {
		return err
	}

	// Exclude unsupported platforms.
	supportedPlatforms.Delete(newPlatform("windows", "arm64"))

	// Build set of platforms.
	allPlatforms := set.Of[platform]()
	for _, build := range goreleaserConfig.Builds {
		buildPlatforms := set.Of[platform]()
		for _, goos := range build.GOOS {
			for _, goarch := range build.GOARCH {
				platform := newPlatform(goos, goarch)
				if supportedPlatforms.Contains(platform) {
					buildPlatforms.Insert(platform)
				}
			}
		}
		buildPlatforms.DifferenceWith(set.Of(build.Ignore...))
		allPlatforms.UnionWith(buildPlatforms)
	}

	// Sort platforms.
	sortedPlatforms := slices.SortedFunc(allPlatforms.All(), func(a, b platform) int {
		return cmp.Compare(a.String(), b.String())
	})

	// Generate install.sh.
	installShTemplate, err := template.New("install.sh.tmpl").Parse(installShTmpl)
	if err != nil {
		return err
	}
	var buffer bytes.Buffer
	if err := installShTemplate.ExecuteTemplate(&buffer, "install.sh.tmpl", struct {
		BinDir    string
		Platforms []platform
	}{
		BinDir:    *binDir,
		Platforms: sortedPlatforms,
	}); err != nil {
		return err
	}
	return generator.WriteOutput(*outputFilename, buffer.Bytes())
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
