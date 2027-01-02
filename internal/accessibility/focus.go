//go:build accessibility

package accessibility

import (
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/internal/driver"
)

// focusPart is implemented by an object that has the keyboard focus for another one,
// whose node a screen reader knows: the selection layer of a selectable Label.
type focusPart interface {
	AccessibleFor() core.CanvasObject
}

// FocusedObject returns the object whose node has the focus while f has the keyboard
// focus, or nil if f is nil.
func FocusedObject(f event.Focusable) core.CanvasObject {
	if p, ok := f.(focusPart); ok {
		if obj := p.AccessibleFor(); obj != nil {
			return obj
		}
	}
	obj, _ := f.(core.CanvasObject)
	return obj
}

// Focusable returns what takes the keyboard focus for n, or nil if nothing does.
func (n *Node) Focusable() event.Focusable {
	obj := n.Object
	if n.focusPart != nil {
		obj = n.focusPart
	}
	if !driver.TakesFocus(obj) {
		return nil
	}
	return obj.(event.Focusable)
}

// ActiveDescendant returns the identity of the part that a focusable container
// says the focus is on, or nil when it names none: the focus is then on obj
// itself. It is ARIA's aria-activedescendant (pre-rebrand tracker #688): a data
// grid or a calendar moves a cursor across its cells, and the platform bridge
// puts the assistive tech's focus on the cell instead of the whole container.
func ActiveDescendant(obj core.CanvasObject) any {
	if obj == nil {
		return nil
	}
	if ad, ok := obj.(core.AccessibleActiveDescendant); ok {
		return ad.AccessibleActiveDescendant()
	}
	return nil
}

// NodeFocused reports whether node n carries the keyboard focus for assistive
// tech. Normally that is the node of the focused object. When the object names
// an active descendant (pre-rebrand tracker #688), it is instead the node with
// that identity, or one that reports [core.StateFocused], as the cell the
// cursor is on does.
func NodeFocused(n *Node, focusedObj core.CanvasObject, activeDescendant any) bool {
	if activeDescendant != nil {
		return (n.NodeID != nil && n.NodeID == activeDescendant) || n.State.Has(core.StateFocused)
	}
	return n.Object != nil && n.Object == focusedObj
}
