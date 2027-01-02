//go:build !no_glfw && !ci && !mobile && !wasm

package glfw

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/build"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
	"github.com/belluikit/glfw"
)

// Clicks on the password button show and hide the password with the focus in
// the field, and a click on another field hides it (#1952).
func TestWindow_PasswordButtonClicks(t *testing.T) {
	if onLoop(t, TestWindow_PasswordButtonClicks) {
		return
	}
	if build.IsWayland {
		t.Skip("simulated clicks need the pointer position")
	}
	bellui.SetCurrentApp(canvasApp{App: test.NewTempApp(t), d: d}) // the button asks the app for its canvas
	w := createWindow("Password")
	defer w.Close()
	// The field also hides its password when the window loses the system's focus.
	// That can go to another app at any time, and then every later click was off
	// by one (#2330). This test is about the clicks, and
	// TestWindow_FocusLossHidesPassword about the focus.
	inLoop(func() {
		w.viewport.SetFocusCallback(func(_ *glfw.Window, focused bool) { t.Log("left out: the system's focus,", focused) })
	})
	password, other := widget.NewPasswordEntry(), widget.NewEntry()
	password.SetText("secret")
	w.SetContent(container.NewVBox(password, other))
	w.Resize(geo.NewSize(300, 200))
	inLoop(w.window.Show) // a canvas knows its objects once it is drawn
	over := after(5 * time.Second)
	turnLoop(func() bool { return d.CanvasForObject(password.ActionItem()) != nil || over() })
	require.NotNil(t, d.CanvasForObject(password.ActionItem()), "the window was not drawn")

	click := func(o core.CanvasObject) {
		pos := d.AbsolutePositionForObject(o).AddXY(o.Size().Width/2, o.Size().Height/2)
		inLoop(func() {
			w.window.mouseMoved(w.viewport, float64(pos.X), float64(pos.Y))
			w.window.mouseClicked(w.viewport, glfw.MouseButton1, glfw.Press, 0)
			w.window.mouseClicked(w.viewport, glfw.MouseButton1, glfw.Release, 0)
		})
		pause(d.DoubleTapDelay()) // so that two clicks are not a double click
	}
	state := func() (hidden bool, focused event.Focusable) {
		inLoop(func() { hidden, focused = password.Password(), w.window.canvas.Focused() })
		return hidden, focused
	}
	for i, hide := range []bool{false, true, false} {
		click(password.ActionItem())
		hidden, focused := state()
		assert.Equal(t, hide, hidden, "click %d", i+1)
		assert.True(t, focused == password, "click %d", i+1)
	}
	click(other)
	hidden, focused := state()
	assert.True(t, hidden, "hidden by the click on the other field")
	assert.True(t, focused == other)
}
