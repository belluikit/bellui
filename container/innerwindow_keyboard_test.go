package container

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

// Each button of an inner window that does something is a stop of its own, and Space
// presses it (#2352).
func TestInnerWindow_ButtonsByKeyboard(t *testing.T) {
	test.NewTempApp(t)
	pressed := ""
	iw := NewInnerWindow("Notes", widget.NewLabel("text"))
	iw.SetIcon(theme.InfoIcon())
	iw.SetCloseIntercept(func() { pressed += "close " })
	iw.SetOnMaximized(func() { pressed += "max " })
	win := test.NewTempWindow(t, NewMultipleWindows(iw))
	win.Resize(geo.NewSize(500, 400))
	c := win.Canvas()
	test.Frame(c)
	r := cache.Renderer(iw).(*innerWindowRenderer)
	require.Len(t, r.buttons, 3) // close, minimize, maximize

	seen := map[event.Focusable]bool{}
	for c.FocusNext(); !seen[c.Focused()]; c.FocusNext() {
		require.NotNil(t, c.Focused())
		seen[c.Focused()] = true
		c.Focused().TypedKey(&event.KeyEvent{Name: event.KeySpace})
	}
	assert.Equal(t, map[event.Focusable]bool{r.buttons[0].b: true, r.buttons[2].b: true}, seen)
	assert.ElementsMatch(t, []string{"close", "max"}, strings.Fields(pressed))
}
