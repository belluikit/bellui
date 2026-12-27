//go:build wasm

package glfw

import "syscall/js"

// v2web prototype: windows drawn on <canvas> elements the page already has.
var (
	// Host is the element the next CreateWindow takes.
	Host js.Value
	// OneFrame makes every canvas share one animation frame (NextFrame).
	OneFrame bool
	// DropFrames lets an animation frame go unseen when one is already waiting.
	DropFrames bool
	// Swaps counts waits for an animation frame.
	Swaps int
	// SharedInput reports whether el is one of the toolkit's hidden inputs,
	// which stand in for the canvas they type into.
	SharedInput func(el js.Value) bool
	// Active is the window with the keyboard, nil when the page has it.
	Active *Window
	// LastTab is 1 or -1 while a Tab or Shift+Tab is what moves the focus.
	LastTab int

	hostedOn  bool
	framePend bool
	hosted    []*Window
)

// NextFrame waits for the next animation frame, however many canvases drew.
func NextFrame() {
	Swaps++
	if !framePend {
		framePend = true
		js.Global().Call("requestAnimationFrame", animationFrameCallback)
	}
	<-animationFrameChan
	js.Global().Call("requestAnimationFrame", animationFrameCallback)
}

func activate(w *Window) {
	old := Active
	if old == w {
		return
	}
	Active = w
	// The new one first, so moving between canvases never looks like leaving.
	if w != nil && w.focusCallback != nil {
		w.focusCallback(w, true)
	}
	if old != nil && old.focusCallback != nil {
		old.focusCallback(old, false)
	}
}

func windowOf(el js.Value) *Window {
	for _, w := range hosted {
		if w.canvas.Equal(el) {
			return w
		}
	}
	return nil
}

func (w *Window) listen(on js.Value, name string, f func(ev js.Value), opts ...any) {
	fn := js.FuncOf(func(_ js.Value, args []js.Value) any { f(args[0]); return nil })
	on.Call("addEventListener", append([]any{name, fn}, opts...)...)
	w.removers = append(w.removers, func() {
		on.Call("removeEventListener", name, fn)
		fn.Release()
	})
}

// listenPage installs the listeners every hosted canvas shares, once.
func listenPage() {
	if hostedOn {
		return
	}
	hostedOn = true
	var page Window // these stay for the life of the app
	page.listen(document, "focusin", func(ev js.Value) {
		t := ev.Get("target")
		if SharedInput != nil && SharedInput(t) {
			return // typing goes on in the canvas it stands in for
		}
		activate(windowOf(t))
	})
	page.listen(document, "focusout", func(ev js.Value) {
		if !ev.Get("relatedTarget").Truthy() {
			activate(nil)
		}
	})
	page.listen(document, "keydown", func(ke js.Value) {
		mods := toModifierKey(ke)
		LastTab = 0 // noted for the page's fields too: Tab may lead here from one
		if ke.Get("key").String() == "Tab" && mods&^ModShift == 0 {
			LastTab = 1
			if mods&ModShift != 0 {
				LastTab = -1
			}
		}
		w := Active
		if w == nil {
			return // the page's own
		}
		action := Press
		if ke.Get("repeat").Bool() {
			action = Repeat
		}
		if LastTab != 0 && w.TabLeaves != nil && w.TabLeaves(LastTab < 0) {
			w.canvas.Call("focus") // the browser goes on from the canvas, not a hidden input
			return
		}
		key := toKey(ke)
		w.setKey(key, action, mods)
		if w.keyCallback != nil {
			go w.keyCallback(w, key, -1, action, mods)
		}
		ime := ke.Get("keyCode").Int() == 229 || ke.Get("isComposing").Truthy()
		if r := []rune(ke.Get("key").String()); w.charCallback != nil && mods < 2 && !ime && len(r) == 1 {
			go w.charCallback(w, r[0])
		}
		ke.Call("preventDefault")
	})
	page.listen(document, "keyup", func(ke js.Value) {
		if w := Active; w != nil {
			w.setKey(toKey(ke), Release, toModifierKey(ke))
			if w.keyCallback != nil {
				go w.keyCallback(w, toKey(ke), -1, Release, w.currentMods)
			}
			ke.Call("preventDefault")
		}
	})
}

func (w *Window) setKey(key Key, a Action, mods ModifierKey) {
	if n := int(key) + 1; n > len(w.keys) {
		w.keys = append(w.keys, make([]Action, n-len(w.keys))...)
	}
	w.keys[key], w.currentMods = a, mods
}

func (w *Window) fit() bool {
	w.devicePixelRatio = js.Global().Get("devicePixelRatio").Float()
	x, y := w.GetSize()
	ox, oy := w.GetFramebufferSize()
	if x == 0 || y == 0 || (x == ox && y == oy) {
		return false
	}
	w.canvas.Set("width", x)
	w.canvas.Set("height", y)
	return true
}

func createHosted(canvas js.Value) (*Window, error) {
	w := &Window{canvas: canvas, hosted: true}
	w.fit()
	canvas.Set("tabIndex", 0)
	canvas.Get("style").Set("outline", "none")
	hosted = append(hosted, w)
	listenPage()

	where := func(me js.Value) (x, y float64) {
		r := canvas.Call("getBoundingClientRect")
		return (me.Get("clientX").Float() - r.Get("left").Float()) * w.devicePixelRatio,
			(me.Get("clientY").Float() - r.Get("top").Float()) * w.devicePixelRatio
	}
	move := func(me js.Value, off bool) {
		x, y := where(me)
		if off {
			x, y = -1, -1
		}
		w.cursorPos = [2]float64{x, y}
		w.currentMods = toModifierKey(me)
		if w.cursorPosCallback != nil {
			go w.cursorPosCallback(w, x, y)
		}
	}
	button := func(me js.Value, a Action) {
		b := me.Get("button").Int()
		if b < 0 || b > 2 {
			return
		}
		w.mouseButton[b] = a
		w.currentMods = toModifierKey(me)
		if w.mouseButtonCallback != nil {
			go w.mouseButtonCallback(w, MouseButton(b), a, w.currentMods)
		}
		me.Call("preventDefault")
	}
	press := func(me js.Value) {
		LastTab = 0
		w.pressed = true
		if Active != w {
			canvas.Call("focus", map[string]any{"preventScroll": true})
		}
		button(me, Press)
	}
	w.listen(canvas, "mousedown", press)
	outside := func() {
		if len(w.Extras) > 0 && w.Outside != nil {
			w.Outside()
		}
	}
	w.listen(document, "mousedown", func(me js.Value) {
		if t := me.Get("target"); !t.Equal(canvas) && !w.isExtra(t) {
			outside()
		}
	}, true)
	w.listen(js.Global(), "scroll", func(js.Value) { outside() }, true)
	w.listen(js.Global(), "resize", func(js.Value) { outside() })
	// A drag goes on outside the canvas it began on; nothing else of the
	// page's reaches it.
	w.listen(document, "mouseup", func(me js.Value) {
		if w.pressed {
			w.pressed = me.Get("buttons").Int() != 0
			button(me, Release)
		}
	})
	w.listen(document, "mousemove", func(me js.Value) {
		in := me.Get("target").Equal(canvas) || w.isExtra(me.Get("target"))
		if in || w.pressed {
			move(me, false)
		} else if w.inside {
			move(me, true) // ends the hover
		}
		w.inside = in
	})
	w.listen(canvas, "contextmenu", func(me js.Value) { me.Call("preventDefault") })
	wheel := func(we js.Value) {
		w.currentMods = toModifierKey(we)
		if w.scrollCallback != nil {
			x, y := where(we) // the page may have moved under a still pointer
			w.cursorPos = [2]float64{x, y}
			dx, dy := -we.Get("deltaX").Float(), -we.Get("deltaY").Float()
			go func() {
				w.cursorPosCallback(w, x, y)
				w.scrollCallback(w, dx, dy)
			}()
		}
		we.Call("preventDefault")
	}
	w.listen(canvas, "wheel", wheel, map[string]any{"passive": false})
	w.onExtra = func(el js.Value) {
		w.listen(el, "mousedown", press)
		w.listen(el, "wheel", wheel, map[string]any{"passive": false})
		w.listen(el, "contextmenu", func(me js.Value) { me.Call("preventDefault") })
	}

	resized := js.FuncOf(func(js.Value, []js.Value) any {
		if w.fit() && w.sizeCallback != nil {
			x, y := w.GetSize()
			go w.sizeCallback(w, x, y)
		}
		return nil
	})
	ro := js.Global().Get("ResizeObserver").New(resized)
	ro.Call("observe", canvas)
	w.removers = append(w.removers, func() { ro.Call("disconnect"); resized.Release() })

	w.requestAnimationFrame = js.Global().Get("requestAnimationFrame").Call("bind", js.Global())
	if !OneFrame {
		w.requestAnimationFrame.Invoke(animationFrameCallback)
	}
	return w, nil
}

func (w *Window) destroyHosted() {
	if Active == w {
		activate(nil)
	}
	for i, h := range hosted {
		if h == w {
			hosted = append(hosted[:i:i], hosted[i+1:]...)
			break
		}
	}
	for _, f := range w.removers {
		f()
	}
}

func (w *Window) isExtra(el js.Value) bool {
	for _, x := range w.Extras {
		if x.Equal(el) {
			return true
		}
	}
	return false
}

// AddExtra makes el show part of the window: input on it is the window's, in
// the canvas's own coordinates.
func (w *Window) AddExtra(el js.Value) (remove func()) {
	w.Extras = append(w.Extras, el)
	n := len(w.removers)
	w.onExtra(el)
	mine := append([]func(){}, w.removers[n:]...)
	w.removers = w.removers[:n]
	return func() {
		for _, f := range mine {
			f()
		}
		for i, x := range w.Extras {
			if x.Equal(el) {
				w.Extras = append(w.Extras[:i:i], w.Extras[i+1:]...)
				break
			}
		}
	}
}

// Fit takes the element's size now, without waiting for the browser to tell.
func (w *Window) Fit() bool { return w.fit() }
