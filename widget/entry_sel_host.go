package widget

import (
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/driver/mobile"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
)

// entrySelectionHost is the Entry as the host of its own selectable (#1564).
// While the Entry has a selection, the selectable is one of the content's
// objects, under the pointer and deeper than the Entry, so a driver hands it
// pointer input meant for the Entry: a long-press, a click, a drag. Driving
// its own model, it moved the selection anchor it shares with the Entry and
// left the Entry's caret where it was, so a second long-press stretched the
// old selection to the finger and a click into a selection did not move the
// caret. As RichEntry's host does, this passes each event on to the Entry,
// with its position moved from the selectable's coordinates to the Entry's,
// so the Entry sees what it sees when the pointer reaches it directly.
type entrySelectionHost struct {
	e *Entry
}

var (
	_ selectableHost          = entrySelectionHost{}
	_ mobile.Touchable        = entrySelectionHost{}
	_ event.LongPressable     = entrySelectionHost{}
	_ event.SecondaryTappable = entrySelectionHost{}
	_ desktop.Mouseable       = entrySelectionHost{}
	_ event.DragClaimer       = entrySelectionHost{}
)

// inEntry is point p, in the selectable's coordinates, in the Entry's. The
// selectable sits at the content's origin, and the content in the scroll, or
// in the Entry itself when it does not scroll, as entryRenderer.Layout places
// them. It reads those places rather than asking the driver, which knows the
// selectable only while it is one of the content's objects: a press that
// clears the selection takes it out, while the drag that follows still comes
// to it.
func (h entrySelectionHost) inEntry(p geo.Position) geo.Position {
	e := h.e
	p = p.Add(e.sel.Position()).Add(e.content.Position())
	if !e.contentUnscrolled() {
		p = p.Add(e.scroller.Position())
	}
	return p
}

func (h entrySelectionHost) point(ev *event.PointEvent) *event.PointEvent {
	moved := *ev
	moved.Position = h.inEntry(ev.Position)
	return &moved
}

func (h entrySelectionHost) Tapped(ev *event.PointEvent)       { h.e.Tapped(h.point(ev)) }
func (h entrySelectionHost) DoubleTapped(ev *event.PointEvent) { h.e.DoubleTapped(h.point(ev)) }

func (h entrySelectionHost) TappedSecondary(ev *event.PointEvent) {
	h.e.TappedSecondary(h.point(ev))
}

func (h entrySelectionHost) LongPressed(ev *event.PointEvent) { h.e.LongPressed(h.point(ev)) }

func (h entrySelectionHost) Dragged(d *event.DragEvent) {
	moved := *d
	moved.Position = h.inEntry(d.Position)
	h.e.Dragged(&moved)
}

func (h entrySelectionHost) DragEnd() { h.e.DragEnd() }

func (h entrySelectionHost) ClaimsDrag(d geo.Delta) bool { return h.e.ClaimsDrag(d) }

func (h entrySelectionHost) TouchDown(m *mobile.TouchEvent) {
	moved := *m
	moved.Position = h.inEntry(m.Position)
	h.e.TouchDown(&moved)
}

func (h entrySelectionHost) TouchUp(m *mobile.TouchEvent)     { h.e.TouchUp(m) }
func (h entrySelectionHost) TouchCancel(m *mobile.TouchEvent) { h.e.TouchCancel(m) }

func (h entrySelectionHost) MouseDown(m *desktop.MouseEvent) {
	moved := *m
	moved.Position = h.inEntry(m.Position)
	h.e.MouseDown(&moved)
}

// MouseUp is not passed on: the selectable takes no release for its host
// (selectable.MouseUp), and the Entry's DragEnd ends a drag-select that
// selected nothing.
func (h entrySelectionHost) MouseUp(*desktop.MouseEvent) {}
