package widget_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

// Space presses a button and leaves the focus on it; a click takes it away (#2329).
func TestButton_SpaceKeepsTheFocus(t *testing.T) {
	test.NewTempApp(t)
	presses := 0
	before, after := widget.NewEntry(), widget.NewEntry()
	button := widget.NewButton("Press", func() { presses++ })
	w := test.NewTempWindow(t, container.NewVBox(before, button, after))
	c := w.Canvas()
	c.Focus(before)
	c.FocusNext()
	require.Same(t, button, c.Focused())

	space := &event.KeyEvent{Name: event.KeySpace}
	for i := 1; i <= 2; i++ {
		c.Focused().TypedKey(space)
		assert.Equal(t, i, presses)
		require.Same(t, button, c.Focused(), "Space dropped the focus")
	}
	c.FocusNext()
	assert.Same(t, after, c.Focused())

	c.Focus(button)
	test.Tap(button)
	assert.Equal(t, 3, presses)
	assert.Nil(t, c.Focused(), "a click left the focus")

	c.Focus(button)
	button.SetOnTapped(func() { c.Focus(after) })
	c.Focused().TypedKey(space)
	assert.Same(t, after, c.Focused(), "the handler could not move the focus")
}

// A button that disables itself when Space presses it does not keep the focus.
func TestButton_SpaceThatDisablesIt(t *testing.T) {
	test.NewTempApp(t)
	var button *widget.Button
	button = widget.NewButton("Send", func() { button.Disable() })
	w := test.NewTempWindow(t, button)
	w.Canvas().Focus(button)
	w.Canvas().Focused().TypedKey(&event.KeyEvent{Name: event.KeySpace})
	assert.Nil(t, w.Canvas().Focused())
}
