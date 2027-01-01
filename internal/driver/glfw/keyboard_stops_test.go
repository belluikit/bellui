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
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
	"github.com/belluikit/glfw"
)

// The keys of a real window reach the widgets that had no stop for Tab (#2335).
func TestWindow_KeyboardStops(t *testing.T) {
	if onLoop(t, TestWindow_KeyboardStops) {
		return
	}
	bellui.SetCurrentApp(canvasApp{App: test.NewTempApp(t), d: d})
	w := createWindow("Keyboard stops")
	defer w.Close()
	did := ""
	log := func(s string) func() { return func() { did += s } }

	fab := widget.NewFAB(theme.HomeIcon(), log("fab "))
	chip := widget.NewChip("Chip", log("chip "))
	split := widget.NewSplitButton("Split", log("split "), []*bellui.MenuItem{bellui.NewMenuItem("Item", log("item "))})
	group := widget.NewChipGroup([]string{"One", "Two"}, true, func(s []string) { did += s[len(s)-1] + " " })
	wheel := widget.NewWheelPicker([]core.CanvasObject{widget.NewLabel("A"), widget.NewLabel("B"), widget.NewLabel("C")}, nil)
	wheel.SetVisibleItems(3)
	w.SetContent(container.NewVBox(container.NewHBox(fab), container.NewHBox(chip), container.NewHBox(split), group, wheel))
	w.Resize(geo.NewSize(400, 500))
	// Another app in front must not take the focus from the window during the test.
	inLoop(func() { w.viewport.SetFocusCallback(nil) })
	inLoop(w.window.Show)
	over := after(5 * time.Second)
	turnLoop(func() bool { return d.CanvasForObject(wheel) != nil || over() })
	require.NotNil(t, d.CanvasForObject(wheel), "the window was not drawn")

	key := func(k glfw.Key) (f event.Focusable) {
		inLoop(func() {
			w.window.keyPressed(w.viewport, k, 0, glfw.Press, 0)
			w.window.keyPressed(w.viewport, k, 0, glfw.Release, 0)
			f = w.window.canvas.Focused()
		})
		return f
	}

	assert.True(t, key(glfw.KeyTab) == event.Focusable(fab))
	assert.True(t, key(glfw.KeySpace) == event.Focusable(fab))
	assert.True(t, key(glfw.KeyTab) == event.Focusable(chip))
	key(glfw.KeySpace)
	assert.True(t, key(glfw.KeyTab) == event.Focusable(split))
	key(glfw.KeySpace)
	key(glfw.KeyDown) // opens the menu
	key(glfw.KeyDown)
	assert.True(t, key(glfw.KeySpace) == event.Focusable(split), "the focus is not back from the menu")
	one := key(glfw.KeyTab)
	key(glfw.KeySpace)
	two := key(glfw.KeyRight)
	assert.True(t, one != two)
	key(glfw.KeySpace)
	assert.Equal(t, "fab chip split item One Two ", did)
	assert.True(t, key(glfw.KeyTab) == event.Focusable(wheel))
	key(glfw.KeyDown)
	key(glfw.KeyDown)
	over = after(5 * time.Second)
	turnLoop(func() bool { return wheel.Selected() == 2 || over() })
	assert.Equal(t, 2, wheel.Selected(), "two keys while it spins are two items")
}
