//go:build !mobile

package widget

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/driver/mobile"
	"github.com/belluikit/bellui/v2/event"
)

// On a desktop touchscreen, a tap in an Entry's selection collapses it and
// puts the caret where the finger landed, as on a phone and as a mouse press
// does. It used to stretch the selection from its anchor to the finger, like
// a shift-click: measured on GNOME Wayland with a uinput touchscreen, a tap in
// the middle of a fully selected row left 65 characters selected (#1567).
func TestEntry_DesktopTouchTapInASelectionPutsTheCaretThere(t *testing.T) {
	e := selHostEntry(t)
	require.False(t, bellui.CurrentDevice().IsMobile(), "precondition: a desktop device")
	at := selRowPoint(e, 2, 15)
	e.sel.TouchDown(&mobile.TouchEvent{PointEvent: event.PointEvent{Position: at}})
	assert.Equal(t, "hello", e.SelectedText(), "the touch-down changed the selection")
	e.sel.Tapped(&event.PointEvent{Position: at})
	e.sel.TouchUp(&mobile.TouchEvent{})
	assert.Equal(t, "", e.SelectedText(), "the tap did not collapse the selection")
	assert.Equal(t, 2, e.cursorRow, "the caret went to the tapped row")
}

// A touch that landed in the selection and never became a tap (it dragged,
// say) leaves nothing for a later mouse click to act on: the click puts the
// caret where it clicked, not where the old touch landed.
func TestEntry_DesktopClickAfterAnUntappedTouch(t *testing.T) {
	e := selHostEntry(t)
	e.sel.TouchDown(&mobile.TouchEvent{PointEvent: event.PointEvent{Position: selRowPoint(e, 2, 15)}})
	click := selRowPoint(e, 0, 3)
	e.sel.MouseDown(&desktop.MouseEvent{PointEvent: event.PointEvent{Position: click}, Button: desktop.MouseButtonPrimary})
	e.sel.MouseUp(&desktop.MouseEvent{PointEvent: event.PointEvent{Position: click}, Button: desktop.MouseButtonPrimary})
	e.sel.Tapped(&event.PointEvent{Position: click})
	assert.Equal(t, 0, e.cursorRow, "the caret went to the old touch, not the click")
}
