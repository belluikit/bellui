package test

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/driver/mobile"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/activity"
	intdriver "github.com/belluikit/bellui/v2/internal/driver"
)

// What dev/drive uses (#2226, a prototype). It follows processMouseClicked and
// processKeyPressed of the glfw driver.

// InputFrame brings the window up to date.
func (w *window) InputFrame() bool {
	Frame(w.canvas)
	return true
}

// InputPointer moves the pointer.
func (w *window) InputPointer(pos geo.Position) {
	w.pointer = pos
	MoveMouse(w.canvas, pos)
}

// InputScroll turns the wheel where the pointer is.
func (w *window) InputScroll(dx, dy float32) { Scroll(w.canvas, w.pointer, dx, dy) }

// InputButton presses or releases a button where the pointer is.
func (w *window) InputButton(b desktop.MouseButton, down bool, mods event.KeyModifier) {
	activity.Stamp()
	c := w.canvas
	o, p, _, inert := intdriver.FindEnabledObjectAtPositionMatching(w.pointer, func(o core.CanvasObject) bool {
		switch o.(type) {
		case event.Tappable, event.SecondaryTappable, event.DoubleTappable, event.Focusable, desktop.Mouseable:
			return true
		}
		return false
	}, c.Overlays().List(), c.Content())
	if inert {
		o = nil
	}
	at := event.PointEvent{Position: p, AbsolutePosition: w.pointer}
	if bellui.CurrentDevice().IsMobile() {
		if m, ok := o.(mobile.Touchable); ok {
			if down {
				m.TouchDown(&mobile.TouchEvent{PointEvent: at})
			} else {
				m.TouchUp(&mobile.TouchEvent{PointEvent: at})
			}
		}
	} else if m, ok := o.(desktop.Mouseable); ok {
		e := &desktop.MouseEvent{PointEvent: at, Button: b, Modifier: mods}
		if down {
			m.MouseDown(e)
		} else {
			m.MouseUp(e)
		}
	}
	if f, ok := o.(event.Focusable); !ok || f != c.Focused() {
		over, _, _ := intdriver.FindObjectAtPositionMatching(w.pointer, func(o core.CanvasObject) bool {
			_, ok := o.(event.Focusable)
			return ok
		}, c.Overlays().List(), c.Content())
		if over == nil {
			c.Unfocus()
		}
	}
	if down {
		w.pressed = o
		return
	}
	pressed := w.pressed
	w.pressed = nil
	if o == nil || o != pressed {
		return
	}
	if b == desktop.MouseButtonSecondary {
		if s, ok := o.(event.SecondaryTappable); ok {
			s.TappedSecondary(&at)
		}
		return
	}
	if t, ok := o.(event.Tappable); ok {
		t.Tapped(&at)
		core.NotifyActivation(o, false)
	}
}

// InputKey presses a key.
func (w *window) InputKey(key event.KeyName, mods event.KeyModifier) {
	if mods == event.KeyModifierShortcutDefault {
		var s core.Shortcut
		switch key {
		case event.KeyA:
			s = &bellui.ShortcutSelectAll{}
		case event.KeyZ:
			s = &bellui.ShortcutUndo{}
		}
		if f, ok := w.canvas.Focused().(bellui.Shortcutable); ok && s != nil {
			f.TypedShortcut(s)
			return
		}
	}
	PressKey(w.canvas, key, mods)
}

// InputRune types a letter.
func (w *window) InputRune(r rune) {
	activity.Stamp()
	if f := w.canvas.Focused(); f != nil {
		f.TypedRune(r)
	} else if typed := w.canvas.OnTypedRune(); typed != nil {
		typed(r)
	}
}
