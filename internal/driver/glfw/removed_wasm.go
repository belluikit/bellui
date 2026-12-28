package glfw

import "syscall/js"

// A page may take an element out with a mounted widget in it, for good or to
// put it back later (#2129). The widget stays as it is, for the page may, but
// what it draws with is freed: the textures, and the canvas's own pixels. It
// draws again once it is back.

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
