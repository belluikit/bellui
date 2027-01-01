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
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
	"github.com/belluikit/glfw"
)

// A click on an icon button drops the focus, whether the button stands alone and
// takes the focus itself or is a part of a bar. In a tree's row it leaves the
// tree its focus (#2136).
func TestWindow_IconButtonClicksAndFocus(t *testing.T) {
	if onLoop(t, TestWindow_IconButtonClicksAndFocus) {
		return
	}
	if build.IsWayland {
		t.Skip("simulated clicks need the pointer position")
	}
	bellui.SetCurrentApp(canvasApp{App: test.NewTempApp(t), d: d})
	w := createWindow("Icon buttons")
	defer w.Close()
	taps := 0
	tapped := func() { taps++ }
	entry := widget.NewEntry()
	button := widget.NewIconButton(theme.HomeIcon(), tapped)
	bar := widget.NewTopAppBar("Bar", theme.MenuIcon(), tapped)
	w.SetContent(container.NewVBox(entry, container.NewHBox(button), bar))
	w.Resize(geo.NewSize(400, 300))
	inLoop(w.window.Show) // a canvas knows its objects once it is drawn
	over := after(5 * time.Second)
	turnLoop(func() bool { return d.CanvasForObject(button) != nil || over() })
	require.NotNil(t, d.CanvasForObject(button), "the window was not drawn")

	click := func(pos geo.Position) {
		inLoop(func() {
			w.window.mouseMoved(w.viewport, float64(pos.X), float64(pos.Y))
			w.window.mouseClicked(w.viewport, glfw.MouseButton1, glfw.Press, 0)
			w.window.mouseClicked(w.viewport, glfw.MouseButton1, glfw.Release, 0)
		})
		pause(d.DoubleTapDelay())
	}
	middle := func(o core.CanvasObject) geo.Position {
		return d.AbsolutePositionForObject(o).AddXY(o.Size().Width/2, o.Size().Height/2)
	}
	focused := func() (f event.Focusable) {
		inLoop(func() { f = w.window.canvas.Focused() })
		return f
	}

	inLoop(func() { w.window.canvas.Focus(entry) })
	click(middle(button))
	assert.Equal(t, 1, taps)
	assert.Nil(t, focused(), "a click on the button left the focus in the entry")

	inLoop(func() { w.window.canvas.Focus(entry) })
	nav := d.AbsolutePositionForObject(bar).AddXY(28, bar.Size().Height/2)
	click(nav)
	assert.Equal(t, 2, taps, "the click missed the bar's button")
	assert.Nil(t, focused(), "a click on the bar's button left the focus in the entry")

	inLoop(func() {
		w.window.canvas.Focus(entry)
		w.window.canvas.FocusNext()
	})
	require.True(t, focused() == button)
	inLoop(func() {
		w.window.keyPressed(w.viewport, glfw.KeySpace, 0, glfw.Press, 0)
		w.window.keyPressed(w.viewport, glfw.KeySpace, 0, glfw.Release, 0)
	})
	assert.Equal(t, 3, taps)
	assert.True(t, focused() == button)
}
