package common

import (
	"image/color"
	"runtime"
	"testing"
	"weak"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/test"
)

// Content that leaves the canvas must not stay reachable from it. nodeMap
// only ever gained entries, so every object a window had drawn — every page
// a gallery-style app had shown, with all its data — stayed in memory for the
// window's lifetime.
func TestCanvas_nodeMapForgetsRemovedContent(t *testing.T) {
	test.NewTempApp(t)
	c := &Canvas{}
	c.Initialize(sizedCanvas{test.NewCanvas()}, func() {})

	old := canvas.NewRectangle(color.Gray16{Y: 1})
	c.SetContentTreeAndFocusMgr(container.NewVBox(old))
	c.WalkTrees(nil, nil)
	_, ok := c.nodeMap.Load(old)
	assert.True(t, ok, "precondition: the walked object is in nodeMap")

	c.SetContentTreeAndFocusMgr(container.NewVBox(canvas.NewRectangle(color.Gray16{Y: 2})))
	c.WalkTrees(nil, nil)
	c.MarkFullRepaint() // as the frame's paint takes the nodes queued for a region

	stale := 0
	c.nodeMap.Range(func(obj core.CanvasObject, _ *RenderCacheNode) bool {
		if obj == core.CanvasObject(old) {
			stale++
		}
		return true
	})
	assert.Zero(t, stale, "removed object is still in nodeMap")

	w := weak.Make(old)
	old = nil
	tree.Settle() // as the frame's layout pass does
	runtime.GC()
	runtime.GC()
	assert.Nil(t, w.Value(), "removed object is still reachable after GC")
	runtime.KeepAlive(c) // or the canvas, and all it holds, is collected with it
}

// sizedCanvas gives Canvas the SizeableCanvas it needs for the spatial index.
type sizedCanvas struct{ core.Canvas }

func (sizedCanvas) Resize(geo.Size)                  {}
func (sizedCanvas) MinSize() geo.Size                { return geo.NewSize(0, 0) }
func (c sizedCanvas) HeightForWidth(float32) float32 { return c.MinSize().Height }
func (sizedCanvas) Size() geo.Size                   { return geo.NewSize(100, 100) }
