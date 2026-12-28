package glfw

import "syscall/js"

// A page may take an element out with a mounted widget in it, for good or to
// put it back later (#2129). The widget stays as it is, for the page may, but
// what it draws with is freed: the textures, and the canvas's own pixels. It
// draws again once it is back.
//
// An element that the page has let go of can't come back. Then the browser
// collects it, and the widget is unmounted. A canvas held here would hold the
// element around it too, so a stand-in that nothing here holds takes its place
// while it is out.

// removals tells of every change to what the page holds. No event of an
// element's own says that it was taken out.
var removals js.Value

// watchRemoval makes pageHolds hear of m's canvas being taken out or put back,
// where it is now.
func (d *gLDriver) watchRemoval(m *mounted) {
	if removals.IsUndefined() {
		removals = js.Global().Get("MutationObserver").New(js.FuncOf(func(js.Value, []js.Value) any {
			d.lookForRemoved()
			return nil
		}))
	}
	options := map[string]any{"childList": true, "subtree": true}
	doc := js.Global().Get("document")
	removals.Call("observe", doc, options) // once, however often it is asked
	// A shadow root keeps its changes to itself, and may sit in another.
	m.root = m.canvas.Call("getRootNode")
	for root := m.root; root.Get("host").Truthy(); root = root.Get("host").Call("getRootNode") {
		removals.Call("observe", root, options)
	}
}

// lookForRemoved runs after a script of the page has changed it, so an element
// that only moved is back in the page by now.
func (d *gLDriver) lookForRemoved() {
	watched := false
	for _, win := range d.windows {
		w := win.(*window)
		if w.mount == nil || w.mount.w == nil || w.viewport == nil {
			continue
		}
		watched = true
		m := w.mount
		here := m.canvas.Get("isConnected").Bool()
		if here && !m.canvas.Call("getRootNode").Equal(m.root) {
			d.watchRemoval(m) // it moved into a shadow root, or out of one
		}
		if here == m.removed {
			runOnMainAsync(w.pageHolds)
		}
	}
	if !watched {
		removals.Call("disconnect") // the next Mount watches again
	}
}

// pageHolds frees what w draws with if the page took it out, and draws it
// again if the page put it back.
func (w *window) pageHolds() {
	m := w.mount
	if m.w == nil || w.viewport == nil {
		return
	}
	away := !m.canvas.Get("isConnected").Bool()
	if away == m.removed {
		return
	}
	m.removed = away
	if !away {
		w.pageChanged()
		return
	}
	m.leaveStandIn()
	p, ok := w.canvas.Painter().(interface{ Suspend() })
	if !ok {
		return // WebGL keeps its context, as a canvas can't get another
	}
	w.dropPopUpCanvas()
	p.Suspend()
	m.canvas.Call("getContext", "webgpu").Call("unconfigure")
	m.canvas.Set("width", 0)
	m.canvas.Set("height", 0)
}

// standIn is an element in the place of a canvas that the page took out.
type standIn struct {
	ref     js.Value // a WeakRef to it
	back    js.Value // the ResizeObserver that tells when the page shows it
	onShown js.Func
}

var (
	// gone tells, by number, of the stand-ins that the browser has collected.
	gone     js.Value
	standIns = map[int]*mounted{}
	lastID   int
)

// leaveStandIn puts a stand-in, as tall as the canvas, where the canvas is. The
// canvas is back in its place once the page shows the stand-in.
func (m *mounted) leaveStandIn() {
	m.root = js.Undefined() // a shadow root holds what is around it
	// Asked this way, as a js.Value of the element could hold it for good: Go
	// frees two small values that share a block only together.
	if !m.canvas.Call("matches", "* > *").Bool() {
		return // the page took out the canvas alone, and only it can tell why
	}
	if gone.IsUndefined() {
		gone = js.Global().Get("FinalizationRegistry").New(js.FuncOf(func(_ js.Value, args []js.Value) any {
			if m := standIns[args[0].Int()]; m != nil {
				runOnMainAsync(m.Unmount)
			}
			return nil
		}))
	}
	lastID++
	m.standInID = lastID
	standIns[lastID] = m

	el := js.Global().Get("document").Call("createElement", "div")
	el.Get("style").Set("cssText", "width:100%;height:"+m.canvas.Get("style").Get("height").String())
	s := &standIn{ref: js.Global().Get("WeakRef").New(el)}
	s.onShown = js.FuncOf(func(js.Value, []js.Value) any {
		// It tells once at the start too, while the stand-in is off the page.
		if el := s.ref.Call("deref"); m.standIn == s && el.Truthy() && el.Get("isConnected").Bool() {
			m.takeBack()
			runOnMainAsync(m.w.pageHolds)
		}
		return nil
	})
	s.back = js.Global().Get("ResizeObserver").New(s.onShown)
	gone.Call("register", el, lastID)
	m.canvas.Call("replaceWith", el)
	s.back.Call("observe", el)
	m.standIn = s
}

// takeBack puts the canvas where its stand-in is, if there is one.
func (m *mounted) takeBack() {
	s := m.standIn
	if s == nil {
		return
	}
	m.standIn = nil
	delete(standIns, m.standInID)
	s.back.Call("disconnect")
	s.onShown.Release()
	if el := s.ref.Call("deref"); el.Truthy() {
		el.Call("replaceWith", m.canvas)
	}
}
