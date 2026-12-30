package dagwidget

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

var _ event.EscapeHandler = (*DAGCanvas)(nil)

// TestEscapeThenTabKeepsTheCanvas is #423: the Escape that clears the
// selection does not free the next Tab, which moves through the elements
// again; the Escape after it does, and Tab then leaves the canvas.
func TestEscapeThenTabKeepsTheCanvas(t *testing.T) {
	c := fullCanvas(t)
	next := widget.NewEntry()
	w := test.NewTempWindow(t, container.NewVBox(c, next))
	cv := w.Canvas()
	cv.Focus(c)
	require.True(t, c.SelectNode("a"), "precondition: node a selected")

	test.PressKey(cv, event.KeyEscape, 0)
	_, selected := c.currentSelection()
	assert.False(t, selected, "Escape did not clear the selection")
	test.PressKey(cv, event.KeyTab, 0)
	assert.Equal(t, c, cv.Focused(), "Tab after the Escape that cleared the selection left the canvas")
	ref, selected := c.currentSelection()
	assert.True(t, selected, "Tab did not move through the elements")
	assert.Equal(t, fullOrder[0], ref)

	test.PressKey(cv, event.KeyEscape, 0)
	test.PressKey(cv, event.KeyEscape, 0)
	test.PressKey(cv, event.KeyTab, 0)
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
	cv.Focus(c)
	c.SelectNode("a")

	test.PressKey(cv, event.KeyEscape, 0)
	require.NotNil(t, cv.Overlays().Top(), "the first Escape closed the dialog while a node was selected")
	_, selected := c.currentSelection()
	assert.False(t, selected, "the first Escape did not clear the selection")
	test.PressKey(cv, event.KeyEscape, 0)
	assert.Nil(t, cv.Overlays().Top(), "the second Escape did not close the dialog")
}
