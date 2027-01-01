//go:build !no_glfw && !mobile

// No !ci, like scroll_gesture_test.go: the touch path needs no GLFW window.

package glfw

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

// canvasApp is the test app with a driver that places the window's objects on
// its canvas. The test driver knows only its own windows, so an Entry asking it
// for its canvas, to take the focus there, would find none.
type canvasApp struct {
	bellui.App
	d bellui.Driver
}

func (a canvasApp) Driver() bellui.Driver { return a.d }

type canvasDriver struct {
	bellui.Driver
	c    core.Canvas
	objs []core.CanvasObject
}

// CanvasForObject is the canvas for the window's own objects alone. Answering
// it for every object gave this canvas to what another test had left running,
// on another goroutine.
func (d canvasDriver) CanvasForObject(o core.CanvasObject) core.Canvas {
	if slices.Contains(d.objs, o) {
		return d.c
	}
	return nil
}

// touchEntryWindow is a window holding a multi-line Entry, with the touch
// handler set up as the first contact would set it up. The hold-fire timer is
// switched off: these taps are quick.
func touchEntryWindow(t *testing.T, other core.CanvasObject) (*window, *widget.Entry) {
	t.Helper()
	a := test.NewTempApp(t)
	e := widget.NewMultiLineEntry()
	e.SetText("one two three four five six seven eight nine ten\nsecond row")
	objs := []core.CanvasObject{e}
	if other != nil {
		objs = append(objs, other)
	}
	w := keyWindow(objs...)
	w.canvas.Resize(geo.NewSize(400, 300))
	bellui.SetCurrentApp(canvasApp{App: a, d: canvasDriver{Driver: a.Driver(), c: w.canvas, objs: objs}})
	w.ensureTouchHandler()
	w.touch.LongPressCallback = nil
	afterTest(t, w.touch.CancelPendingTap) // a tap waits for a second one past the test's end
	return w, e
}

// tap is one quick touch at pos, through the desktop touch path.
func (w *window) tap(pos geo.Position) {
	w.handleTouch(1, touchBegin, pos)
	w.handleTouch(1, touchEnd, pos)
}

// inFirstRow is a point in the middle of the Entry's first row.
func inFirstRow(e *widget.Entry) geo.Position {
	return e.Position().AddXY(e.Size().Width/2, 20)
}

// A tap on a focused Entry leaves it focused, with or without a selection
// under the finger (#1614). With a selection, the hit object is the Entry's
// selection layer, which passes the touch to the Entry; it took the tap for
// one away from the focused widget, and the release unfocused the Entry.
func TestWindow_TouchTapKeepsEntryFocused(t *testing.T) {
	if onLoop(t, TestWindow_TouchTapKeepsEntryFocused) {
		return
	}
	for _, selected := range []bool{false, true} {
		name := "no selection"
		if selected {
			name = "in a selection"
		}
		runOnLoop(t, name, func(t *testing.T) {
			w, e := touchEntryWindow(t, nil)
			w.canvas.Focus(e)
			if selected {
				e.TypedShortcut(&bellui.ShortcutSelectAll{})
				require.NotEmpty(t, e.SelectedText())
			}
			require.True(t, w.canvas.Focused() == event.Focusable(e))

			w.tap(inFirstRow(e))

			assert.Truef(t, w.canvas.Focused() == event.Focusable(e), "the tap kept the Entry focused: %T is", w.canvas.Focused())
		})
	}
}

// A tap on an Entry that isn't focused focuses it, as a click does, with or
// without a selection of its own under the finger, and takes the focus from
// the widget that had it.
func TestWindow_TouchTapFocusesEntry(t *testing.T) {
	if onLoop(t, TestWindow_TouchTapFocusesEntry) {
		return
	}
	for _, selected := range []bool{false, true} {
		name := "no selection"
		if selected {
			name = "in a selection"
		}
		runOnLoop(t, name, func(t *testing.T) {
			other := widget.NewEntry()
			w, e := touchEntryWindow(t, other)
			if selected {
				w.canvas.Focus(e)
				e.TypedShortcut(&bellui.ShortcutSelectAll{})
				require.NotEmpty(t, e.SelectedText())
			}
			w.canvas.Focus(other)
			require.True(t, w.canvas.Focused() == event.Focusable(other))

			w.tap(inFirstRow(e))

			assert.Truef(t, w.canvas.Focused() == event.Focusable(e), "the tap focused the Entry: %T is", w.canvas.Focused())
		})
	}
}
