//go:build !wasm

package mobile

import (
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	belluicanvas "github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/widget"
)

// A refresh of an object no walk has placed asks for no frame on mobile, as
// on desktop (#1703). Mobile's CanvasForObject returned the current window for
// any object, so canvas.Refresh reached this canvas for widgets in no window:
// a player's hidden transport controls, updated 10 times a second while a
// song played, repainted the window each time (belluikit/player#934). Placed
// objects still ask for one. A widget shown before any walk placed it gets its
// frame from paintgen: Test_mobileDriver_ShownWidgetGetsAFrame.
func TestRefreshOfAnObjectInNoWindowAsksForNoFrame(t *testing.T) {
	placed := belluicanvas.NewRectangle(color.Black)
	content := container.NewVBox(placed)

	c := newCanvas(bellui.CurrentDevice()).(*canvas)
	c.SetContent(content)
	c.Resize(geo.NewSize(100, 100))
	c.EnsureMinSize() // the walk that registers what it visits

	// a widget kept up to date off screen: made, refreshed, in no tree
	detached := widget.NewSlider(0, 1)

	// canvas.Refresh reaches the canvas through this interface on mobile
	var asked core.Canvas = c
	dirtyAfter := func(refresh func()) (dirty bool) {
		bellui.DoAndWait(func() {
			c.CheckDirtyAndClear()
			refresh()
			dirty = c.IsDirty()
		})
		return dirty
	}

	require.True(t, dirtyAfter(func() { asked.Refresh(placed) }),
		"a placed object's refresh asks for a frame (the test's own control)")

	checked := 0
	for range 3 {
		detached.Value += 0.1
		assert.False(t, dirtyAfter(func() { asked.Refresh(detached) }),
			"a refresh of an object in no window marked the canvas dirty")
		checked++
	}

	// once a walk places it, its refreshes ask for frames again
	bellui.DoAndWait(func() { content.Add(detached) })
	c.EnsureMinSize()
	assert.True(t, dirtyAfter(func() { asked.Refresh(detached) }),
		"an object placed since asks for a frame")
	t.Logf("%d detached refreshes checked", checked)
}
