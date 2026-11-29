package cmd

import (
	"bufio"
	"fmt"
	"slices"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"chezmoi.io/chezmoi/v2/internal/chezmoi"
	"chezmoi.io/chezmoi/v2/internal/chezmoibubbles"
	"chezmoi.io/chezmoi/v2/internal/chezmoiregexp"
	"chezmoi.io/chezmoi/v2/internal/chezmoiset"
)

var commaWhitespaceRegexpFunc = chezmoiregexp.MustCompileOnce(`,\s*`)

// readBool reads a bool.
func (c *Config) readBool(prompt string, defaultValue *bool) (bool, error) {
	switch {
	case c.noTTY:
		fullPrompt := prompt
		if defaultValue != nil {
			fullPrompt += " (default " + strconv.FormatBool(*defaultValue) + ")"
		}
		fullPrompt += "? "
		for {
			valueStr, err := c.readLineRaw(fullPrompt)
			if err != nil {
				return false, err
			}
			if valueStr == "" && defaultValue != nil {
				return *defaultValue, nil
			}
			if value, err := chezmoi.ParseBool(valueStr); err == nil {
				return value, nil
			}
		}
	default:
		_, err := c.stdout.Write([]byte(prompt + "?\n"))
		if err != nil {
			return false, err
		}
		initModel := chezmoibubbles.NewBoolInputModel("> ", defaultValue)
		finalModel, err := runCancelableModel(initModel)
		if err != nil {
			return false, err
		}
		return finalModel.Value(), nil
	}
}

// readChoice reads a choice.
func (c *Config) readChoice(prompt string, choices []string, defaultValue *string) (string, error) {
	switch {
	case c.noTTY:
		fullPrompt := prompt + " (" + strings.Join(choices, "/")
		if defaultValue != nil {
			fullPrompt += ", default " + *defaultValue
		}
		fullPrompt += ")? "
		abbreviations := chezmoi.UniqueAbbreviations(choices)
		for {
			value, err := c.readLineRaw(fullPrompt)
			if err != nil {
				return "", err
			}
			if value == "" && defaultValue != nil {
				return *defaultValue, nil
			}
			if value, ok := abbreviations[value]; ok {
				return value, nil
			}
		}
	default:
		_, err := c.stdout.Write([]byte(prompt + "?\n"))
		if err != nil {
			return "", err
		}
		initModel := chezmoibubbles.NewChoiceInputModel("> ", choices, defaultValue)
		finalModel, err := runCancelableModel(initModel)
		if err != nil {
			return "", err
		}
		return finalModel.Value(), nil
	}
}

// readInt reads an int.
func (c *Config) readInt(prompt string, defaultValue *int64) (int64, error) {
	switch {
	case c.noTTY:
		fullPrompt := prompt
		if defaultValue != nil {
			fullPrompt += " (default " + strconv.FormatInt(*defaultValue, 10) + ")"
		}
		fullPrompt += "? "
		for {
			valueStr, err := c.readLineRaw(fullPrompt)
			if err != nil {
				return 0, err
			}
			if valueStr == "" && defaultValue != nil {
				return *defaultValue, nil
			}
			if value, err := strconv.ParseInt(valueStr, 10, 64); err == nil {
				return value, nil
			}
		}
	default:
		_, err := c.stdout.Write([]byte(prompt + "?\n"))
		if err != nil {
			return 0, err
		}
		initModel := chezmoibubbles.NewIntInputModel("> ", defaultValue)
		finalModel, err := runCancelableModel(initModel)
		if err != nil {
			return 0, err
		}
		return finalModel.Value(), nil
	}
}

// readLineRaw reads a line, trimming leading and trailing whitespace.
func (c *Config) readLineRaw(prompt string) (string, error) {
	_, err := c.stdout.Write([]byte(prompt))
	if err != nil {
		return "", err
	}
	if c.bufioReader == nil {
		c.bufioReader = bufio.NewReader(c.stdin)
	}
	line, err := c.bufioReader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

// readMultichoice reads multiple choices from a list.
func (c *Config) readMultichoice(prompt string, choices []string, defaultValue *[]string) ([]string, error) {
	switch {
	case c.noTTY:
		if _, err := fmt.Fprintf(c.stdout, "choices: %s\n", strings.Join(choices, ", ")); err != nil {
			return nil, err
		}

		abbreviations := chezmoi.UniqueAbbreviations(choices)

		selected := chezmoiset.New[string]()

		// sortedChoices returns the selected choices in the order of the
		// original slice of choices.
		sortedChoices := func(selected chezmoiset.Set[string]) []string {
			if len(selected) == 0 {
				return nil
			}
			result := make([]string, 0, len(selected))
			for _, choice := range choices {
				if selected.Contains(choice) {
					result = append(result, choice)
				}
			}
			return result
		}

		// parseChoices returns the choices from a comma-separated list of abbreviations.
		parseChoices := func(line string) (chezmoiset.Set[string], bool) {
			var choices chezmoiset.Set[string]
			for _, element := range commaWhitespaceRegexpFunc().Split(line, -1) {
				if element == "" {
					continue
				}
				choice, ok := abbreviations[element]
				if !ok {
					return nil, false
				}
				if choices == nil {
					choices = chezmoiset.New[string]()
				}
				choices.Add(choice)
			}
			return choices, true
		}

		// Interact with the user.
		for {
			// Compute the prompt based on whether the user has selected
			// anything.
			var linePrompt string
			if selected.IsEmpty() && defaultValue != nil {
				linePrompt = fmt.Sprintf("%s? (empty to accept default value of [%s], [] for none) ",
					prompt, strings.Join(*defaultValue, ", "),
				)
			} else {
				linePrompt = fmt.Sprintf("%s? (empty to accept current value of [%s]) ",
					prompt, strings.Join(sortedChoices(selected), ", "),
				)
			}

			switch line, err := c.readLineRaw(linePrompt); {
			case err != nil:
				return nil, err
			case line == "" && selected.IsEmpty() && defaultValue != nil:
				// An empty line when there are no selected choices and there is
				// a default value returns the default value.
				return *defaultValue, nil
			case line == "" && len(selected) > 0:
				// An empty line when there are selected choices returns the
				// selected choices.
				return sortedChoices(selected), nil
			case selected.IsEmpty() && strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]"):
				// If there are no selected choices, a comma-separated list of
				// abbreviations inside square brackets returns those choices
				// exactly.
				if lineChoices, ok := parseChoices(line[1 : len(line)-1]); ok {
					return sortedChoices(lineChoices), nil
				}
				c.errorf("invalid input: %q\n", line)
			default:
				// A comma-separated list of valid abbreviations adds those
				// choices to the selected choices.
				if lineChoices, ok := parseChoices(line); ok {
					selected.AddSet(lineChoices)
					// If the user has selected all choices, then return all choices.
					if len(selected) == len(choices) {
						return choices, nil
					}
				} else {
					c.errorf("invalid input: %q\n", line)
				}
			}
		}

	default:
		_, err := c.stdout.Write([]byte(prompt + "?\n"))
		if err != nil {
			return nil, err
		}
		initModel := chezmoibubbles.NewMultichoiceInputModel("> ", choices, defaultValue)
		finalModel, err := runModel(initModel)
		if err != nil {
			return nil, err
		}
		return finalModel.Value(), nil
	}
}

// readPassword reads a password.
func (c *Config) readPassword(prompt, placeholder string) (string, error) {
	switch {
	case c.noTTY:
		return c.readLineRaw(prompt)
	case c.PINEntry.Command != "":
		return c.readPINEntry(prompt)
	default:
		initModel := chezmoibubbles.NewPasswordInputModel(prompt, placeholder)
		finalModel, err := runCancelableModel(initModel)
		if err != nil {
			return "", err
		}
		return finalModel.Value(), nil
	}
}

// readString reads a string.
func (c *Config) readString(prompt string, defaultValue *string) (string, error) {
	switch {
	case c.noTTY:
		fullPrompt := prompt
		if defaultValue != nil {
			fullPrompt += " (default " + strconv.Quote(*defaultValue) + ")"
		}
		fullPrompt += "? "
		value, err := c.readLineRaw(fullPrompt)
		if err != nil {
			return "", err
		}
		if value == "" && defaultValue != nil {
			return *defaultValue, nil
		}
		return value, nil
	default:
		_, err := c.stdout.Write([]byte(prompt + "?\n"))
		if err != nil {
			return "", err
		}
		initModel := chezmoibubbles.NewStringInputModel("> ", defaultValue)
		finalModel, err := runCancelableModel(initModel)
		if err != nil {
			return "", err
		}
		return strings.TrimSpace(finalModel.Value()), nil
	}
}

func (c *Config) promptBool(prompt string, args ...bool) (bool, error) {
	var defaultValue *bool
	switch len(args) {
	case 0:
		// Do nothing.
	case 1:
		defaultValue = &args[0]
	default:
		return false, fmt.Errorf("want 1 or 2 arguments, got %d", len(args)+1)
	}
	if c.interactiveTemplateFuncs.promptDefaults && defaultValue != nil {
		return *defaultValue, nil
	}
	return c.readBool(prompt, defaultValue)
}

// promptChoice prompts the user for one of choices until a valid choice is
// made.
func (c *Config) promptChoice(prompt string, choices []string, args ...string) (string, error) {
	var defaultValue *string
	switch len(args) {
	case 0:
		// Do nothing.
	case 1:

		if !slices.Contains(choices, args[0]) {
			return "", fmt.Errorf("%s: invalid default value", args[0])
		}
		defaultValue = &args[0]
	default:
		return "", fmt.Errorf("want 2 or 3 arguments, got %d", len(args)+2)
	}
	if c.interactiveTemplateFuncs.promptDefaults && defaultValue != nil {
		return *defaultValue, nil
	}
	return c.readChoice(prompt, choices, defaultValue)
}

func (c *Config) promptInt(prompt string, args ...int64) (int64, error) {
	var defaultValue *int64
	switch len(args) {
	case 0:
		// Do nothing.
	case 1:
		defaultValue = &args[0]
	default:
		return 0, fmt.Errorf("want 1 or 2 arguments, got %d", len(args)+1)
	}
	if c.interactiveTemplateFuncs.promptDefaults && defaultValue != nil {
		return *defaultValue, nil
	}
	return c.readInt(prompt, defaultValue)
}

// promptMultiChoice prompts the user to select one or more values in a list.
func (c *Config) promptMultichoice(prompt string, choices []string, defaults *[]string) ([]string, error) {
	if defaults != nil {
		for i, defaultValue := range *defaults {
			if !slices.Contains(choices, defaultValue) {
				return []string{}, fmt.Errorf("%s: invalid default value (index %d)", defaultValue, i+1)
			}
		}
	}

	if c.interactiveTemplateFuncs.promptDefaults && defaults != nil {
		return *defaults, nil
	}

	return c.readMultichoice(prompt, choices, defaults)
}

func (c *Config) promptString(prompt string, args ...string) (string, error) {
	var defaultValue *string
	switch len(args) {
	case 0:
		// Do nothing.
	case 1:
		arg := strings.TrimSpace(args[0])
		defaultValue = &arg
	default:
		return "", fmt.Errorf("want 1 or 2 arguments, got %d", len(args)+1)
	}
	if c.interactiveTemplateFuncs.promptDefaults && defaultValue != nil {
		return *defaultValue, nil
	}
	return c.readString(prompt, defaultValue)
}

type cancelableModel interface {
	tea.Model
	Canceled() bool
}

func runCancelableModel[M cancelableModel](initModel M) (M, error) {
	switch finalModel, err := runModel(initModel); {
	case err != nil:
		return finalModel, err
	case finalModel.Canceled():
		return finalModel, chezmoi.NewExitWithCodeError(0)
	default:
		return finalModel, nil
	}
}

func runModel[M tea.Model](initModel M) (M, error) {
	program := tea.NewProgram(initModel)
	finalModel, err := program.Run()
	return finalModel.(M), err //nolint:forcetypeassert,revive
}
