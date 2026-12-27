//go:build wasm && v2web

package glfw

import (
	"math"
	"syscall/js"

	"github.com/belluikit/webgpu/wgpu"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/event"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/internal"
	"github.com/belluikit/bellui/internal/driver/common"
	"github.com/belluikit/bellui/internal/gpu"
	"github.com/belluikit/bellui/internal/painter/webgpu"
)

// popSurface is the page element a canvas's pop-ups are shown on when they
// don't fit in the canvas. They stay in the canvas's tree and in its
// coordinates; only the painting and the pointer go through the element.
type popSurface struct {
	el      js.Value
	painter gpu.Painter
	remove  func()
	pos     geo.Position
	size    geo.Size
}

func (c *glCanvas) v2Window() *window {
	w, _ := c.context.(*window)
	if w == nil || !w.host.Truthy() || !webgpu.ShareGPU {
		return nil
	}
	return w
}

// PopUpsCoverPage tells a dialog to dim and centre in the page.
func (c *glCanvas) PopUpsCoverPage() bool { return c.v2Window() != nil }

// v2PageArea is the part of the page in view, in the canvas's coordinates.
func (c *glCanvas) v2PageArea() (geo.Position, geo.Size, bool) {
	w := c.v2Window()
	if w == nil {
		return geo.Position{}, geo.Size{}, false
	}
	x, y := w.v2Origin()
	k := c.v2CSS()
	g := js.Global()
	return geo.NewPos(-float32(x)/k, -float32(y)/k),
		geo.NewSize(float32(g.Get("innerWidth").Float())/k, float32(g.Get("innerHeight").Float())/k), true
}

// v2CSS is how many of the page's pixels one of the canvas's units takes.
func (c *glCanvas) v2CSS() float32 {
	return c.Scale() / float32(js.Global().Get("devicePixelRatio").Float())
}

// v2PopUpBounds is where the open pop-ups draw, shadows included, in whole
// screen pixels and within the page in view.
func (c *glCanvas) v2PopUpBounds() (pos geo.Position, size geo.Size) {
	x0, y0, x1, y1 := float32(math.MaxFloat32), float32(math.MaxFloat32), float32(-math.MaxFloat32), float32(-math.MaxFloat32)
	clips := &internal.ClipStack{}
	c.WalkOverlayTrees(func(node *common.RenderCacheNode, _ geo.Position) {
		o, wt := node.Obj(), node.WorldTransform()
		if common.PaintClips(node).Rect {
			clips.Push(common.WorldBox(wt, o.Size()))
		}
		switch o.(type) {
		case core.Widget, *bellui.Container:
			return
		}
		p, s := common.PaintBoundsAt(o, wt)
		a, b := p, p.AddXY(s.Width, s.Height)
		if top := clips.Top(); top != nil {
			cp, cs := top.Rect()
			a = geo.NewPos(max(a.X, cp.X), max(a.Y, cp.Y))
			b = geo.NewPos(min(b.X, cp.X+cs.Width), min(b.Y, cp.Y+cs.Height))
		}
		if b.X > a.X && b.Y > a.Y {
			x0, y0, x1, y1 = min(x0, a.X), min(y0, a.Y), max(x1, b.X), max(y1, b.Y)
		}
	}, func(node *common.RenderCacheNode, _ geo.Position) {
		if common.PaintClips(node).Rect {
			clips.Pop()
		}
	})
	ap, as, _ := c.v2PageArea()
	x0, y0, x1, y1 = max(x0, ap.X), max(y0, ap.Y), min(x1, ap.X+as.Width), min(y1, ap.Y+as.Height)
	if x1 <= x0 || y1 <= y0 {
		return geo.Position{}, geo.Size{}
	}
	k := float64(c.Scale() * c.texScale) // out to whole pixels of the screen
	fl := func(v float32) float32 { return float32(math.Floor(float64(v)*k+.01) / k) }
	up := func(v float32) float32 { return float32(math.Ceil(float64(v)*k-.01) / k) }
	pos = geo.NewPos(fl(x0), fl(y0))
	return pos, geo.NewSize(up(x1)-pos.X, up(y1)-pos.Y)
}

// v2PaintPopUps paints the pop-ups on an element of their own when they reach
// outside the canvas, and reports whether it did.
func (c *glCanvas) v2PaintPopUps(walk *glPaintWalk) bool {
	w := c.v2Window()
	if w == nil {
		return false
	}
	pos, size := c.v2PopUpBounds()
	fits := pos.X >= 0 && pos.Y >= 0 && pos.X+size.Width <= c.Size().Width && pos.Y+size.Height <= c.Size().Height
	if size.IsZero() || fits {
		w.v2DropPopUp()
		return false
	}
	began := js.Global().Get("performance").Call("now")
	fresh := w.v2pop == nil
	if fresh {
		el := js.Global().Get("document").Call("createElement", "canvas")
		el.Set("popover", "manual") // the browser's top layer: above everything, clipped by nothing
		el.Get("dataset").Set("bellui", w.host.Get("id"))
		el.Get("style").Set("cssText", "position:fixed;inset:auto;margin:0;padding:0;border:0;background:transparent;display:block;overflow:hidden;outline:none")
		w.v2pop = &popSurface{el: el, remove: w.viewport.AddExtra(el)}
		w.listenForTouches(el)
	}
	p := w.v2pop
	pw, ph := int(size.Width*c.Scale()*c.texScale+.5), int(size.Height*c.Scale()*c.texScale+.5)
	ox, oy := w.v2Origin()
	k := c.v2CSS()
	st := p.el.Get("style")
	px := func(name string, v float64) { st.Set(name, js.Global().Get("String").Invoke(v).String()+"px") }
	px("left", ox+float64(pos.X*k))
	px("top", oy+float64(pos.Y*k))
	if p.size != size {
		px("width", float64(size.Width*k))
		px("height", float64(size.Height*k))
		p.el.Set("width", pw)
		p.el.Set("height", ph)
	}
	p.pos, p.size = pos, size
	base := c.Painter()
	if fresh {
		js.Global().Get("document").Get("body").Call("appendChild", p.el)
		p.el.Call("showPopover")
		p.painter = webgpu.NewPopUpPainter(base, &wgpu.SurfaceDescriptor{Canvas: p.el})
	}
	p.painter.SetFrameBufferScale(c.texScale)
	p.painter.SetOutputSize(pw, ph)
	webgpu.SizePopUpPainter(p.painter, size)
	p.painter.Clear()
	if !gpu.FrameOpen(p.painter) {
		return true
	}
	c.SetPainter(p.painter)
	pop := &glPaintWalk{
		c: c, clips: &internal.ClipStack{}, size: size, canvasPixW: pw, canvasPixH: ph,
		// As inside a boundary's texture: everything counts from pos.
		bStack: []boundaryEntry{{wasDirty: true, origin: pos, size: size, invWT: geo.NewTranslation(-pos.X, -pos.Y)}},
	}
	c.WalkOverlayTrees(pop.draw, pop.afterDraw)
	p.painter.(interface{ Present() }).Present()
	c.SetPainter(base)
	if fresh {
		V2PopUpOpenMS = js.Global().Get("performance").Call("now").Float() - began.Float()
	}
	return true
}

// V2PopUpOpenMS is how long the last pop-up element took to make and paint.
var V2PopUpOpenMS float64

func (w *window) v2DropPopUp() {
	if p := w.v2pop; p != nil {
		w.v2pop = nil
		p.remove()
		webgpu.ReleasePopUpPainter(p.painter)
		p.el.Call("remove")
	}
}

// v2PressedOutside closes a menu when the page around it is used. A dialog
// covers the page, so only a scroll or a resize gets here: it is laid out again.
func (w *window) v2PressedOutside() {
	top := w.canvas.Overlays().Top()
	if top == nil {
		return
	}
	if t, ok := top.(event.Tappable); ok {
		far := geo.NewPos(-1e6, -1e6)
		t.Tapped(&event.PointEvent{Position: far, AbsolutePosition: far})
	}
	top.Refresh() // laid out again: the page in view is elsewhere now
}

// V2Textures is how many textures w's canvas holds.
func V2Textures(w bellui.Window) int { return webgpu.V2Textures(w.(*window).canvas.Painter()) }
