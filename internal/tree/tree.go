// Package tree knows which object holds which, and which canvas an object is
// on. Each object carries a Node that points at its parent's, so a question
// about an object reads the way up and nothing else (#2154).
//
// An object whose children may have changed is marked. A question first brings
// the marked objects up to date, so an answer is right at once after a change,
// and not only from the next frame on.
//
// Only the goroutine that owns the widgets calls it, so it has no lock.
package tree

import (
	"fmt"
	"slices"
	"unsafe"

	"github.com/belluikit/bellui/v2/core"
)

// Node is an object's place in the tree. The base types hold one by value.
// Its zero value is ready to use.
type Node struct {
	obj    core.CanvasObject
	parent *Node
	kids   []core.CanvasObject // the children as last seen, in this node's own storage
	listed uint64              // the sync that last listed it
	queued bool                // in pending
	cut    bool                // its children do not point here: see cutLinks

	top core.Canvas // the canvas it is a root of, nil for most

	on core.Canvas // the canvas it is on, right while at == epoch
	at uint64

	settled core.Canvas // the canvas it was on at the last Settle
}

// Host is an object that carries a node. An object of a type that has none
// takes no place in the tree, and neither do its children under it.
type Host interface{ TreeNode() *Node }

var (
	// Children lists an object's children without creating a renderer. Package
	// cache sets it, as it holds the renderers.
	Children = func(core.CanvasObject) []core.CanvasObject { return nil }

	epoch   uint64 = 1 // counts the changes that can change an answer
	syncs   uint64
	pending []*Node // marked, not up to date yet
	moved   []*Node // may have joined or left a canvas since Settle
	busy    bool
)

// Of returns obj's node, or nil when it has none.
func Of(obj core.CanvasObject) *Node {
	// A nil pointer in the interface has no node to give. Its type is not
	// known here, and this runs for every object of every walk: no reflect.
	if (*[2]unsafe.Pointer)(unsafe.Pointer(&obj))[1] == nil {
		return nil
	}
	h, ok := obj.(Host)
	if !ok {
		return nil
	}
	n := h.TreeNode()
	if n != nil && n.obj == nil {
		n.obj = obj
		n.mark() // nothing is known of its children yet
	}
	return n
}

func (n *Node) mark() {
	if !n.queued {
		n.queued = true
		pending = append(pending, n)
	}
}

// queueLimit is how many nodes wait before Mark settles by itself.
const queueLimit = 1024

// Mark records that obj's children may have changed.
func Mark(obj core.CanvasObject) {
	n := Of(obj)
	if n == nil {
		return
	}
	n.mark()
	// A frame empties both queues. Without one, as while a phone app is in the
	// background, they would hold everything the app makes and drops.
	if !busy && (len(pending) >= queueLimit || len(moved) >= queueLimit) {
		Settle()
	}
}

// Flush brings every marked object up to date.
func Flush() {
	if busy || len(pending) == 0 {
		return
	}
	busy = true
	defer func() { busy = false }()
	for i := 0; i < len(pending); i++ { // linking a new object adds to it
		n := pending[i]
		n.queued = false
		n.sync()
	}
	clear(pending)
	pending = pending[:0]
}

// sync reads n's children, and links those that came and unlinks those that
// went.
func (n *Node) sync() {
	n.cut = false
	now := Children(n.obj)
	if slices.Equal(now, n.kids) {
		// Another parent may have taken a child and given it back. Or it took
		// the child for good, and n is off screen and still lists it: a canvas
		// then goes before none.
		for _, o := range now {
			c := Of(o)
			if c == nil || c.parent == n {
				continue
			}
			if c.parent == nil || c.parent.canvas() == nil || n.canvas() != nil {
				c.link(n, o)
			}
		}
		return
	}
	syncs++
	for _, o := range now {
		if c := Of(o); c != nil {
			c.listed = syncs
			if c.parent != n || c.obj != o {
				c.link(n, o)
			}
		}
	}
	for _, o := range n.kids {
		if c := Of(o); c != nil && c.parent == n && c.listed != syncs {
			c.link(nil, o)
		}
	}
	had := len(n.kids)
	n.kids = append(n.kids[:0], now...)
	if len(now) < had {
		clear(n.kids[len(now):had]) // hold nothing that went
	}
}

// link puts n, the node of o, under p, or under nothing.
func (n *Node) link(p *Node, o core.CanvasObject) {
	n.obj, n.parent = o, p
	if n.cut {
		n.mark() // its children point at it again
	}
	epoch++
	var there core.Canvas
	if p != nil {
		there = p.settled
	}
	if n.settled != there { // else what is above has its own entry
		moved = append(moved, n)
	}
}

// Parent returns the object that holds obj, or nil.
func Parent(obj core.CanvasObject) core.CanvasObject {
	n := Of(obj)
	Flush()
	if n == nil || n.parent == nil {
		return nil
	}
	return n.parent.obj
}

// Canvas returns the canvas obj is on, or nil.
func Canvas(obj core.CanvasObject) core.Canvas {
	n := Of(obj)
	Flush()
	if n == nil {
		return nil
	}
	return n.canvas()
}

func (n *Node) canvas() core.Canvas {
	if n.at == epoch {
		return n.on
	}
	n.at = epoch
	switch {
	case n.top != nil: // whatever still lists it: a canvas shows it here
		n.on = n.top
	case n.parent != nil:
		n.on = n.parent.canvas()
	default:
		n.on = nil
	}
	return n.on
}

// SetRoot puts obj at the top of a tree on c: its content, its menu or an
// overlay.
func SetRoot(obj core.CanvasObject, c core.Canvas) {
	if n := Of(obj); n != nil && c != nil {
		n.obj = obj
		n.setTop(c)
	}
}

// ClearRoot takes obj off the top of c. It does nothing when another canvas
// has taken obj since.
func ClearRoot(obj core.CanvasObject, c core.Canvas) {
	if n := Of(obj); n != nil && c != nil && n.top == c {
		n.setTop(nil)
	}
}

// DropCanvas takes its roots off c, as its window closes. No frame of c
// follows, so it settles too.
func DropCanvas(c core.Canvas) {
	if t, ok := c.(interface{ ObjectTrees() []core.CanvasObject }); ok {
		for _, o := range t.ObjectTrees() {
			ClearRoot(o, c)
		}
	}
	Settle()
}

func (n *Node) setTop(c core.Canvas) {
	if n.top == c {
		return
	}
	n.top = c
	if c != nil && n.cut {
		n.mark()
	}
	epoch++
	moved = append(moved, n)
}

// Settle takes the links out of what left its canvas since the last Settle. A
// canvas calls it once a frame.
func Settle() {
	Flush()
	for i := 0; i < len(moved); i++ {
		n := moved[i]
		had := n.settled != nil
		n.settle()
		if !had || n.settled != nil {
			continue
		}
		// The app may have moved n under something no canvas has taken. That
		// must let go too, or taking it in later would not reach n's children.
		for p := n.parent; p != nil && !p.cut; {
			up := p.parent
			p.cutLinks()
			p = up
		}
	}
	clear(moved)
	moved = moved[:0]
}

func (n *Node) settle() {
	c := n.canvas()
	if n.settled == c {
		return // and so is all under it: what differs has its own entry
	}
	n.settled = c
	for _, o := range n.kids {
		if k := Of(o); k != nil && k.parent == n {
			k.settle()
		}
	}
	if c == nil {
		n.cutLinks()
	}
}

// cutLinks makes n's children stop pointing at it. An object the app keeps
// from an old screen would otherwise keep all of that screen in memory. Being
// linked again, or put on a canvas, takes the children back.
func (n *Node) cutLinks() {
	for _, o := range n.kids {
		if k := Of(o); k != nil && k.parent == n {
			k.parent = nil
		}
	}
	n.kids, n.cut, n.on, n.at = nil, true, nil, 0
	epoch++
}

// Walked is told by a walk of the objects that it found child under the object
// of n. When the tree has child elsewhere, one of two things happened. Another
// object listed child since: the walk is what is on screen, so it decides. Or
// n's children changed and nothing announced it, as when a renderer changes
// them outside its Layout and Refresh: the tree takes that in here, a frame
// late, and Bellui's own tests fail on it.
func (n *Node) Walked(child core.CanvasObject) {
	if n == nil || n.cut {
		return // n is not on a canvas: it is drawn or searched by itself
	}
	c := Of(child)
	if c == nil || c.parent == n {
		return
	}
	Flush()
	if c.parent == n || n.cut {
		return
	}
	if slices.Contains(n.kids, child) {
		c.link(n, child)
		return
	}
	if strict {
		in := "nothing"
		if c.parent != nil {
			in = fmt.Sprintf("%T", c.parent.obj)
		}
		panic(fmt.Sprintf("bellui: a %T is in a %T, and the object tree has it in %s: "+
			"its children changed and tree.Mark was not called", child, n.obj, in))
	}
	n.mark()
}
