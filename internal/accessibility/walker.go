//go:build accessibility

package accessibility

import (
	"sort"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/kids"
)

// Node is one element of the semantic tree: the accessibility properties of
// a visible [core.Accessible] object plus its geometry within the canvas.
type Node struct {
	core.AccessibleNode

	// Pos is the object's absolute position in canvas coordinates
	// (device-independent units). Backends convert to screen pixels with
	// internal/scale.ToScreenCoordinate against their canvas.
	Pos geo.Position
	// Size is the object's current size in device-independent units.
	Size geo.Size

	// Clip is the region the clipping ancestors (scrollables, clipping
	// containers and clipping renderers) leave visible: the nearest one's
	// bounds intersected with those above it, in absolute canvas
	// coordinates, valid only when HasClip is true. Backends can use it to
	// cull or trim elements scrolled out of view.
	Clip    geo.Rectangle
	HasClip bool

	// Children are the accessible descendants whose closest accessible
	// ancestor is this node, in tree (reading) order.
	Children []*Node

	// ScrollAncestor is the nearest enclosing object that handles scroll
	// (implements event.Scrollable) — a container.Scroll, or the internal
	// scroller of a List/Tree/Table — or nil when the node is not inside a
	// scroll area. Scroll containers are not themselves accessible nodes, so
	// this is the only handle a flat mobile backend has to route a screen
	// reader's scroll gesture to the right scroller (pre-rebrand tracker #762). Backends that do
	// not scroll (desktop, where the AT scrolls by following focus) ignore it.
	ScrollAncestor core.CanvasObject

	// focusPart is the object inside Object that has the keyboard focus for it, or nil
	// if Object has it itself. See [Node.Focusable].
	focusPart core.CanvasObject
}

// BuildTree walks the given object trees and returns the accessible nodes
// found in them, in tree order (see the package documentation for the
// ordering contract). Invisible objects and their subtrees are skipped.
// Objects that do not implement [core.Accessible] contribute no node but are
// descended through, so their accessible descendants attach to the closest
// accessible ancestor — or become roots of the returned forest.
//
// The walk descends both containers and rendered widgets (renderer objects),
// so accessible widgets inside scroll areas or other widgets' renderers are
// found; positions accumulate the same way the paint and hit-test walks do.
func BuildTree(roots ...core.CanvasObject) []*Node {
	var forest []*Node
	for _, root := range roots {
		if root == nil {
			continue
		}

		var stack []*Node
		var scrollStack []core.CanvasObject // nearest-scrollable-ancestor stack
		var orders orderStack               // containers whose layout declares a reading order
		beforeChildren := func(obj core.CanvasObject, pos geo.Position, clipPos geo.Position, clipSize geo.Size) bool {
			// Capture the enclosing scroller before pushing this object, so a
			// node's ScrollAncestor is a genuine ancestor and never itself.
			var scrollAnc core.CanvasObject
			if len(scrollStack) > 0 {
				scrollAnc = scrollStack[len(scrollStack)-1]
			}
			// Track scrollers whether or not they are accessible (a
			// container.Scroll is not), so items inside them can find them.
			if _, isScroll := obj.(event.Scrollable); isScroll {
				scrollStack = append(scrollStack, obj)
			}

			if p, ok := obj.(focusPart); ok && len(stack) > 0 {
				if top := stack[len(stack)-1]; top.Object == p.AccessibleFor() {
					top.focusPart = obj
				}
			}

			snapshot, ok := core.SnapshotAccessible(obj)
			if ok && snapshot.Role == core.RoleNone && snapshot.Label == "" {
				ok = false // it means nothing by itself, only what is in it
			}
			if !ok {
				// A container is never a node itself (it is not
				// Accessible), so its nodes attach to the stack's top.
				orders.enter(obj, stack, &forest)
				return false
			}

			node := &Node{AccessibleNode: snapshot, Pos: pos, Size: obj.Size(), ScrollAncestor: scrollAnc}
			if clipSize != driver.NoClipBounds {
				node.Clip = geo.Rectangle{Pos: clipPos, Size: clipSize}
				node.HasClip = true
			}

			if len(stack) > 0 {
				parent := stack[len(stack)-1]
				parent.Children = append(parent.Children, node)
			} else {
				forest = append(forest, node)
			}
			stack = append(stack, node)
			return false
		}
		afterChildren := func(obj core.CanvasObject, _ geo.Position, parent core.CanvasObject) {
			orders.leave(obj, parent)
			if len(scrollStack) > 0 && scrollStack[len(scrollStack)-1] == obj {
				scrollStack = scrollStack[:len(scrollStack)-1]
			}
			if len(stack) > 0 && stack[len(stack)-1].Object == obj {
				top := stack[len(stack)-1]
				if top.Role.ChildrenPresentational() {
					// A leaf control (button, checkbox, tab, ...) is one
					// semantic unit: the accessible widgets its renderer is
					// built from only paint it and would duplicate its label
					// or value. A control in it that Tab reaches is not one
					// of those: a button on a tappable card (#2352).
					top.Children = keepDescendants(top.Children, func(c *Node) bool { return c.Focusable() != nil })
				} else if top.Role.NonInteractiveChildrenPresentational() {
					// A text-bearing control drops the internal widgets that
					// paint its value but keeps embedded interactive controls
					// (an Entry's ActionItem button, links in rich text).
					top.Children = keepInteractiveDescendants(top.Children)
				}
				if vp, isProvider := obj.(core.AccessibleVirtualNodeProvider); isProvider {
					// Virtual nodes (e.g. headings inside RichText, pre-rebrand tracker #533) are
					// appended after the prune so it cannot drop them, then the
					// children are re-sorted by position so sequential AT
					// navigation reads headings and links in document order
					// rather than all real nodes first (pre-rebrand tracker #545).
					virtual := vp.AccessibleVirtualNodes()
					for _, v := range virtual {
						// The near-viewport window nodes inherit the provider's
						// clip so backends cull the ones scrolled out of view.
						child := virtualToNode(top, v)
						child.Clip = top.Clip
						child.HasClip = top.HasClip
						top.Children = append(top.Children, child)
					}
					if len(virtual) > 0 && len(top.Children) > len(virtual) {
						sort.SliceStable(top.Children, func(i, j int) bool {
							a, b := top.Children[i], top.Children[j]
							if a.Pos.Y != b.Pos.Y {
								return a.Pos.Y < b.Pos.Y
							}
							return a.Pos.X < b.Pos.X
						})
					}
				}
				stack = stack[:len(stack)-1]
			}
		}

		driver.WalkVisibleObjectTree(root, beforeChildren, afterChildren)
	}
	return forest
}

// virtualToNode converts a semantic node that has no CanvasObject of its own —
// a window node from [core.AccessibleVirtualNodeProvider] or an on-demand cell
// from [core.AccessibleVirtualCellRealizer] — into a wire Node positioned in
// absolute canvas coordinates relative to parent. Its stable identity
// ([core.AccessibleVirtualNode.ID]) rides the shared [core.AccessibleNode.NodeID]
// channel, the same one AccessibleIdentified realized nodes use, so platform
// bridges key virtual and realized elements uniformly. The caller sets Clip:
// window nodes inherit the provider's clip (so off-view ones are culled); a
// realized off-viewport cell carries none (it is delivered outside the walk and
// must never be culled).
func virtualToNode(parent *Node, v core.AccessibleVirtualNode) *Node {
	an := v.AccessibleNode
	an.NodeID = v.ID
	// A virtual node scrolls with its provider: its scroll target is the
	// provider itself when that handles scroll events, else the provider's own
	// nearest enclosing scroller. Without this a virtual cell/heading has no
	// ScrollAncestor at all — the walk only stacks real ancestors — so the
	// mobile backends' AT scroll gesture (pre-rebrand tracker #762 Android, pre-rebrand tracker #952 iOS) would find
	// nothing to page.
	scrollAnc := parent.ScrollAncestor
	if _, ok := parent.Object.(event.Scrollable); ok {
		scrollAnc = parent.Object
	}
	return &Node{
		AccessibleNode: an,
		Pos:            geo.NewPos(parent.Pos.X+v.Pos.X, parent.Pos.Y+v.Pos.Y),
		Size:           v.Size,
		ScrollAncestor: scrollAnc,
	}
}

// keepInteractiveDescendants filters the pruned children of a node whose
// role reports NonInteractiveChildrenPresentational: nodes that expose
// actions or respond to taps survive; purely textual nodes are dropped,
// hoisting any interactive descendants of their own into their place.
func keepInteractiveDescendants(children []*Node) []*Node {
	return keepDescendants(children, func(c *Node) bool { return len(c.Actions) > 0 || isTappable(c.Object) })
}

// keepDescendants returns the nodes nearest to the root that keep wants, in order.
func keepDescendants(children []*Node, keep func(*Node) bool) []*Node {
	var kept []*Node
	for _, c := range children {
		if keep(c) {
			kept = append(kept, c)
			continue
		}
		kept = append(kept, keepDescendants(c.Children, keep)...)
	}
	return kept
}

func isTappable(obj core.CanvasObject) bool {
	_, ok := obj.(event.Tappable)
	return ok
}

// CanvasNodes builds the semantic tree for a whole canvas from CanvasRoots,
// with the canvas-drawn menu (drivers that own one pass it, others pass nil).
// This mirrors what the user perceives as the window's UI and is the entry
// point the desktop backends call.
func CanvasNodes(c core.Canvas, menu core.CanvasObject) []*Node {
	return BuildRoots(CanvasRoots(c, menu))
}

// Root is one tree a canvas exposes to assistive technology.
type Root struct {
	Object core.CanvasObject
	// Within, when not nil, keeps only the nodes whose centre it reports
	// true for, with their ancestors: the content's share of a canvas whose
	// top pop-up leaves it a band, as a drawer below a header does (#1172).
	Within func(geo.Position) bool
}

// CanvasRoots returns the trees of c a screen reader reaches, in reading
// order: the content, then each of extra (a window head, a canvas-drawn
// menu), then the overlays in stacking order. An overlay that does not pass
// input through is a barrier, as it is for a tap
// (driver.FindObjectAtPositionMatching): what is beneath it is inert, and
// the roots start at it (pre-rebrand tracker #807). Only the band such an
// overlay leaves to the content stays reachable beneath it (#1172).
func CanvasRoots(c core.Canvas, extra ...core.CanvasObject) []Root {
	var content []core.CanvasObject
	if root := c.Content(); root != nil {
		content = append(content, root)
	}
	for _, o := range extra {
		if o != nil {
			content = append(content, o)
		}
	}
	overlays := c.Overlays().List()
	var roots []Root
	from := 0
	for i := len(overlays) - 1; i >= 0; i-- {
		if pt, ok := overlays[i].(driver.InputPassThrough); ok && pt.PassesInputThrough() {
			continue
		}
		from = i
		band, ok := overlays[i].(driver.InputPassThroughAt)
		if !ok || !band.PassesInputThroughAt(geo.Position{}) {
			content = nil // the barrier covers the canvas from its top edge
		}
		for _, o := range content {
			roots = append(roots, Root{Object: o, Within: band.PassesInputThroughAt})
		}
		content = nil
		break
	}
	for _, o := range content {
		roots = append(roots, Root{Object: o})
	}
	for _, o := range overlays[from:] {
		roots = append(roots, Root{Object: o})
	}
	return roots
}

// BuildRoots builds the semantic forest of roots, keeping of a root with
// Within only the nodes in it.
func BuildRoots(roots []Root) []*Node {
	var forest []*Node
	for _, r := range roots {
		nodes := BuildTree(r.Object)
		if r.Within != nil {
			nodes = keepWithin(nodes, r.Within)
		}
		forest = append(forest, nodes...)
	}
	return forest
}

// keepWithin drops the nodes whose centre within rejects and that hold no
// node it accepts.
func keepWithin(nodes []*Node, within func(geo.Position) bool) []*Node {
	var kept []*Node
	for _, n := range nodes {
		n.Children = keepWithin(n.Children, within)
		if len(n.Children) > 0 || within(n.Pos.AddXY(n.Size.Width/2, n.Size.Height/2)) {
			kept = append(kept, n)
		}
	}
	return kept
}

// Flatten returns the nodes of the given forest as a single list in tree
// (reading) order, parents before children.
func Flatten(nodes []*Node) []*Node {
	var flat []*Node
	for _, n := range nodes {
		flat = append(flat, n)
		flat = append(flat, Flatten(n.Children)...)
	}
	return flat
}

// ReadingOrderLayout is a layout whose reading order is not the order of its
// container's Objects: [layout.NewBorderLayout] reads its top, leading side,
// centre, trailing side and bottom, while container.NewBorder lists the
// centre objects first (#592). The walker emits a container's children in the
// order ReadingOrder returns instead of child order. Painting order and
// Objects are untouched.
type ReadingOrderLayout interface {
	// ReadingOrder returns objects in reading order. It may leave objects
	// out; those keep their child order after the ones it returns.
	ReadingOrder(objects []core.CanvasObject) []core.CanvasObject
}

// orderFrame records, for one container whose layout is a
// [ReadingOrderLayout], which run of its owner's children each of the
// container's own children produced, so the runs can be put in reading
// order when the container is left.
type orderFrame struct {
	container *bellui.Container
	owner     *Node    // the node the container's nodes attach to; nil means forest
	forest    *[]*Node // the forest, when owner is nil
	start     int      // first index of the container's nodes in the list
	next      int      // first index not yet assigned to a child's run
	runs      map[core.CanvasObject][2]int
}

func (f *orderFrame) list() *[]*Node {
	if f.owner != nil {
		return &f.owner.Children
	}
	return f.forest
}

type orderStack []*orderFrame

// enter starts a frame when obj is a container whose layout declares a
// reading order. stack is the walker's node stack, whose top is the node the
// container's nodes attach to.
func (s *orderStack) enter(obj core.CanvasObject, stack []*Node, forest *[]*Node) {
	c, ok := obj.(*bellui.Container)
	if !ok {
		return
	}
	if _, ok := c.Layout().(ReadingOrderLayout); !ok {
		return
	}
	f := &orderFrame{container: c, forest: forest, runs: map[core.CanvasObject][2]int{}}
	if len(stack) > 0 {
		f.owner = stack[len(stack)-1]
	}
	f.start = len(*f.list())
	f.next = f.start
	*s = append(*s, f)
}

// leave records the run of nodes a child of the innermost frame's container
// produced, and puts the runs in reading order when the container itself is
// left. The walker calls it before pruning the children of the node on top
// of its stack, so the reordered runs are what the pruning sees.
func (s *orderStack) leave(obj, parent core.CanvasObject) {
	if len(*s) == 0 {
		return
	}
	f := (*s)[len(*s)-1]
	if obj == f.container {
		*s = (*s)[:len(*s)-1]
		f.reorder()
		if len(*s) == 0 {
			return
		}
		f = (*s)[len(*s)-1] // the container may be a child of the next one
	}
	if parent == f.container {
		end := len(*f.list())
		f.runs[obj] = [2]int{f.next, end}
		f.next = end
	}
}

func (f *orderFrame) reorder() {
	list := *f.list()
	nodes := list[f.start:]
	if len(nodes) < 2 {
		return
	}
	ordered := make([]*Node, 0, len(nodes))
	take := func(o core.CanvasObject) {
		if r, ok := f.runs[o]; ok {
			delete(f.runs, o) // an object listed twice is read once
			ordered = append(ordered, list[r[0]:r[1]]...)
		}
	}
	for _, o := range f.container.Layout().(ReadingOrderLayout).ReadingOrder(kids.Of(f.container)) {
		take(o)
	}
	for _, o := range kids.Of(f.container) {
		take(o)
	}
	copy(nodes, ordered)
}
