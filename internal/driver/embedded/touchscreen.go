package embedded

import (
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal"
	intdriver "github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/driver/common"
	"github.com/belluikit/bellui/v2/internal/memcanvas"
	"github.com/belluikit/bellui/v2/internal/tree"

	"github.com/belluikit/bellui/v2/driver/software"
)

type touchCanvas struct {
	software.WindowlessCanvas
	common.TouchHandler
	trees   func() []core.CanvasObject
	layOut  func() bool
	current func() bool // whether its window is the one shown
	// dirty is set when something changed since the last frame. The loop draws
	// after input in any case, and after a queued function only if this is set
	// (#2236).
	dirty bool
}

// SetDirty asks for a frame. What changes an object calls it.
func (c *touchCanvas) SetDirty() { c.dirty = true }

// Refresh asks for a frame, unless what holds obj is hidden: the frame that
// shows it draws obj too. It does for a hidden obj, as a widget that is being
// hidden comes here.
func (c *touchCanvas) Refresh(obj core.CanvasObject) {
	if !tree.Covered(obj) {
		c.SetDirty()
	}
}

func (c *touchCanvas) SetContent(content core.CanvasObject) {
	c.WindowlessCanvas.SetContent(content)
	c.SetDirty()
}

func (c *touchCanvas) Resize(size geo.Size) {
	c.WindowlessCanvas.Resize(size)
	c.SetDirty()
}

func (c *touchCanvas) SetScale(scale float32) {
	c.WindowlessCanvas.SetScale(scale)
	c.SetDirty()
}

// OnScreen reports whether the canvas is the one shown: see tree.InSight.
func (c *touchCanvas) OnScreen() bool { return c.current == nil || c.current() }

// ObjectTrees returns the content and the overlays.
func (c *touchCanvas) ObjectTrees() []core.CanvasObject { return c.trees() }

// EnsureMinSize brings what changed up to date, and lays out what holds it.
func (c *touchCanvas) EnsureMinSize() bool { return c.layOut() }

func newTouchCanvas() *touchCanvas {
	inner := software.NewCanvas().(*memcanvas.Canvas)
	inner.FixedSize = true // it is as large as the screen
	ret := &touchCanvas{WindowlessCanvas: inner, trees: inner.ObjectTrees, layOut: inner.EnsureMinSize}
	inner.WrappedBy(ret)
	inner.Overlays().(*internal.OverlayStack).OnChange = ret.SetDirty
	ret.InitTouchHandler(&embeddedFinder{canvas: ret})
	ret.LongPressCallback = func(wid event.LongPressable, ev *event.PointEvent) {
		wid.LongPressed(ev)
	}
	return ret
}

// embeddedFinder adapts the embedded canvas to the ObjectFinder interface.
type embeddedFinder struct {
	canvas *touchCanvas
}

func (f *embeddedFinder) FindObjectAtPositionMatching(pos geo.Position, test func(core.CanvasObject) bool) (core.CanvasObject, geo.Position, int) {
	return intdriver.FindObjectAtPositionMatching(pos, test, f.canvas.Overlays().List(), nil, f.canvas.Content())
}

func (f *embeddedFinder) FindEnabledObjectAtPositionMatching(pos geo.Position, test func(core.CanvasObject) bool) (core.CanvasObject, geo.Position, int, bool) {
	return intdriver.FindEnabledObjectAtPositionMatching(pos, test, f.canvas.Overlays().List(), nil, f.canvas.Content())
}

func (f *embeddedFinder) CanvasForTouch() core.Canvas {
	return f.canvas // as Window.Canvas and CanvasForObject give it
}
