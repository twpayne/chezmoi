package cmd

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"slices"

	betterleaksreport "github.com/betterleaks/betterleaks/v2/report"
	betterleakssources "github.com/betterleaks/betterleaks/v2/sources"
	"github.com/spf13/cobra"

	"chezmoi.io/chezmoi/v2/internal/chezmoi"
	set "chezmoi.io/chezmoi/v2/internal/chezmoiset"
)

const (
	severityIgnore  = "ignore"
	severityWarning = "warning"
	severityError   = "error"
)

var severityValues = []string{
	severityIgnore,
	severityWarning,
	severityError,
}

type addCmdConfig struct {
	Encrypt          bool        `json:"encrypt"          mapstructure:"encrypt"          yaml:"encrypt"`
	Secrets          *choiceFlag `json:"secrets"          mapstructure:"secrets"          yaml:"secrets"`
	TemplateSymlinks bool        `json:"templateSymlinks" mapstructure:"templateSymlinks" yaml:"templateSymlinks"`
	autoTemplate     bool
	create           bool
	exact            bool
	filter           *chezmoi.EntryTypeFilter
	follow           bool
	new              bool
	prompt           bool
	quiet            bool
	recursive        bool
	template         bool
}

func (c *Config) newAddCmd() *cobra.Command {
	addCmd := &cobra.Command{
		GroupID: groupIDDaily,
		Use:     "add targets...",
		Aliases: []string{"manage"},
		Short:   "Add an existing file, directory, or symlink to the source state",
		Long:    mustLongHelp("add"),
		Example: example("add"),
		Args:    cobra.MinimumNArgs(1),
		RunE:    c.makeRunEWithSourceState(c.runAddCmd),
		Annotations: newAnnotations(
			createSourceDirectoryIfNeeded,
			modifiesSourceDirectory,
			persistentStateModeReadWrite,
			requiresWorkingTree,
		),
	}

	addCmd.Flags().
		BoolVarP(&c.Add.autoTemplate, "autotemplate", "a", c.Add.autoTemplate, "Generate the template when adding files as templates")
	addCmd.Flags().BoolVar(&c.Add.create, "create", c.Add.create, "Add files that should exist, irrespective of their contents")
	addCmd.Flags().BoolVar(&c.Add.Encrypt, "encrypt", c.Add.Encrypt, "Encrypt files")
	addCmd.Flags().BoolVar(&c.Add.exact, "exact", c.Add.exact, "Add directories exactly")
	addCmd.Flags().VarP(c.Add.filter.Exclude, "exclude", "x", "Exclude entry types")
	addCmd.Flags().BoolVarP(&c.Add.follow, "follow", "f", c.Add.follow, "Add symlink targets instead of symlinks")
	addCmd.Flags().VarP(c.Add.filter.Include, "include", "i", "Include entry types")
	addCmd.Flags().BoolVar(&c.Add.new, "new", c.Add.new, "Create new file if target does not exist")
	addCmd.Flags().BoolVarP(&c.Add.prompt, "prompt", "p", c.Add.prompt, "Prompt before adding each entry")
	addCmd.Flags().BoolVarP(&c.Add.quiet, "quiet", "q", c.Add.quiet, "Suppress warnings")
	addCmd.Flags().BoolVarP(&c.Add.recursive, "recursive", "r", c.Add.recursive, "Recurse into subdirectories")
	addCmd.Flags().Var(c.Add.Secrets, "secrets", "Scan for secrets when adding unencrypted files")
	must(addCmd.RegisterFlagCompletionFunc("secrets", c.Add.Secrets.FlagCompletionFunc()))
	addCmd.Flags().BoolVarP(&c.Add.template, "template", "T", c.Add.template, "Add files as templates")
	addCmd.Flags().
		BoolVar(&c.Add.TemplateSymlinks, "template-symlinks", c.Add.TemplateSymlinks, "Add symlinks with target in source or home dirs as templates")

	return addCmd
}

func (c *Config) defaultOnIgnoreFunc(targetRelPath chezmoi.RelPath) {
	if !c.Add.quiet {
		c.errorf("warning: ignoring %s\n", targetRelPath)
	}
}

func (c *Config) defaultPreAddFunc(
	ctx context.Context,
	targetRelPath chezmoi.RelPath,
	fileInfo fs.FileInfo,
	sourceStateEntry chezmoi.SourceStateEntry,
) error {
	// Scan unencrypted files for secrets, if configured.
	encrypted := false
	if sourceStateFile, ok := sourceStateEntry.(*chezmoi.SourceStateFile); ok {
		encrypted = sourceStateFile.Attr().Encrypted
	}
	if c.Add.Secrets.String() != severityIgnore && fileInfo.Mode().Type() == 0 && !encrypted {
		absPath := c.DestDirAbsPath.Join(targetRelPath)
		content, err := c.destSystem.ReadFile(absPath)
		if err != nil {
			return err
		}
		betterleaksScanner, err := c.getBetterleaksScanner()
		if err != nil {
			return err
		}
		source := &betterleakssources.Reader{
			Content: bytes.NewReader(content),
		}
		findings := 0
		if _, err := betterleaksScanner.Scan(ctx, source, func(finding betterleaksreport.Finding) error {
			findings++
			c.errorf("%s:%d: %s\n", absPath, finding.Location.StartLine, finding.Description)
			return nil
		}); err != nil {
			return err
		}
		if !c.force && c.Add.Secrets.String() == severityError && findings > 0 {
			return chezmoi.NewExitWithCodeError(1)
		}
	}

	if !c.Add.prompt {
		return nil
	}

	prompt := fmt.Sprintf("add %s", c.SourceDirAbsPath.Join(targetRelPath))
	for {
		switch choice, err := c.promptChoice(prompt, choicesYesNoAllQuit); {
		case err != nil:
			return err
		case choice == "all":
			c.Add.prompt = false
			return nil
		case choice == "no":
			return fs.SkipDir
		case choice == "quit":
			return chezmoi.NewExitWithCodeError(0)
		case choice == "yes":
			return nil
		default:
			panic(choice + ": unexpected choice")
		}
	}
}

// defaultReplaceFunc prompts the user for confirmation if the adding the entry
// would remove any of the encrypted, private, or template attributes.
func (c *Config) defaultReplaceFunc(
	targetRelPath chezmoi.RelPath,
	newSourceStateEntry, oldSourceStateEntry chezmoi.SourceStateEntry,
) error {
	if c.force {
		return nil
	}

	newFile, newIsFile := newSourceStateEntry.(*chezmoi.SourceStateFile)
	oldFile, oldIsFile := oldSourceStateEntry.(*chezmoi.SourceStateFile)
	if !newIsFile || !oldIsFile {
		return nil
	}

	var removedAttributes []string
	if !newFile.Attr().Encrypted && oldFile.Attr().Encrypted {
		removedAttributes = append(removedAttributes, "encrypted")
	}
	if !newFile.Attr().Private && oldFile.Attr().Private {
		removedAttributes = append(removedAttributes, "private")
	}
	if !newFile.Attr().Template && oldFile.Attr().Template {
		removedAttributes = append(removedAttributes, "template")
	}
	if len(removedAttributes) == 0 {
		return nil
	}
	removedAttributesStr := englishListWithNoun(removedAttributes, "attribute", "")
	prompt := fmt.Sprintf("adding %s would remove %s, continue", targetRelPath, removedAttributesStr)

	for {
		switch choice, err := c.promptChoice(prompt, choicesYesNoAllQuit); {
		case err != nil:
			return err
		case choice == "all":
			c.force = true
			return nil
		case choice == "no":
			return fs.SkipDir
		case choice == "quit":
			return chezmoi.NewExitWithCodeError(0)
		case choice == "yes":
			return nil
		default:
			panic(choice + ": unexpected choice")
		}
	}
}

func (c *Config) runAddCmd(cmd *cobra.Command, args []string, sourceState *chezmoi.SourceState) error {
	switch severity := c.Add.Secrets.String(); severity {
	case severityIgnore:
	case severityWarning:
	case severityError:
	default:
		return fmt.Errorf("%s: invalid severity", severity)
	}

	onNotExist := onNotExistError
	if c.Add.new {
		onNotExist = onNotExistAdd
	}
	destAbsPathInfos, err := c.destAbsPathInfos(sourceState, args, destAbsPathInfosOptions{
		follow:       c.Mode == chezmoi.ModeSymlink || c.Add.follow,
		onIgnoreFunc: c.defaultOnIgnoreFunc,
		onNotExist:   onNotExist,
		recursive:    c.Add.recursive,
	})
	if err != nil {
		return err
	}

	if c.Add.follow && c.Add.recursive {
		for _, absPath := range slices.SortedFunc(maps.Keys(destAbsPathInfos), chezmoi.CompareAbsPaths) {
			if destAbsPathInfo := destAbsPathInfos[absPath]; destAbsPathInfo.IsDir() {
				return errors.New(absPath.String() + ": follow and recursive are mutually exclusive for directories")
			}
		}
	}

	persistentStateFileAbsPath, err := c.persistentStateFile()
	if err != nil {
		return err
	}

	executable, err := os.Executable()
	if err != nil {
		return err
	}

	configFileAbsPath, err := c.getConfigFileAbsPath()
	if err != nil {
		return err
	}

	// Build exact target paths set from the original args when --exact is used.
	// This ensures only explicitly specified paths (and their descendants) get
	// the exact_ prefix, not implicitly-added parent directories.
	var exactTargetRelPaths set.Set[chezmoi.RelPath]
	if c.Add.exact {
		exactTargetRelPaths = set.Of[chezmoi.RelPath]()
		for _, arg := range args {
			destAbsPath, err := chezmoi.NormalizePath(arg)
			if err != nil {
				return err
			}
			targetRelPath, err := destAbsPath.TrimDirPrefix(c.DestDirAbsPath)
			if err != nil {
				return err
			}
			exactTargetRelPaths.Insert(targetRelPath)
		}
	}

	return sourceState.Add(
		cmd.Context(),
		c.sourceSystem,
		c.persistentState,
		c.destSystem,
		destAbsPathInfos,
		&chezmoi.AddOptions{
			AutoTemplate:        c.Add.autoTemplate,
			Create:              c.Add.create,
			Encrypt:             c.Add.Encrypt,
			EncryptedSuffix:     c.encryption.EncryptedSuffix(),
			Exact:               c.Add.exact,
			ExactTargetRelPaths: exactTargetRelPaths,
			Errorf:              c.errorf,
			Filter:              c.Add.filter,
			OnIgnoreFunc:        c.defaultOnIgnoreFunc,
			PreAddFunc:          c.defaultPreAddFunc,
			ConfigFileAbsPath:   configFileAbsPath,
			ProtectedAbsPaths: []chezmoi.AbsPath{
				c.CacheDirAbsPath,
				c.WorkingTreeAbsPath,
				configFileAbsPath.Dir(),
				persistentStateFileAbsPath,
				c.sourceDirAbsPath,
				chezmoi.NewAbsPath(executable),
			},
			ReplaceFunc:      c.defaultReplaceFunc,
			Template:         c.Add.template,
			TemplateSymlinks: c.Add.TemplateSymlinks,
		},
	)
}
