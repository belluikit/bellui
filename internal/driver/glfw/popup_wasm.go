//go:build wasm && !gl

package glfw

import (
	"math"
	"syscall/js"

	"github.com/belluikit/webgpu/wgpu"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/driver/common"
	"github.com/belluikit/bellui/v2/internal/gpu"
	"github.com/belluikit/bellui/v2/internal/painter/webgpu"
	"github.com/belluikit/bellui/v2/internal/uidir"
)

// Pop-ups of a mounted widget that don't fit in its canvas (#2129): a menu on a
// canvas as tall as its button, a dialog that dims the page. They stay in the
// canvas's object tree and in its coordinates, with its focus and its theme.
// Only the painting and the pointer go through a second <canvas>, which the
// browser shows over the whole page and no element clips.

// popUp is that second canvas, and the page as the pop-ups were last placed on
// it.
type popUp struct {
	apart     bool // the open pop-ups don't fit in the widget's canvas
	pos       geo.Position
	size      geo.Size // where they draw, on the canvas
	el        js.Value // undefined while they fit
	surface   *webgpu.SideSurface
	stop      []func() // take the listeners off el
	drawnSize geo.Size

	watching bool
	watch    js.Func
	seen     pageView
}

// pageView is what the place of a pop-up depends on, in the page's pixels.
type pageView struct {
	left, top     float64    // where the page shows the widget's canvas
	width, height float64    // the page in view, without its scroll bars
	free          [4]float64 // the part of it that pageArea is: x, y, width, height
}

// movedFrom reports whether the widget is elsewhere than in old. What is less
// than a pixel may still add up.
func (v pageView) movedFrom(old pageView) bool {
	return math.Abs(v.left-old.left) >= 1 || math.Abs(v.top-old.top) >= 1
}

// sideDrawer is a painter that can draw on a second surface.
type sideDrawer interface {
	DrawOn(s *webgpu.SideSurface, width, height int, size geo.Size, draw func()) bool
}

// popsOut returns the window of a canvas whose pop-ups may leave it, or nil.
func (c *glCanvas) popsOut() *window {
	w, ok := c.context.(*window)
	if !ok || !w.inPage() || w.mount.w == nil {
		return nil
	}
	return w
}

// pageRoom is all of the page in view, in the canvas's coordinates.
func (c *glCanvas) pageRoom() (geo.Rectangle, bool) {
	w := c.popsOut()
	if w == nil {
		return geo.Rectangle{}, false
	}
	v := w.viewOfPage()
	return w.onCanvas(0, 0, v.width, v.height), true
}

// pageArea is the part of pageRoom that an on-screen keyboard leaves free, and
// that the reader has zoomed in on.
func (c *glCanvas) pageArea() (geo.Rectangle, bool) {
	w := c.popsOut()
	if w == nil {
		return geo.Rectangle{}, false
	}
	v := w.viewOfPage()
	return overlap(w.onCanvas(0, 0, v.width, v.height), w.onCanvas(v.free[0], v.free[1], v.free[2], v.free[3])), true
}

func (w *window) viewOfPage() pageView {
	global := js.Global()
	var v pageView
	v.left, v.top = w.pageOrigin()
	v.width, v.height = global.Get("innerWidth").Float(), global.Get("innerHeight").Float()
	if root := global.Get("document").Get("scrollingElement"); root.Truthy() {
		v.width, v.height = min(v.width, root.Get("clientWidth").Float()), min(v.height, root.Get("clientHeight").Float())
	}
	v.free = [4]float64{0, 0, v.width, v.height}
	if free := global.Get("visualViewport"); free.Truthy() {
		for i, name := range []string{"offsetLeft", "offsetTop", "width", "height"} {
			v.free[i] = free.Get(name).Float()
		}
	}
	return v
}

// onCanvas turns a box in the page's pixels into the canvas's units.
func (w *window) onCanvas(x, y, width, height float64) geo.Rectangle {
	left, top := w.pageOrigin()
	k := w.pagePixels()
	return geo.Rectangle{
		Pos:  geo.NewPos(float32(x-left)/k, float32(y-top)/k),
		Size: geo.NewSize(float32(width)/k, float32(height)/k),
	}
}

// overlap is where a and b both are, or an empty box.
func overlap(a, b geo.Rectangle) geo.Rectangle {
	x, y := max(a.Pos.X, b.Pos.X), max(a.Pos.Y, b.Pos.Y)
	right := min(a.Pos.X+a.Size.Width, b.Pos.X+b.Size.Width)
	bottom := min(a.Pos.Y+a.Size.Height, b.Pos.Y+b.Size.Height)
	return geo.Rectangle{Pos: geo.NewPos(x, y), Size: geo.NewSize(max(0, right-x), max(0, bottom-y))}
}

// popUpsApart works out where the open pop-ups draw, and reports whether that
// takes a canvas of their own.
func (c *glCanvas) popUpsApart() bool {
	w := c.popsOut()
	if w == nil {
		return false
	}
	m := w.mount
	if c.Overlays().Top() == nil {
		if m.pop != nil {
			m.pop.apart = false
		}
		return false
	}
	if m.pop == nil {
		m.pop = &popUp{}
	}
	w.watchPage()
	box := c.popUpBounds()
	m.pop.pos, m.pop.size = box.Pos, box.Size
	fits := box.Pos.X >= 0 && box.Pos.Y >= 0 &&
		box.Pos.X+box.Size.Width <= c.Size().Width && box.Pos.Y+box.Size.Height <= c.Size().Height
	m.pop.apart = !box.Size.IsZero() && !fits
	return m.pop.apart
}

// popUpBounds is where the open pop-ups draw, shadows included, in whole pixels
// of the screen and no further than the page in view.
func (c *glCanvas) popUpBounds() geo.Rectangle {
	left, top := float32(math.Inf(1)), float32(math.Inf(1))
	right, bottom := float32(math.Inf(-1)), float32(math.Inf(-1))
	clips := &internal.ClipStack{}
	c.WalkOverlayTrees(func(node *common.RenderCacheNode, _ geo.Position) {
		o, transform := node.Obj(), node.WorldTransform()
		if common.PaintClips(node).Rect {
			clips.Push(common.WorldBox(transform, o.Size()))
		}
		switch o.(type) {
		case core.Widget, *bellui.Container:
			return // only what is in them draws
		}
		var box geo.Rectangle
		box.Pos, box.Size = common.PaintBoundsAt(o, transform)
		if clip := clips.Top(); clip != nil {
			pos, size := clip.Rect()
			box = overlap(box, geo.Rectangle{Pos: pos, Size: size})
		}
		if box.Size.Width > 0 && box.Size.Height > 0 {
			left, top = min(left, box.Pos.X), min(top, box.Pos.Y)
			right, bottom = max(right, box.Pos.X+box.Size.Width), max(bottom, box.Pos.Y+box.Size.Height)
		}
	}, func(node *common.RenderCacheNode, _ geo.Position) {
		if common.PaintClips(node).Rect {
			clips.Pop()
		}
	})
	if right <= left || bottom <= top {
		return geo.Rectangle{}
	}
	room, _ := c.pageRoom()
	box := overlap(room, geo.Rectangle{Pos: geo.NewPos(left, top), Size: geo.NewSize(right-left, bottom-top)})
	if box.Size.Width <= 0 || box.Size.Height <= 0 {
		return geo.Rectangle{}
	}
	k := float64(c.Scale() * c.texScale)
	const slack = .01 // what is a whole pixel but for rounding stays one
	down := func(v float32) float32 { return float32(math.Floor(float64(v)*k+slack) / k) }
	up := func(v float32) float32 { return float32(math.Ceil(float64(v)*k-slack) / k) }
	pos := geo.NewPos(down(box.Pos.X), down(box.Pos.Y))
	return geo.Rectangle{Pos: pos, Size: geo.NewSize(up(box.Pos.X+box.Size.Width)-pos.X, up(box.Pos.Y+box.Size.Height)-pos.Y)}
}

// popUpShownAt reports whether pos is on the second canvas.
func (c *glCanvas) popUpShownAt(pos geo.Position) bool {
	w := c.popsOut()
	if w == nil || w.mount.pop == nil || !w.mount.pop.el.Truthy() {
		return false
	}
	p := w.mount.pop
	return pos.X >= p.pos.X && pos.Y >= p.pos.Y && pos.X < p.pos.X+p.size.Width && pos.Y < p.pos.Y+p.size.Height
}

// paintPopUps shows the pop-ups that popUpsApart found not to fit, right after
// the canvas's own frame.
func (w *window) paintPopUps() {
	if w.mount == nil || w.mount.pop == nil {
		return
	}
	p, c := w.mount.pop, w.canvas
	if !p.apart {
		w.dropPopUpCanvas()
		if c.Overlays().Top() == nil {
			w.dropPopUp()
		}
		return
	}
	painter, ok := c.Painter().(sideDrawer)
	if !ok || !w.showPopUp() {
		return
	}

	k := c.Scale() * c.texScale
	width, height := int(p.size.Width*k+.5), int(p.size.Height*k+.5)
	left, top := w.pageOrigin()
	perUnit := w.pagePixels()
	setPixels(p.el, "left", float32(left)+p.pos.X*perUnit)
	setPixels(p.el, "top", float32(top)+p.pos.Y*perUnit)
	if p.drawnSize != p.size {
		p.drawnSize = p.size
		setPixels(p.el, "width", p.size.Width*perUnit)
		setPixels(p.el, "height", p.size.Height*perUnit)
		p.el.Set("width", width)
		p.el.Set("height", height)
	}

	drawn := painter.DrawOn(p.surface, width, height, p.size, func() {
		defer uidir.Restore(uidir.Mark())
		uidir.Push(c.Direction())
		bp, hasBoundary := c.Painter().(gpu.BoundaryPainter)
		walk := &glPaintWalk{
			c: c, clips: &internal.ClipStack{}, size: p.size, origin: p.pos,
			bp: bp, hasBoundary: hasBoundary, canvasPixW: width, canvasPixH: height,
		}
		c.WalkOverlayTrees(walk.draw, walk.afterDraw)
	})
	if !drawn {
		c.SetDirty() // the next frame tries again
	}
}

// showPopUp puts the second canvas on the page, unless it is there. It goes next
// to the widget's own, so that a page's modal <dialog> around the widget
// doesn't shut it out.
func (w *window) showPopUp() bool {
	p, canvas := w.mount.pop, w.mount.canvas
	if p.el.Truthy() {
		if p.el.Call("matches", ":popover-open").Bool() {
			return true
		}
		w.dropPopUpCanvas() // the page moved the element around it, or closed it
	}
	if !canvas.Get("isConnected").Bool() {
		return false // the page took the widget away
	}
	p.el = js.Global().Get("document").Call("createElement", "canvas")
	p.el.Set("popover", "manual")
	p.el.Get("dataset").Set("bellui", "popup")
	p.el.Get("style").Set("cssText", "position:fixed;inset:auto;display:block;overflow:hidden;background:none;"+
		"margin:0;padding:0;border:0;outline:none;opacity:1;transform:none;min-width:0;min-height:0;max-width:none;max-height:none")
	p.surface = webgpu.NewSideSurface(&wgpu.SurfaceDescriptor{Canvas: p.el})
	p.drawnSize = geo.Size{}

	// What listens on el goes with it, not with the widget.
	others := w.mount.unlisten
	w.mount.unlisten = nil
	cancelTouches := w.listenForTouches(p.el)
	p.stop = append(w.mount.unlisten, w.viewport.AddElement(p.el), cancelTouches)
	w.mount.unlisten = others

	canvas.Call("after", p.el)
	p.el.Call("showPopover")
	return true
}

// dropPopUpCanvas takes the second canvas off the page.
func (w *window) dropPopUpCanvas() {
	if w.mount == nil || w.mount.pop == nil || !w.mount.pop.el.Truthy() {
		return
	}
	p := w.mount.pop
	for _, stop := range p.stop {
		stop()
	}
	p.surface.Release()
	p.el.Call("remove")
	p.stop, p.surface, p.el = nil, nil, js.Value{}
}

// dropPopUp does that, and ends watchPage too.
func (w *window) dropPopUp() {
	w.dropPopUpCanvas()
	if w.mount != nil && w.mount.pop != nil {
		w.mount.pop.watching = false
		w.mount.pop = nil
	}
}

// watchPage looks once a frame, while a pop-up is open, whether the page still
// shows the widget where it was. No event tells of everything that moves an
// element: a scroll of the page or of any box around it, a paragraph above
// that grows, an on-screen keyboard.
func (w *window) watchPage() {
	p := w.mount.pop
	if p.watching {
		return
	}
	p.watching, p.seen = true, w.viewOfPage()
	p.watch = js.FuncOf(func(js.Value, []js.Value) any {
		if !p.watching {
			p.watch.Release()
			return nil
		}
		js.Global().Call("requestAnimationFrame", p.watch)
		if now := w.viewOfPage(); now != p.seen {
			moved := now.movedFrom(p.seen)
			if !moved {
				now.left, now.top = p.seen.left, p.seen.top
			}
			if now != p.seen {
				p.seen = now
				runOnMainAsync(func() { w.pageMoved(moved) })
			}
		}
		return nil
	})
	js.Global().Call("requestAnimationFrame", p.watch)
}

// pageMoved closes the menus of a widget the page moved, as the browser closes
// its own, and places everything else again.
func (w *window) pageMoved(moved bool) {
	if w.mount.w == nil {
		return
	}
	list := append([]core.CanvasObject(nil), w.canvas.Overlays().List()...)
	for i := len(list) - 1; i >= 0; i-- {
		at, ok := list[i].(driver.PlacedOnCanvas)
		if moved && !(ok && at.PlacedOnCanvas()) && !driver.OverlayPassesInput(list[i]) {
			tapBeside(list[i])
			continue
		}
		list[i].Refresh()
	}
	w.canvas.placeExtraWindows()
	w.canvas.SetDirty()
}
