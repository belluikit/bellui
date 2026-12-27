//go:build accessibility

package accessibility

import "github.com/belluikit/bellui/v2/core"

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
