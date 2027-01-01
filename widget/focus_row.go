package widget

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
)

// focusRow makes the buttons of a bar, or the chips of a group, one stop for Tab,
// with the arrow keys moving the focus between them, as in a toolbar on the web.
// Tab comes to the one that had the focus last, or else to the first (#2136, #2335).
type focusRow[T rowItem] struct {
	// shown returns the items to be seen, in reading order.
	shown func() []T
	last  T
}

// rowItem is what a focusRow can hold: a pointer to a focusable widget.
type rowItem interface {
	comparable
	core.CanvasObject
	FocusGained()
	FocusLost()
	TypedRune(rune)
	TypedKey(*event.KeyEvent)
}

// newRowButton creates an icon button of row.
func newRowButton(row *focusRow[*IconButton], icon bellui.Resource, tapped func()) *IconButton {
	b := NewIconButton(icon, tapped)
	b.row = row
	return b
}

// stop returns the item Tab comes to, or nil if there is none.
func (r *focusRow[T]) stop() (first T) {
	for i, o := range r.shown() {
		if o == r.last {
			return o
		}
		if i == 0 {
			first = o
		}
	}
	return first
}

// typedKey moves the focus from o for an arrow key, Home or End. Left and Right go
// through all the items, also from one line to the next. Up and Down go to the
// nearest item of the line above or below. The focus stays at the ends.
func (r *focusRow[T]) typedKey(o T, key event.KeyName) {
	items := r.shown()
	at := -1
	for i := range items {
		if items[i] == o {
			at = i
		}
	}
	if at < 0 {
		return
	}
	to := at
	switch key {
	case event.KeyLeft, event.KeyRight:
		if (key == event.KeyRight) != isRTLAt(o) {
			to++
		} else {
			to--
		}
	case event.KeyUp:
		to = nearestInLine(items, at, -1)
	case event.KeyDown:
		to = nearestInLine(items, at, 1)
	case event.KeyHome:
		to = 0
	case event.KeyEnd:
		to = len(items) - 1
	}
	to = min(max(to, 0), len(items)-1)
	if to == at {
		return
	}
	if c := bellui.CurrentApp().Driver().CanvasForObject(o); c != nil {
		c.Focus(items[to])
	}
}

// nearestInLine returns the item of the next line down, or up with dir -1, whose
// middle is nearest to that of item at, or at if there is no such line. A line is
// the items at one height.
func nearestInLine[T rowItem](items []T, at int, dir float32) int {
	middle := func(o T) float32 { return o.Position().X + o.Size().Width/2 }
	best, line, off := at, float32(0), float32(0)
	for i, o := range items {
		down := (o.Position().Y - items[at].Position().Y) * dir
		if down <= 0 {
			continue
		}
		d := abs32(middle(o) - middle(items[at]))
		if best == at || down < line || down == line && d < off {
			best, line, off = i, down, d
		}
	}
	return best
}

// spaceKey is the part of taking the keyboard focus that is the same for every
// widget that Space presses and that takes no text.
type spaceKey struct {
	focused bool
}

// TypedRune does nothing: the widget takes no text.
//
// Since: 2.0
func (k *spaceKey) TypedRune(rune) {}

// ActivatedByKey reports that Space presses the widget.
//
// Since: 2.0
func (k *spaceKey) ActivatedByKey(ev *event.KeyEvent) bool {
	return ev.Name == event.KeySpace
}

// NoSoftKeyboard reports true: the widget takes keys but never text, so a phone
// shows no on-screen keyboard for it.
//
// Since: 2.0
func (k *spaceKey) NoSoftKeyboard() bool { return true }

// dropFocus takes the keyboard focus away from whatever has it, for a click on w.
// The desktop driver leaves the focus alone for a click on a focusable.
func dropFocus(w core.CanvasObject) {
	if c := bellui.CurrentApp().Driver().CanvasForObject(w); c != nil {
		c.Focus(nil)
	}
}
