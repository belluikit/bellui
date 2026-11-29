package dagwidget

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/container"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/event"
	intdriver "github.com/belluikit/bellui/internal/driver"
	"github.com/belluikit/bellui/test"
	"github.com/belluikit/bellui/widget"
)

var _ event.EscapeHandler = (*DAGCanvas)(nil)

// pressKey delivers a key press to c's focused widget the way the desktop
// window does (glfw processKeyPressed): the Escape-then-Tab way out first,
// then Escape's default meaning, then TypedKey.
func pressKey(c core.Canvas, way *intdriver.TabEscape, key event.KeyName) {
	focuser := c.(intdriver.TabFocuser)
	if way.MoveTabFocus(focuser, key, 0) {
		return
	}
	if key == event.KeyEscape {
		if intdriver.HandleEscape(c) {
			return
		}
		way.EscapeNotConsumed(c.Focused())
	}
	if f := c.Focused(); f != nil {
		f.TypedKey(&event.KeyEvent{Name: key})
	}
}

// TestEscapeThenTabKeepsTheCanvas is #423: the Escape that clears the
// selection does not free the next Tab, which moves through the elements
// again; the Escape after it does, and Tab then leaves the canvas.
func TestEscapeThenTabKeepsTheCanvas(t *testing.T) {
	c := fullCanvas(t)
	next := widget.NewEntry()
	w := test.NewTempWindow(t, container.NewVBox(c, next))
	cv := w.Canvas()
	var way intdriver.TabEscape
	cv.Focus(c)
	require.True(t, c.SelectNode("a"), "precondition: node a selected")

	pressKey(cv, &way, event.KeyEscape)
	_, selected := c.currentSelection()
	assert.False(t, selected, "Escape did not clear the selection")
	pressKey(cv, &way, event.KeyTab)
	assert.Equal(t, c, cv.Focused(), "Tab after the Escape that cleared the selection left the canvas")
	ref, selected := c.currentSelection()
	assert.True(t, selected, "Tab did not move through the elements")
	assert.Equal(t, fullOrder[0], ref)

	pressKey(cv, &way, event.KeyEscape)
	pressKey(cv, &way, event.KeyEscape)
	pressKey(cv, &way, event.KeyTab)
	assert.Equal(t, next, cv.Focused(), "Tab after an Escape with nothing selected did not leave the canvas")
}

// TestHandlesEscape: the canvas claims Escape only while something is
// selected, and never while disabled.
func TestHandlesEscape(t *testing.T) {
	c := fullCanvas(t)
	assert.False(t, c.HandlesEscape(), "nothing selected")
	c.SelectNode("a")
	assert.True(t, c.HandlesEscape(), "a node selected")
	c.Disable()
	assert.False(t, c.HandlesEscape(), "a disabled canvas ignores keys")
}

// TestEscapeInDialogClearsSelectionFirst is the side effect the owner accepted
// on #423: in a dialog, the first Escape clears the selection and leaves the
// dialog open; the next one closes it. The dialog is a modal pop-up, which is
// what every canvas dialog is: package dialog would pull its Linux portal
// dependencies into this module's go.sum.
func TestEscapeInDialogClearsSelectionFirst(t *testing.T) {
	c := fullCanvas(t)
	w := test.NewTempWindow(t, widget.NewLabel("behind"))
	cv := w.Canvas()
	widget.NewModalPopUp(c, cv).Show()
	require.NotNil(t, cv.Overlays().Top(), "precondition: the dialog is open")
	var way intdriver.TabEscape
	cv.Focus(c)
	c.SelectNode("a")

	pressKey(cv, &way, event.KeyEscape)
	require.NotNil(t, cv.Overlays().Top(), "the first Escape closed the dialog while a node was selected")
	_, selected := c.currentSelection()
	assert.False(t, selected, "the first Escape did not clear the selection")
	pressKey(cv, &way, event.KeyEscape)
	assert.Nil(t, cv.Overlays().Top(), "the second Escape did not close the dialog")
}
