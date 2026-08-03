package chezmoibubbles

import (
	"image/color"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/alecthomas/assert/v2"

	"chezmoi.io/chezmoi/v2/internal/chezmoiassert"
)

func TestMultichoiceInputModelBackgroundColor(t *testing.T) {
	choices := make([]string, height+1) // More than one page, so that the pager is shown.
	initModel := NewMultichoiceInputModel("", choices, nil)
	assert.NotZero(t, initModel.Init())

	update := func(c color.Color) string {
		m, cmd := initModel.Update(tea.BackgroundColorMsg{Color: c})
		assert.Zero(t, cmd)
		return chezmoiassert.Type[MultichoiceInputModel](t, m).View().Content
	}
	dark, light := update(color.Black), update(color.White)
	assert.Equal(t, initModel.View().Content, dark)
	assert.NotEqual(t, dark, light)
}

func TestMultichoiceInputModelToggle(t *testing.T) {
	for _, tc := range []struct {
		name string
		msg  tea.KeyPressMsg
	}{
		{name: "space", msg: tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}},
		{name: "tab", msg: tea.KeyPressMsg{Code: tea.KeyTab}},
		{name: "x", msg: tea.KeyPressMsg{Code: 'x', Text: "x"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, _ := NewMultichoiceInputModel("", []string{"one", "two"}, nil).Update(tc.msg)
			model := testRunModelWithInput(t, chezmoiassert.Type[MultichoiceInputModel](t, m), "\r")
			assert.Equal(t, []string{"one"}, model.Value())
		})
	}
}
