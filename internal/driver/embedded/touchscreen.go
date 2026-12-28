package embedded

import (
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	intdriver "github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/driver/common"
	"github.com/belluikit/bellui/v2/internal/memcanvas"

	"github.com/belluikit/bellui/v2/driver/software"
)

type touchCanvas struct {
	software.WindowlessCanvas
	common.TouchHandler
	trees   func() []core.CanvasObject
	current func() bool // whether its window is the one shown
}

// OnScreen reports whether the canvas is the one shown: see tree.InSight.
func (c *touchCanvas) OnScreen() bool { return c.current == nil || c.current() }

// ObjectTrees returns the content and the overlays.
func (c *touchCanvas) ObjectTrees() []core.CanvasObject { return c.trees() }

func newTouchCanvas() *touchCanvas {
	inner := software.NewCanvas().(*memcanvas.Canvas)
	ret := &touchCanvas{WindowlessCanvas: inner, trees: inner.ObjectTrees}
	inner.WrappedBy(ret)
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
