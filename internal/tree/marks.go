package tree

import (
	"slices"
	"sync/atomic"

	"github.com/belluikit/bellui/v2/core"
)

// An object that changed is marked, and brought up to date once: before the
// next frame, or before the first question that depends on it, whichever comes
// first (#2162). So five changes in one handler redraw it once.
//
// While an update runs (a frame's layout, a refresh, a Resize) nothing waits.
// What a renderer refreshes there is part of that update, and it reads the
// result right after. Nor does a refresh on no canvas, where no frame would run
// it. Laying a container out waits there too: only a question about the place
// of what it holds can tell.

// Change is what a mark says changed. The greater one includes the lesser.
type Change uint8

const (
	// Paint is a change of how an object looks, such as a colour. Its size is
	// not asked for again.
	Paint Change = iota + 1
	// Arrange is a change of what a container holds: it has to be laid out,
	// and its children need no refresh.
	Arrange
	// Layout is any other change, such as another text.
	Layout
)

var (
	marked   []*Node      // in no order; one may be up to date already
	waiters  atomic.Int32 // len(marked), for a look that costs nothing
	blind    int          // how many of them may hold something the tree has not seen
	updating int          // how many updates run, one inside the other
	painting int          // and how many of them only paint

	remeasured uint64 // see Remeasures

	// Drawable reports whether obj can be brought up to date without making a
	// renderer. Package cache sets it, as it holds the renderers.
	Drawable = func(core.CanvasObject) bool { return true }

	// redraw bring an object up to date. Each of Bellui's base types adds one,
	// which reports whether the object is of its type.
	redraw []func(core.CanvasObject, Change) bool
)

// RegisterRedraw adds f, which brings an object up to date after a change if it
// is built on f's base type, and reports whether it is.
func RegisterRedraw(f func(core.CanvasObject, Change) bool) { redraw = append(redraw, f) }

// Begin starts an update, in which nothing waits. End ends it.
func Begin() { updating++ }

// End ends what Begin started.
func End() { updating-- }

// Later marks obj, and reports whether it did. If not, the caller brings obj up
// to date itself, now.
func Later(obj core.CanvasObject, c Change) bool {
	if updating > 0 {
		return false
	}
	n := Of(obj)
	if n == nil {
		return false
	}
	if reading != nil {
		n.onlyReads()
	}
	Flush()
	if c != Arrange && n.canvas() == nil {
		return false
	}
	n.change = max(n.change, c)
	if c > Paint && !n.quiet {
		n.loud = true
		n.Changed() // no kept height of it, or of what holds it, is right now
	}
	if !n.marked {
		n.wait()
		n.wantFrame()
	}
	// As for Mark: without a frame the queue would hold all the app makes.
	if len(marked) >= queueLimit {
		CatchUpAll()
	}
	return true
}

func (n *Node) wait() {
	n.marked = true
	marked = append(marked, n)
	if _, ok := n.obj.(core.Widget); ok {
		blind++
	}
	waiters.Store(int32(len(marked)))
}

// wantFrame asks n's canvas for a frame, if n is in sight there.
func (n *Node) wantFrame() {
	c := n.canvas()
	if c == nil {
		return // what brings it to one asks for the frame
	}
	Begin() // Visible is a question too, and would bring n's holder up to date
	defer End()
	for p := n; p != nil; p = p.above() {
		if !p.obj.Visible() {
			return // the frame that shows it brings it up to date (#1061)
		}
	}
	if d, ok := c.(interface{ SetDirty() }); ok {
		d.SetDirty()
	}
}

// Current is told that n's object is brought up to date now, so a mark on it is
// spent.
func (n *Node) Current() { n.change, n.loud = 0, false }

// Arranged is told that n's object, a container, is laid out now. A refresh of
// what it holds, if one was asked for, still has to come.
func (n *Node) Arranged() {
	if n.change == Arrange {
		n.Current()
	}
}

// Painting reports whether a refresh runs now that changes no size.
func Painting() bool { return painting > 0 }

// BeginPaint starts such a refresh of n's object. EndPaint ends it.
func (n *Node) BeginPaint() (wasQuiet bool) {
	painting++
	return n.Quiet(true)
}

// EndPaint ends what BeginPaint started, and takes what that returned.
func (n *Node) EndPaint(wasQuiet bool) {
	painting--
	n.Quiet(wasQuiet)
}

// CatchUp brings obj up to date if it is marked. A question about obj calls it
// first.
func CatchUp(obj core.CanvasObject) {
	if n := Of(obj); n != nil {
		n.catchUp()
	}
}

func (n *Node) catchUp() {
	c := n.change
	if c == 0 {
		return
	}
	if !n.loud {
		// Whoever refreshed it said that no size changes with it.
		defer n.Quiet(n.Quiet(true))
	}
	n.Current()
	Begin()
	defer End()
	for _, f := range redraw {
		if f(n.obj, c) {
			break
		}
	}
	if n.canvas() != nil {
		n.stale = false
	}
}

// Place brings what holds n up to date, as that decides where n is, how large,
// and whether it shows. A question about one of these calls it first. A widget
// itself is brought up to date too: a pop-up sizes itself.
func (n *Node) Place() {
	if waiters.Load() == 0 || updating > 0 || listing > 0 {
		return
	}
	Flush()
	n.find()
	for {
		var top *Node
		if _, ok := n.obj.(core.Widget); ok && n.change != 0 {
			top = n
		}
		for p := n.parent; p != nil; p = p.parent {
			if p.change != 0 {
				top = p
			}
		}
		if top == nil {
			return
		}
		top.catchUp()
		Flush()
	}
}

// find makes sure the tree knows where n is. What a container holds it always
// knows. A widget that changed may list n only once it is up to date.
func (n *Node) find() {
	if blind > 0 && updating == 0 && n.canvas() == nil {
		CatchUpAll()
		Flush()
	}
}

// CatchUpAll brings every marked object up to date. A question that goes
// through a whole tree calls it first, and so does each frame.
func CatchUpAll() {
	if updating > 0 {
		return
	}
	// A refresh can call the app, which can mark again: that is in this frame
	// too. One that marks something every time waits for the next.
	for range 8 {
		if len(marked) == 0 {
			return
		}
		Flush()
		now := marked
		marked = nil
		waiters.Store(0)
		blind = 0
		// The outer ones first: refreshing one often refreshes what it holds.
		slices.SortStableFunc(now, func(a, b *Node) int { return a.depth() - b.depth() })
		for _, n := range now {
			n.marked = false
			// One that left its canvas, or whose window closed, has no renderer,
			// and needs none made for this. It keeps its change for a question,
			// or for its return.
			if n.canvas() == nil && !Drawable(n.obj) {
				continue
			}
			n.catchUp()
		}
	}
}

func (n *Node) depth() (d int) {
	for p := n.parent; p != nil; p = p.parent {
		d++
	}
	return d
}

// Conditions are what a size depends on beside the object: the theme and the
// directions.
type Conditions struct {
	gen, theme uint64
	around
}

// Conditions returns those n's object is under now.
func (n *Node) Conditions() Conditions {
	return Conditions{heightGen.Load(), n.themeID(), ambient()}
}

// Measured is told that n's object said what its smallest size is.
func (n *Node) Measured() { n.measured = true }

// StillMeasured reports whether nothing was told since [Node.Measured] that n's
// object, or what it holds, may have another size.
func (n *Node) StillMeasured() bool { return n.measured }

// Remeasure is told that n's object has another smallest size, or was shown or
// hidden, and that no refresh will say so. Its canvas measures it, and what
// holds it, in the next frame, which it asks for.
func (n *Node) Remeasure() {
	n.Changed()
	remeasured++
	Flush()
	if c, ok := n.canvas().(interface{ Remeasure(core.CanvasObject) }); ok {
		c.Remeasure(n.obj)
	}
	h := n.above() // n itself may be hidden now
	if h == nil {
		h = n
	}
	h.WantFrame()
}

// Remeasure is [Node.Remeasure] for obj.
func Remeasure(obj core.CanvasObject) {
	if n := Of(obj); n != nil {
		n.Remeasure()
	}
}

// Remeasures counts the calls of [Node.Remeasure], for a test of a layout that
// must change nothing.
func Remeasures() uint64 { return remeasured }

// WantFrame asks for a frame, if n's object is in sight on a canvas: it looks
// different now, and no refresh will say so. An update has its frame already.
func (n *Node) WantFrame() {
	if updating > 0 {
		return
	}
	Flush()
	n.wantFrame()
}
