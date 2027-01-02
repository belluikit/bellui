package widget

import (
	"math"
	"slices"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/driver"
)

// FocusRow makes the buttons of a bar, the chips of a group or the tabs of a tab
// bar one stop for Tab, with the arrow keys moving the focus between them, as in a
// toolbar on the web. Tab comes to the one that had the focus last, or else to the
// first (#2136, #2335).
type FocusRow[T RowItem] struct {
	// Shown returns the items that can have the focus, in reading order.
	Shown func() []T
	// Chosen, if set, returns the selected item, and whether there is one. Tab then
	// comes to it, and not to the one that had the focus last (#2352).
	Chosen func() (T, bool)
	// Reveal, if set, scrolls an item that gets the focus into view.
	Reveal func(T)

	last    T
	focused bool // last has the focus now
	at      int  // where last was in Shown
}

// RowItem is what a FocusRow can hold: a pointer to a focusable widget.
type RowItem interface {
	comparable
	core.CanvasObject
	FocusGained()
	FocusLost()
	TypedRune(rune)
	TypedKey(*event.KeyEvent)
}

// Skips reports whether Tab passes o.
func (r *FocusRow[T]) Skips(o T) bool { return r.stop() != o }

// stop returns the item Tab comes to, or nil if there is none.
func (r *FocusRow[T]) stop() (stop T) {
	items := r.Shown()
	if len(items) == 0 {
		return stop
	}
	// Tab goes on from the one that has the focus, chosen or not.
	if (r.focused || r.Chosen == nil) && slices.Contains(items, r.last) {
		return r.last
	}
	if r.Chosen != nil {
		if o, ok := r.Chosen(); ok && slices.Contains(items, o) {
			return o
		}
	}
	return items[0]
}

// Gained records that o has the focus. Call it from o's FocusGained.
func (r *FocusRow[T]) Gained(o T) {
	r.last, r.focused, r.at = o, true, slices.Index(r.Shown(), o)
	if r.Reveal != nil {
		r.Reveal(o)
	}
}

// Reset forgets which item had the focus, for a row that gets all new ones.
func (r *FocusRow[T]) Reset() {
	var none T
	r.last, r.focused, r.at = none, false, 0
}

// Lost records that o does not have the focus any more. Call it from o's FocusLost.
func (r *FocusRow[T]) Lost(o T) {
	if r.last == o {
		r.focused = false
	}
}

// ItemsChanged keeps the focus in owner, which shows the row, when the item that has
// it is not shown any more: the one in its place gets it, or the last one. The item
// would keep the focus, and a key would press what is gone.
func (r *FocusRow[T]) ItemsChanged(owner core.CanvasObject) {
	var none T
	if r.last == none {
		return
	}
	items := r.Shown()
	if at := slices.Index(items, r.last); at >= 0 {
		r.at = at
		return
	}
	c := bellui.CurrentApp().Driver().CanvasForObject(owner)
	if c == nil || c.Focused() != event.Focusable(r.last) {
		return
	}
	if len(items) == 0 {
		c.Unfocus()
		return
	}
	c.Focus(items[min(max(r.at, 0), len(items)-1)])
}

// TypedKey moves the focus from o for an arrow key, Home or End. Left and Right go
// through all the items, also from one line to the next. Up and Down go to the
// nearest item of the line above or below. The focus stays at the ends.
func (r *FocusRow[T]) TypedKey(o T, key event.KeyName) {
	items := r.Shown()
	at := slices.Index(items, o)
	if at < 0 {
		return
	}
	to := at
	switch key {
	case event.KeyLeft, event.KeyRight:
		if (key == event.KeyRight) != driver.IsRTLAt(o) {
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
func nearestInLine[T RowItem](items []T, at int, dir float32) int {
	middle := func(o T) float32 { return o.Position().X + o.Size().Width/2 }
	best, line, off := at, float32(0), float32(0)
	for i, o := range items {
		down := (o.Position().Y - items[at].Position().Y) * dir
		if down <= 0 {
			continue
		}
		d := float32(math.Abs(float64(middle(o) - middle(items[at]))))
		if best == at || down < line || down == line && d < off {
			best, line, off = i, down, d
		}
	}
	return best
}

// ScrollToShow scrolls s just as far as it takes to show o, which is in its content.
func ScrollToShow(s *Scroll, o core.CanvasObject) {
	d := bellui.CurrentApp().Driver()
	pos := d.AbsolutePositionForObject(o).Subtract(d.AbsolutePositionForObject(s))
	along := func(offset, at, size, view float32) float32 {
		switch {
		case at < 0 || size > view:
			return offset + at
		case at+size > view:
			return offset + at + size - view
		}
		return offset
	}
	to := geo.NewPos(
		along(s.offset.X, pos.X, o.Size().Width, s.Size().Width),
		along(s.offset.Y, pos.Y, o.Size().Height, s.Size().Height))
	if s.Direction() == ScrollVerticalOnly {
		to.X = s.offset.X
	} else if s.Direction() == ScrollHorizontalOnly {
		to.Y = s.offset.Y
	}
	if to != s.offset {
		s.ScrollToOffset(to)
	}
}

// RowFocus is what an item of a [FocusRow] embeds to have the keyboard focus, when
// Space does what a tap does and Bellui alone uses the item.
type RowFocus[T RowItem] struct {
	Row  *FocusRow[T]
	Item T
	// Press does what a tap on the item does. It leaves the focus alone.
	Press func()
	// HasFocus tells whether to draw the item as the one with the focus.
	HasFocus bool
}

// FocusGained is called when the item gains the keyboard focus.
func (f *RowFocus[T]) FocusGained() {
	f.HasFocus = true
	f.Row.Gained(f.Item)
	f.Item.Refresh()
}

// FocusLost is called when the item loses the keyboard focus.
func (f *RowFocus[T]) FocusLost() {
	f.HasFocus = false
	f.Row.Lost(f.Item)
	f.Item.Refresh()
}

// TypedRune does nothing: the item takes no text.
func (f *RowFocus[T]) TypedRune(rune) {}

// TypedKey presses the item on Space, and moves the focus in the row on the arrow
// keys, Home and End.
func (f *RowFocus[T]) TypedKey(ev *event.KeyEvent) {
	if ev.Name == event.KeySpace {
		f.Press()
		return
	}
	f.Row.TypedKey(f.Item, ev.Name)
}

// ActivatedByKey reports that Space presses the item.
func (f *RowFocus[T]) ActivatedByKey(ev *event.KeyEvent) bool { return ev.Name == event.KeySpace }

// NoSoftKeyboard reports true: the item takes no text, so a phone shows no on-screen
// keyboard for it.
func (f *RowFocus[T]) NoSoftKeyboard() bool { return true }

// SkippedByTab reports whether Tab passes the item: the row is one stop.
func (f *RowFocus[T]) SkippedByTab() bool { return f.Row.Skips(f.Item) }

// DropFocus takes the keyboard focus away from whatever has it, for a click on w.
// The desktop driver leaves the focus alone for a click on a focusable.
func DropFocus(w core.CanvasObject) {
	if c := bellui.CurrentApp().Driver().CanvasForObject(w); c != nil {
		c.Focus(nil)
	}
}
