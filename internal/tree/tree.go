// Package tree is the v2 prototype's object tree: each object carries a Node
// that knows its parent. Behind docs/design/v2-foundation.md. Not for merge.
//
// A structural change marks the object whose children changed (Mark). A
// question about an object first brings the marked ones up to date, so it is
// right between a change and the next frame, and then reads the parents.
// It has no lock: the owner goroutine makes every call.
package tree

import (
	"slices"
	"unsafe"

	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/geo"
)

// Node is an object's place in the tree. The base types hold one by value.
type Node struct {
	obj    core.CanvasObject
	parent *Node
	kids   []core.CanvasObject // the children parent links were last set from
	seen   uint64              // the sync that last listed it
	queued bool
	cut    bool // off its canvas, its children no longer point here

	canvas core.Canvas // a root's
	Theme  any         // the scope that starts here, nil for most
	Themed *Node       // on a theme's owner: the node whose Theme it set

	// answers, right while at == epoch
	at     uint64
	root   *Node
	scoped *Node // nearest node with a Theme, itself included

	DirAt     uint64 // the direction answer's, kept by internal/driver
	Dir, Text int
	DirIn     bool

	last core.Canvas // what Attached was last told

	ans [2]answer // to HeightForWidth, the latest first
	min geo.Size  // a primitive's, when it last asked to be painted

	told    any // the last answer to ThemeOf
	hasTold bool
}

// Host is an object that carries a node.
type Host interface{ TreeNode() *Node }

// Attacher is told when it joins a canvas, and Detacher when it leaves one.
// Moving within a canvas tells neither.
type (
	Attacher interface{ Attached(core.Canvas) }
	Detacher interface{ Detached() }
)

var (
	epoch   uint64 = 1
	syncNo  uint64
	pending []*Node
	busy    bool
	moved   []*Node // whose parent or canvas changed since Settle
	roots   []*Node

	// Children lists an object's children, from what exists. Package cache sets it.
	Children func(core.CanvasObject) []core.CanvasObject

	// counters for the bench
	Marks, Syncs, Links, Asks int
	// Steals counts objects linked to a new parent while the old one still listed them.
	Steals int
)

// Of returns obj's node, nil when its type has none.
func Of(obj core.CanvasObject) *Node {
	if (*[2]uintptr)(unsafe.Pointer(&obj))[1] == 0 {
		return nil // nil, or a nil pointer in the interface
	}
	h, ok := obj.(Host)
	if !ok {
		return nil
	}
	n := h.TreeNode()
	if n == nil {
		return nil
	}
	if n.obj == nil {
		n.obj = obj
		n.mark() // its children are not known yet
	}
	return n
}

func (n *Node) mark() {
	if !n.queued {
		n.queued = true
		pending = append(pending, n)
	}
}

// Mark records that obj's children may have changed.
func Mark(obj core.CanvasObject) {
	Marks++
	if n := Of(obj); n != nil {
		n.mark()
	}
}

// Flush brings the marked objects up to date.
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

func (n *Node) sync() {
	Syncs++
	now := Children(n.obj)
	if slices.Equal(now, n.kids) {
		// A child may have been taken by another parent and given back.
		for _, o := range now {
			if c := Of(o); c != nil && c.parent != n {
				c.link(n, o)
			}
		}
		return
	}
	n.Touch()
	syncNo++
	no, same := syncNo, 0
	for same < len(now) && same < len(n.kids) && now[same] == n.kids[same] {
		same++
	}
	old := n.kids
	for _, o := range now {
		if c := Of(o); c != nil {
			c.seen = no
			if c.parent != n || c.obj != o {
				c.link(n, o)
			}
		}
	}
	for _, o := range old[same:] {
		if c := Of(o); c != nil && c.parent == n && c.seen != no {
			c.link(nil, o)
		}
	}
	tail := len(old)
	n.kids = append(old[:same], now[same:]...)
	if len(n.kids) < tail {
		clear(n.kids[len(n.kids):tail])
	}
}

// Added links obj, just appended to parent's children, at no cost that grows
// with them.
func Added(parent, obj core.CanvasObject) {
	n := Of(parent)
	if n == nil {
		return
	}
	if n.queued || busy || n.cut {
		n.mark()
		return
	}
	if c := Of(obj); c != nil {
		c.link(n, obj)
	}
	n.kids = append(n.kids, obj)
	n.Touch()
}

func (n *Node) link(p *Node, o core.CanvasObject) {
	if checkPath != "" && p != nil && n.parent != nil && n.parent != p && slices.Contains(Children(n.parent.obj), o) {
		Steals++
	}
	Links++
	n.obj, n.parent = o, p
	n.rejoin()
	epoch++
	moved = append(moved, n)
}

// rejoin takes the children back after a cut.
func (n *Node) rejoin() {
	if n.cut {
		n.cut = false
		n.mark()
	}
}

func (n *Node) resolve() {
	if n.at == epoch {
		return
	}
	n.at = epoch
	if n.parent == nil {
		n.root, n.scoped = n, canvasThemes[n.canvas]
	} else {
		n.parent.resolve()
		n.root, n.scoped = n.parent.root, n.parent.scoped
	}
	if n.Theme != nil {
		n.scoped = n
	}
}

func ask(obj core.CanvasObject) *Node {
	Asks++
	n := Of(obj)
	Flush()
	if n != nil {
		n.resolve()
	}
	return n
}

// Canvas is the canvas obj is on, nil for none.
func Canvas(obj core.CanvasObject) core.Canvas {
	if n := ask(obj); n != nil {
		return n.root.canvas
	}
	return nil
}

// ThemeOf is the theme scope obj sits in, nil for none.
func ThemeOf(obj core.CanvasObject) any {
	n := ask(obj)
	if n == nil {
		return nil
	}
	n.told, n.hasTold = n.theme(), true
	return n.told
}

func (n *Node) theme() any {
	if n.scoped != nil {
		return n.scoped.Theme
	}
	return nil
}

// SetTheme starts a theme scope at obj, or ends it with nil.
func SetTheme(obj core.CanvasObject, th any) *Node {
	n := Of(obj)
	if n != nil && n.Theme != th {
		n.Theme = th
		epoch++
		ResetHeights()
	}
	return n
}

// canvasThemes holds the theme of each canvas that has one of its own: every
// tree on it, pop-ups included, starts in that scope.
var canvasThemes = map[core.Canvas]*Node{}

// SetCanvasTheme gives c a theme of its own, or takes it away with nil.
func SetCanvasTheme(c core.Canvas, th any) {
	if th == nil {
		delete(canvasThemes, c)
	} else {
		canvasThemes[c] = &Node{Theme: th}
	}
	epoch++
	ResetHeights()
}

// Asked is obj's node, up to date, for a caller that keeps answers on it.
func Asked(obj core.CanvasObject) *Node { return ask(obj) }

// Epoch counts the changes to the tree.
func Epoch() uint64 { return epoch }

// Parent is the node above.
func (n *Node) Parent() *Node { return n.parent }

// Obj is the node's object.
func (n *Node) Obj() core.CanvasObject { return n.obj }

// SetRoot puts obj at the top of a tree on c; a nil c takes it off.
func SetRoot(obj core.CanvasObject, c core.Canvas) {
	n := Of(obj)
	if n == nil || n.canvas == c {
		return
	}
	n.canvas = c
	if c != nil {
		n.rejoin()
	}
	epoch++
	moved = append(moved, n)
	roots = slices.DeleteFunc(roots, func(r *Node) bool { return r == n })
	if c != nil {
		roots = append(roots, n)
	}
}

// DropCanvas takes every root off c, as its window closes.
func DropCanvas(c core.Canvas) {
	delete(canvasThemes, c)
	for _, n := range slices.Clone(roots) {
		if n.canvas == c {
			SetRoot(n.obj, nil)
		}
	}
}

// Settle tells objects that joined or left a canvas since the last Settle.
// The canvas calls it once a frame.
func Settle() {
	Flush()
	for len(moved) > 0 {
		m := moved
		moved = nil
		for _, n := range m {
			n.tell()
		}
		again := rethemed
		rethemed = nil
		for _, o := range again {
			Rethemes++
			o.Refresh()
		}
	}
}

// rethemed are the objects that joined a canvas and had looked up their theme
// before, when the answer was another: a menu measured before it is shown.
var (
	rethemed []core.CanvasObject
	Rethemes int
)

func (n *Node) tell() {
	n.resolve()
	c := n.root.canvas
	if n.last == c {
		return // so is everything under it: what differs has its own entry
	}
	n.last = c
	if c == nil {
		if d, ok := n.obj.(Detacher); ok {
			d.Detached()
		}
	} else if a, ok := n.obj.(Attacher); ok {
		a.Attached(c)
	}
	if c != nil && n.hasTold && n.told != n.theme() {
		rethemed = append(rethemed, n.obj)
	}
	kids := n.kids
	for _, o := range kids {
		if k := Of(o); k != nil && k.parent == n {
			k.tell()
		}
	}
	if c != nil {
		return
	}
	// Off the canvas: cut the links, or an object the app keeps from an old
	// screen would keep all of that screen.
	for _, o := range kids {
		if k := Of(o); k != nil && k.parent == n {
			k.parent = nil
		}
	}
	n.kids, n.cut, n.root, n.scoped, n.at = nil, true, nil, nil, 0
	epoch++
}

// MadeFor puts o, not placed yet, under the object it is being made for, so
// it is measured in that place's theme. Placing it settles its real parent.
func MadeFor(o, parent core.CanvasObject) {
	n, p := Of(o), Of(parent)
	if n != nil && p != nil && n.parent == nil && n.canvas == nil {
		n.link(p, o)
	}
}

// Shown is the canvas obj is on, and whether it and all above it are visible.
func Shown(obj core.CanvasObject) (core.Canvas, bool) {
	n := ask(obj)
	if n == nil {
		return nil, false
	}
	for p := n; p != nil; p = p.parent {
		if !p.obj.Visible() {
			return n.root.canvas, false
		}
	}
	return n.root.canvas, true
}
