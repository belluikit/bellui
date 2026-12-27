package common

import (
	"image/color"
	"runtime"
	"testing"
	"weak"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

// TestOffscreenLetsGoOfReplacedContent is #1074: content replaced while
// something in it was hidden is not held once the frame that shows the new
// content has walked it, although nothing draws after it.
func TestOffscreenLetsGoOfReplacedContent(t *testing.T) {
	test.NewTempApp(t)
	glow := canvas.NewRectangle(color.White)
	inner := container.NewStack(glow)
	inner.Hide()
	tabbed := canvas.NewRectangle(color.White)
	tabs := container.NewAppTabs(
		container.NewTabItem("Player", container.NewStack(tabbed)),
		container.NewTabItem("Library", widget.NewLabel("songs")),
	)
	c := walkedCanvas(container.NewVBox(container.NewPadded(inner), tabs))
	tabs.SelectIndex(1)
	c.Refresh(tabs)
	c.EnsureMinSize()
	for _, obj := range []core.CanvasObject{glow, tabbed} {
		require.True(t, c.isOffscreen(obj), "precondition: out of sight")
	}

	next := container.NewVBox(canvas.NewRectangle(color.Black))
	c.impl.(*markingCanvas).SetContent(next)
	c.SetContentTreeAndFocusMgr(next)
	c.EnsureMinSize() // the frame that shows next, and none after it
	c.MarkFullRepaint()

	w := weak.Make(glow)
	glow, inner = nil, nil
	runtime.GC()
	runtime.GC()
	assert.Nil(t, w.Value(), "the hidden object of the replaced content is still reachable")
	runtime.KeepAlive(c)
}

// TestOffscreenKeepsWhatIsStillInTheTree: an unselected tab's content is out of
// sight and not off the canvas, across walks, and so is a hidden object under
// it, and one elsewhere.
func TestOffscreenKeepsWhatIsStillInTheTree(t *testing.T) {
	test.NewTempApp(t)
	glow := canvas.NewRectangle(color.White)
	inner := container.NewStack(glow)
	inner.Hide()
	tabbed := canvas.NewRectangle(color.White)
	deep := canvas.NewRectangle(color.White)
	deepBox := container.NewStack(deep)
	tabs := container.NewAppTabs(
		container.NewTabItem("Player", container.NewVBox(tabbed, deepBox)),
		container.NewTabItem("Library", widget.NewLabel("songs")),
	)
	c := walkedCanvas(container.NewVBox(container.NewPadded(inner), tabs))
	deepBox.Hide()
	c.Refresh(deepBox)
	c.EnsureMinSize()
	tabs.SelectIndex(1)
	c.Refresh(tabs)
	c.EnsureMinSize()

	for range 3 {
		c.WalkTrees(nil, nil)
	}
	for _, obj := range []core.CanvasObject{glow, tabbed, deep} {
		assert.True(t, c.isOffscreen(obj), "dropped although still under the tree")
	}
	c.CheckDirtyAndClear()
	c.Refresh(tabbed)
	c.Refresh(deep)
	assert.False(t, c.IsDirty(), "a refresh on an unselected tab asked for a frame")
}
