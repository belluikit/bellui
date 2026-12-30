//go:build mobile && (!windows || !ci) && !wasm

package mobile

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/mobile"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/widget"
)

// A tap inside a focused Entry's selection keeps the Entry focused on a phone
// too (#1614): the handler is the one the desktop touch path uses. The object
// under the finger is the Entry's selection layer, not the Entry, and the tap
// took it for a tap away from the focused widget.
func Test_canvas_TapInSelectionKeepsEntryFocused(t *testing.T) {
	w := d.CreateWindow("tapselfocus").(*window)
	t.Cleanup(func() { bellui.DoAndWait(w.Close) }) // a pending double tap walks the window there
	e := widget.NewMultiLineEntry()
	c := w.canvas
	var pos geo.Position
	var selected string
	var hit core.CanvasObject
	// On the main goroutine: a scroll another test started may still run there.
	bellui.DoAndWait(func() {
		w.SetContent(e)
		c.Resize(geo.NewSize(300, 150))
		e.SetText("hello world this is a test\nsecond line of text here")
		c.Focus(e)
		e.TypedShortcut(&bellui.ShortcutSelectAll{})
		selected = e.SelectedText()

		pos = bellui.CurrentApp().Driver().AbsolutePositionForObject(e).AddXY(40, 10)
		hit, _, _, _ = c.FindEnabledObjectAtPositionMatching(pos, func(o core.CanvasObject) bool {
			switch o.(type) {
			case mobile.Touchable, event.Focusable:
				return true
			}
			return false
		})
	})
	require.NotEmpty(t, selected)
	require.NotNil(t, hit)
	require.NotSame(t, e, hit, "the selection layer is what the finger lands on (the case under test)")

	bellui.DoAndWait(func() { tapAt(c, pos) })
	waitAndCheck(50, func() {
		assert.True(t, c.Focused() == event.Focusable(e), "the tap kept the Entry focused: %T is", c.Focused())
	})
}
