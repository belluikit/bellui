//go:build mobile && (!windows || !ci) && !wasm

package mobile

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/driver/mobile/event/lifecycle"
	"github.com/belluikit/bellui/v2/widget"
)

// passwordWindow is a window of the shared test driver with a password field
// above another field. tap touches the middle of an object.
func passwordWindow(t *testing.T) (w *window, password, other *widget.Entry, tap func(core.CanvasObject)) {
	t.Helper()
	w = d.CreateWindow("password").(*window)
	t.Cleanup(func() { bellui.DoAndWait(w.Close) }) // a pending double tap walks the window there
	password, other = widget.NewPasswordEntry(), widget.NewEntry()
	password.SetText("secret")
	w.SetContent(container.NewVBox(password, other))
	w.canvas.Resize(geo.NewSize(300, 200))
	tap = func(o core.CanvasObject) {
		pos := bellui.CurrentApp().Driver().AbsolutePositionForObject(o).AddXY(o.Size().Width/2, o.Size().Height/2)
		w.canvas.TapDown(pos, 0)
		lprTapUp(w.canvas, pos)
	}
	return w, password, other, tap
}

// A touch on the button shows the password, a second hides it, and a touch on
// another field hides it as well (#1952).
func Test_canvas_PasswordHidesWhenTheFieldIsLeft(t *testing.T) {
	w, password, other, tap := passwordWindow(t)
	waitAndCheck(1, func() {
		tap(password)
		assert.Equal(t, password, w.canvas.Focused())
		tap(password.ActionItem())
		assert.False(t, password.Password(), "shown")
		assert.Equal(t, password, w.canvas.Focused(), "the button leaves the focus in the field")
		tap(password.ActionItem())
		assert.True(t, password.Password(), "hidden by the button")
		tap(password.ActionItem())
		assert.False(t, password.Password(), "shown again")
		tap(other)
		assert.True(t, password.Password(), "hidden by leaving")
		assert.Equal(t, other, w.canvas.Focused())
	})
}

// The focused widget isn't told that the app leaves the screen, and iOS keeps
// the last frame for the app switcher.
func Test_mobileDriver_PasswordHidesInTheBackground(t *testing.T) {
	w, password, _, tap := passwordWindow(t)
	waitAndCheck(1, func() {
		tap(password.ActionItem())
		assert.False(t, password.Password(), "shown")
		(&driver{app: silentApp{}}).handleLifecycle(
			lifecycle.Event{From: lifecycle.StageFocused, To: lifecycle.StageVisible}, w)
		assert.True(t, password.Password(), "hidden")
		assert.Equal(t, password, w.canvas.Focused(), "the field keeps the focus")
	})
}

// A field taken out with the window's content hides its password too.
func Test_canvas_PasswordHidesWithReplacedContent(t *testing.T) {
	w, password, _, tap := passwordWindow(t)
	waitAndCheck(1, func() {
		tap(password.ActionItem())
		assert.False(t, password.Password(), "shown")
		w.SetContent(widget.NewLabel("next"))
		assert.True(t, password.Password(), "hidden")
	})
}
