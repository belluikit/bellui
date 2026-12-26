//go:build accessibility && !wasm

package mobile

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/container"
	"github.com/belluikit/bellui/event"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/widget"
)

// cursorLabels lists the elements the reader's cursor is sent to, and checks
// that each is the focused one too.
func cursorLabels(t *testing.T, w *window) []string {
	t.Helper()
	nodes, _ := w.mobileA11yGather()
	var labels []string
	for _, n := range nodes {
		if n.flags&mobileA11yFlagCursor != 0 {
			assert.NotZero(t, n.flags&mobileA11yFlagFocused, "%q", n.label)
			labels = append(labels, n.label)
		}
	}
	return labels
}

func pressLabelled(t *testing.T, w *window, label string) {
	t.Helper()
	nodes, _ := w.mobileA11yGather()
	mobileA11yDispatchOnMain(nodeLabelled(t, nodes, label).handle, mobileA11yActionActivate)
}

// A calendar has the focus as a whole and names the day or year its cursor is
// on. The flat list has no element for the calendar, so the day has to carry
// the focus, or a screen reader is told of none (#2113).
func TestMobileA11yCursor_Calendar(t *testing.T) {
	w := d.CreateWindow("a11ycursor").(*window) // the driver a widget finds its canvas through
	t.Cleanup(func() {
		mobileA11yForgetWindow(w)
		bellui.DoAndWait(w.Close)
	})
	dp := widget.NewDatePicker(time.Date(2026, time.June, 15, 0, 0, 0, 0, time.UTC), nil)
	w.SetContent(container.NewVBox(dp, widget.NewEntry()))
	w.canvas.Resize(geo.NewSize(400, 700))

	assert.Empty(t, cursorLabels(t, w), "nothing has the focus")

	pressLabelled(t, w, "June 2026")
	assert.Equal(t, []string{"2026"}, cursorLabels(t, w))
	pressLabelled(t, w, "2027")
	assert.Equal(t, []string{"06/15/2027"}, cursorLabels(t, w))

	require.Equal(t, event.Focusable(dp), w.canvas.Focused())
	dp.TypedKey(&event.KeyEvent{Name: event.KeyRight})
	assert.Equal(t, []string{"06/16/2027"}, cursorLabels(t, w))

	w.canvas.Unfocus()
	assert.Empty(t, cursorLabels(t, w))
	w.canvas.Focus(dp)
	assert.Len(t, cursorLabels(t, w), 1, "the focus is new, wherever the cursor was before")
}

// A focused widget that names no part keeps the focus on itself, and the
// reader's cursor is not sent to it.
func TestMobileA11yCursor_OrdinaryFocus(t *testing.T) {
	w := newA11yTestWindow(t)
	entry, button := widget.NewEntry(), widget.NewButton("Send", nil)
	entry.PlaceHolder = "Name"
	w.SetContent(container.NewVBox(entry, button))
	w.canvas.Resize(geo.NewSize(400, 300))

	for _, f := range []event.Focusable{entry, button} {
		w.canvas.Focus(f)
		assert.Empty(t, cursorLabels(t, w))
		nodes, _ := w.mobileA11yGather()
		focused := 0
		for _, n := range nodes {
			if n.flags&mobileA11yFlagFocused != 0 {
				focused++
			}
		}
		assert.Equal(t, 1, focused, "%T", f)
	}
}

// Scrolled out of sight and back, the part the cursor is on has not moved: a
// reader that has gone on to another element is left there. The next key moves
// the cursor, and the reader follows again.
func TestMobileA11yCursor_ScrolledBack(t *testing.T) {
	w := d.CreateWindow("a11ycursor").(*window)
	t.Cleanup(func() {
		mobileA11yForgetWindow(w)
		bellui.DoAndWait(w.Close)
	})
	dp := widget.NewDatePicker(time.Date(2026, time.June, 15, 0, 0, 0, 0, time.UTC), nil)
	w.SetContent(container.NewVBox(dp))
	w.canvas.Resize(geo.NewSize(400, 700))
	pressLabelled(t, w, "June 2026")
	require.Equal(t, []string{"2026"}, cursorLabels(t, w))
	require.Equal(t, []string{"2026"}, cursorLabels(t, w), "and it keeps the mark")

	scroll := func(from string, action int) {
		nodes, _ := w.mobileA11yGather()
		mobileA11yDispatchOnMain(nodeLabelled(t, nodes, from).handle, action)
	}
	scroll("2026", mobileA11yActionScrollForward)
	nodes, _ := w.mobileA11yGather()
	for _, n := range nodes {
		require.NotEqual(t, "2026", n.label, "out of sight")
	}
	scroll(nodes[len(nodes)-1].label, mobileA11yActionScrollBackward)
	nodes, _ = w.mobileA11yGather()
	assert.NotZero(t, nodeLabelled(t, nodes, "2026").flags&mobileA11yFlagFocused, "it still has the focus")
	assert.Empty(t, cursorLabels(t, w))

	dp.TypedKey(&event.KeyEvent{Name: event.KeyRight})
	assert.Equal(t, []string{"2027"}, cursorLabels(t, w))
}
