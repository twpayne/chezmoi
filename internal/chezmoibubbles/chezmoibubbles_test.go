package chezmoibubbles

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"chezmoi.io/chezmoi/v2/internal/chezmoiassert"
	set "chezmoi.io/chezmoi/v2/internal/chezmoiset"
)

var keyTypes = set.Of(
	tea.KeyCtrlC,
	tea.KeyEnter,
	tea.KeyEsc,
)

func makeKeyMsg(r rune) tea.Msg {
	key := tea.Key{
		Type:  tea.KeyRunes,
		Runes: []rune{r},
	}
	if keyTypes.Contains(tea.KeyType(r)) {
		key = tea.Key{
			Type: tea.KeyType(r),
		}
	}
	return tea.KeyMsg(key)
}

func makeKeyMsgs(s string) []tea.Msg {
	msgs := make([]tea.Msg, len(s))
	for i, r := range s {
		msgs[i] = makeKeyMsg(r)
	}
	return msgs
}

func testRunModelWithInput[M tea.Model](tb testing.TB, model M, input string) M {
	tb.Helper()
	for _, msg := range makeKeyMsgs(input) {
		m, _ := model.Update(msg)
		model = chezmoiassert.Type[M](tb, m)
	}
	return model
}
