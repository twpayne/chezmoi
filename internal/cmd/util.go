package cmd

import (
	"fmt"
	"strings"

	"github.com/dustin/go-humanize/english"
	"github.com/huandu/xstrings"

	set "chezmoi.io/chezmoi/v2/internal/chezmoiset"
)

var (
	wellKnownAbbreviations = set.Of(
		"ANSI",
		"CPE",
		"ID",
		"URL",
	)

	choicesYesNoAllQuit = []string{
		"yes",
		"no",
		"all",
		"quit",
	}
	choicesYesNoQuit = []string{
		"yes",
		"no",
		"quit",
	}
)

// toUpperSnakeCase converts a string in camelCase to UPPER_SNAKE_CASE.
func toUpperSnakeCase(s string) string {
	return strings.ToUpper(xstrings.ToSnakeCase(s))
}

// englishListWithNoun returns ss formatted as an English list, including an
// Oxford comma.
func englishListWithNoun(ss []string, singular, plural string) string {
	switch n := len(ss); n {
	case 0:
		return "no " + english.PluralWord(0, singular, plural)
	case 1:
		return ss[0] + " " + singular
	default:
		return english.OxfordWordSeries(ss, "and") + " " + english.PluralWord(n, singular, plural)
	}
}

// stringersToStrings converts a slice of fmt.Stringers to a list of strings.
func stringersToStrings[T fmt.Stringer](ss []T) []string {
	result := make([]string, len(ss))
	for i, s := range ss {
		result[i] = s.String()
	}
	return result
}

// upperSnakeCaseToCamelCase converts a string in UPPER_SNAKE_CASE to camelCase.
//
// This function cannot use [github.com/huandu/xstrings.ToCamelCase] due to the
// special handling of wellKnownAbbreviations.
func upperSnakeCaseToCamelCase(s string) string {
	words := strings.Split(s, "_")
	for i, word := range words {
		if i == 0 {
			words[i] = strings.ToLower(word)
		} else if !wellKnownAbbreviations.Contains(word) {
			words[i] = xstrings.FirstRuneToUpper(strings.ToLower(word))
		}
	}
	return strings.Join(words, "")
}

// upperSnakeCaseToCamelCaseMap returns m with all keys converted from
// UPPER_SNAKE_CASE to camelCase.
func upperSnakeCaseToCamelCaseMap[V any](m map[string]V) map[string]V {
	result := make(map[string]V)
	for k, v := range m {
		result[upperSnakeCaseToCamelCase(k)] = v
	}
	return result
}
