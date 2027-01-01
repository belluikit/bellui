// Package tree knows which object holds which, and which canvas, theme and
// direction an object is in. Each object carries a Node that points at its
// parent's, so a question about an object reads the way up and nothing else
// (#2154). A theme or a direction that applies to part of a screen is one value
// on the node where that part starts.
//
// An object whose children may have changed is marked. A question first brings
// the marked objects up to date, so an answer is right at once after a change,
// and not only from the next frame on.
//
// What a widget holds is known once it has a renderer. Asking makes none, so
// what is under a widget not laid out or drawn yet has no place until then.
//
// Only the goroutine that owns the widgets calls it, so it has no lock.
package tree

import (
	"fmt"
	"reflect"
	"slices"
	"unsafe"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/internal/own"
)

// Node is an object's place in the tree. The base types hold one by value.
// Its zero value is ready to use.
type Node struct {
	obj    core.CanvasObject
	parent *Node
	kids   []core.CanvasObject // the children as last seen, in this node's own storage
	listed uint64              // the sync that last listed it

	top   core.Canvas // the canvas it is a root of, nil for most
	theme *Theme      // applies to it and what it holds, nil for most
	lent  *Node       // whose theme it has while it has no parent: see MadeFor

	keeper *Node // whose part it is while it has no parent: see Keep

	// The answers, right while at == epoch, with sd.
	at uint64
	on core.Canvas
	in *Theme

	settled core.Canvas // the canvas it was on at the last Settle
	themed  uint64      // the theme it was in then, 0 off a canvas
	told    uint64      // the theme it was last told it is in
	ready   core.Canvas // the canvas it was made ready for: see Ready

	kept *heights // the answers to how tall it is, nil until one is kept

	// Small ones together: every object on a screen has a node.
	dirs     Dirs   // applies to what it holds, zero for most
	sd       Dirs   // the answer for it: see at
	queued   bool   // in pending
	marked   bool   // in marked
	change   Change // since it was last up to date, 0 for none: see Later
	loud     bool   // that change may have changed its size
	cut      bool   // its children do not point here: see cutLinks
	asked    bool   // it has asked for a theme
	restyle  bool   // told another since it was last refreshed
	left     bool   // it has been on a canvas, and left it
	stale    bool   // refreshed since it left
	foreign  bool   // kept in foreign
	held     bool   // the answer: it is attached, see at
	looked   bool   // in fresh or waiting
	pinned   bool   // attached wherever it is: see Pin
	bare     bool   // it lost its renderer: see Bare
	plain    bool   // it gave its MinSize as its height at a width: see Widened
	quiet    bool   // see Quiet
	widening bool   // see Widening
	measured bool   // see Measured
	sure     bool   // each child points here, and was not taken since: see sync
	holds    bool   // something under it may keep an answer: see holdsKept
}

// Object returns the object n is the node of, or nil while nobody has put it
// anywhere or asked about it.
func (n *Node) Object() core.CanvasObject { return n.obj }

type refreshing struct {
	n *Node
	// top says something under n is out of date. n lays that out, so it is
	// refreshed first, and that is often all it takes.
	top bool
}

// outdated reports whether what n last drew is not right where it is now.
func (n *Node) outdated() bool {
	n.resolve()
	return n.on != nil && (n.stale || n.restyle || n.asked && n.told != n.in.id())
}

// Theme is a theme for part of a screen. ID tells it from every other, and is
// not 0. Value is the caller's.
type Theme struct {
	ID    uint64
	Value any
}

// Dirs are the layout and text directions for part of a screen, as the
// numbers of bellui.Direction, which this package cannot name. 0 is the one
// around it.
type Dirs struct{ Layout, Text int8 }

// within is d inside out: what d leaves automatic is out's.
func (d Dirs) within(out Dirs) Dirs {
	if d.Layout == 0 {
		d.Layout = out.Layout
	}
	if d.Text == 0 {
		d.Text = out.Text
	}
	return d
}

// Host is an object that carries a node, as every type built on one of
// Bellui's bases does. The tree keeps the node of any other while it is on a
// canvas, in foreign.
type Host interface{ TreeNode() *Node }

var (
	// Children lists an object's children without creating a renderer. Package
	// cache sets it, as it holds the renderers.
	Children = func(core.CanvasObject) []core.CanvasObject { return nil }

	epoch   uint64 = 1 // counts the changes that can change an answer
	syncs   uint64
	pending []*Node // marked, not up to date yet
	moved   []*Node // may have joined or left a canvas or a theme since Settle
	busy    bool

	// refresh are objects to refresh at the next Settle: they joined a canvas
	// or a theme that is not the one they last drew with, or were refreshed
	// while they were on no canvas to hear of it.
	refresh []refreshing

	// rivals are the nodes that listed a node too when another took it, until
	// the next Settle finds that they no longer do.
	rivals = map[*Node][]*Node{}

	// foreign holds the nodes of objects that carry none themselves.
	foreign = map[core.CanvasObject]*Node{}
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
		return foreign[obj] // nil unless take gave it one
	}
	n := h.TreeNode()
	if n != nil && n.obj == nil {
		n.obj = obj
		n.mark() // nothing is known of its children yet
	}
	return n
}

// take is Of for an object that is given a place, so one that carries no node
// gets one here. Settle takes it back when obj is on no canvas.
func take(obj core.CanvasObject) *Node {
	n := Of(obj)
	if n != nil || (*[2]unsafe.Pointer)(unsafe.Pointer(&obj))[1] == nil {
		return n
	}
	if _, ok := obj.(Host); ok {
		return nil // it has a node to give, and gave none
	}
	n = &Node{obj: obj, foreign: true}
	foreign[obj] = n
	n.mark()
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
	if reading != nil {
		n.onlyReads()
	}
	n.mark()
	// A frame empties both queues. Without one, as while a phone app is in the
	// background, they would hold everything the app makes and drops.
	if !busy && (len(pending) >= queueLimit || len(moved) >= queueLimit) {
		settleAll()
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
		if n.sure {
			return // most refreshes, and an object may have thousands (#2179)
		}
		sure := true
		// Another parent may have taken a child and given it back. Or it took
		// the child for good, and n is off screen and still lists it: a canvas
		// then goes before none.
		for _, o := range now {
			c := take(o)
			sure = sure && c != nil && c.within(o)
			if c == nil || c.parent == n {
				continue
			}
			if c.parent == nil || c.parent.canvas() == nil || n.canvas() != nil {
				c.link(n, o)
				n.Changed() // it did not hear of c's changes until now
			} else {
				c.rival(n)
				sure = false
			}
		}
		n.sure = sure
		return
	}
	n.sure = false
	n.Changed()
	syncs++
	for _, o := range now {
		if c := take(o); c != nil {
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

// within reports whether n is part of obj's own memory. It is then obj's node for
// good. A struct that embeds a pointer to a widget has that widget's node, and has
// another when the pointer is set to another widget.
func (n *Node) within(obj core.CanvasObject) bool {
	t := reflect.TypeOf(obj)
	if n.foreign || t.Kind() != reflect.Pointer {
		return false
	}
	at := uintptr((*[2]unsafe.Pointer)(unsafe.Pointer(&obj))[1])
	return uintptr(unsafe.Pointer(n))-at < t.Elem().Size()
}

// link puts n, the node of o, under p, or under nothing.
func (n *Node) link(p *Node, o core.CanvasObject) {
	if p == nil {
		// A widget synced in the middle of its refresh still lists what it has
		// already given to another, and takes it back until it is done. The
		// other's own list did not change, so it has to look again.
		if len(rivals) > 0 {
			for _, r := range rivals[n] {
				r.mark()
			}
			delete(rivals, n)
		}
	} else if n.parent != nil && n.parent != p {
		n.rival(n.parent)
		n.parent.sure = false
	}
	n.obj, n.parent = o, p
	if n.holds || n.kept != nil {
		p.holdsKept()
	}
	if n.cut {
		n.mark() // its children point at it again
	}
	epoch++
	var there core.Canvas
	var themed uint64
	if p != nil {
		there, themed = p.settled, p.themed
	}
	if there != nil && n.theme != nil {
		themed = n.theme.ID
	}
	// Else what is above has its own entry.
	if n.settled != there || n.themed != themed || n.foreign {
		moved = append(moved, n)
	} else if p == nil && n.left {
		n.look() // it may have been in something kept
	}
}

// rival notes that r lists n too, or did until now.
func (n *Node) rival(r *Node) {
	if !slices.Contains(rivals[n], r) {
		rivals[n] = append(rivals[n], r)
	}
}

// settleRivals keeps only the rivals that still list what they lost. The rest
// would be held in memory for nothing.
func settleRivals() {
	for n, all := range rivals {
		all = slices.DeleteFunc(all, func(r *Node) bool {
			return r == n.parent || !slices.Contains(r.kids, n.obj)
		})
		if len(all) == 0 {
			delete(rivals, n)
		} else {
			rivals[n] = all
		}
	}
}

// Parent returns the object that holds obj, or nil.
func Parent(obj core.CanvasObject) core.CanvasObject {
	CatchUpAll()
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

// CanvasNow is [Canvas] for an app that asks: what is marked may hold obj once
// it is up to date. A change that looks for the canvas to report to uses Canvas,
// or each would bring everything up to date.
func CanvasNow(obj core.CanvasObject) core.Canvas {
	n := Of(obj)
	if n == nil {
		return nil
	}
	Flush()
	n.find()
	return n.canvas()
}

// Shown returns the canvas obj is on, or nil, and whether obj and everything
// that holds it is visible.
func Shown(obj core.CanvasObject) (core.Canvas, bool) {
	n := Of(obj)
	Flush()
	if n == nil {
		return nil, false
	}
	for p := n; p != nil; p = p.above() {
		if !p.obj.Visible() {
			return n.canvas(), false
		}
	}
	return n.canvas(), true
}

// Covered reports whether something that holds obj is hidden. Unlike [Shown] it
// leaves obj itself out: one that was just hidden has to go from the screen.
func Covered(obj core.CanvasObject) bool {
	n := Of(obj)
	Flush()
	if n == nil {
		return false
	}
	for p := n.above(); p != nil; p = p.above() {
		if !p.obj.Visible() {
			return true
		}
	}
	return false
}

// ThemeOf returns the theme for the part of a screen obj is in, or nil where
// the app's applies.
func ThemeOf(obj core.CanvasObject) *Theme {
	n := Of(obj)
	Flush()
	if n == nil {
		return nil
	}
	n.find()
	n.resolve()
	// Being told is not being refreshed: measuring asks too, and leaves what
	// was drawn before as it is.
	n.restyle = n.restyle || n.asked && n.told != n.in.id()
	n.asked, n.told = true, n.in.id()
	return n.in
}

func (t *Theme) id() uint64 {
	if t == nil {
		return 0
	}
	return t.ID
}

// SetTheme makes t the theme of obj and what it holds, or with nil the one
// around it again. What is on a canvas is refreshed at its next frame.
func SetTheme(obj core.CanvasObject, t *Theme) {
	n := Of(obj)
	if n == nil || n.theme == t {
		return
	}
	n.theme = t
	n.Changed()
	epoch++
	moved = append(moved, n)
}

// canvasThemes holds the theme of each canvas that has one of its own.
var canvasThemes = map[core.Canvas]*Theme{}

// SetCanvasTheme makes t the theme of all there is and will be on c, its
// pop-ups included, or with nil the app's again. An object's own (SetTheme)
// wins for what it holds. What c shows is refreshed at its next frame.
// DropCanvas forgets it.
func SetCanvasTheme(c core.Canvas, t *Theme) {
	if canvasThemes[c] == t {
		return
	}
	if t == nil {
		delete(canvasThemes, c)
	} else {
		canvasThemes[c] = t
	}
	epoch++
	for _, o := range rootsOf(c) {
		if n := Of(o); n != nil && n.top == c {
			moved = append(moved, n)
		}
	}
}

// ThemeOfCanvas returns the theme SetCanvasTheme gave c, or nil.
func ThemeOfCanvas(c core.Canvas) *Theme {
	return canvasThemes[c]
}

// rootsOf returns the top objects of c's trees.
func rootsOf(c core.Canvas) []core.CanvasObject {
	if t, ok := c.(interface{ ObjectTrees() []core.CanvasObject }); ok {
		return t.ObjectTrees()
	}
	return nil
}

// MadeFor gives obj, which is not placed yet, the theme parent is in until it
// is. A collection makes and measures a row before it lists it.
func MadeFor(obj, parent core.CanvasObject) {
	n, p := Of(obj), Of(parent)
	if n == nil || p == nil || n == p || n.lent == p {
		return
	}
	n.lent = p
	epoch++
}

// Directions returns the directions that apply to obj where it sits. Those
// SetDirections gave obj itself apply to what it holds.
func Directions(obj core.CanvasObject) Dirs {
	CatchUpAll()
	n := Of(obj)
	Flush()
	if n == nil {
		return Dirs{}
	}
	n.resolve()
	return n.sd
}

// SetDirections makes d the directions of what obj holds.
func SetDirections(obj core.CanvasObject, d Dirs) {
	n := Of(obj)
	if n == nil && d != (Dirs{}) {
		// An overlay is given its directions before it is shown. One that
		// carries no node keeps them until the next Settle.
		if n = take(obj); n != nil {
			moved = append(moved, n)
		}
	}
	if n != nil && n.dirs != d {
		n.dirs = d
		n.Changed()
		epoch++
	}
}

// OwnDirections returns what SetDirections gave obj.
func OwnDirections(obj core.CanvasObject) Dirs {
	if n := Of(obj); n != nil {
		return n.dirs
	}
	return Dirs{}
}

// Restyled is told that obj is being refreshed, so what it shows is right for
// the theme it is in now.
func Restyled(obj core.CanvasObject) {
	n := Of(obj)
	if n == nil || !n.asked {
		return
	}
	Flush()
	n.resolve()
	n.restyle, n.told = false, n.in.id()
}

// Refreshed is told that obj, on no canvas, was refreshed. A canvas it was on
// may still hold what it drew, so it is refreshed there when it comes back.
func Refreshed(obj core.CanvasObject) {
	if n := Of(obj); n != nil && n.left {
		n.stale = true
	}
}

// Ready reports whether obj was made ready for canvas c already, and notes
// that it now is. Leaving a canvas forgets it.
func Ready(obj core.CanvasObject, c core.Canvas) bool {
	n := Of(obj)
	if n == nil {
		return false
	}
	was := n.ready == c
	n.ready = c
	return was
}

func (n *Node) canvas() core.Canvas {
	n.resolve()
	return n.on
}

// above is the node that holds n where a canvas shows it: none for a root,
// whatever else still lists it.
func (n *Node) above() *Node {
	if n.top != nil {
		return nil
	}
	return n.parent
}

func (n *Node) resolve() {
	if n.at == epoch {
		return
	}
	n.at = epoch
	n.on, n.in, n.sd, n.held = n.top, nil, Dirs{}, n.top != nil || n.pinned
	if n.top != nil {
		n.in = canvasThemes[n.top]
	}
	if p := n.above(); p != nil {
		p.resolve()
		n.on, n.in, n.sd, n.held = p.on, p.in, p.dirs.within(p.sd), p.held || n.pinned
	} else if n.top == nil {
		if n.lent != nil {
			n.lent.resolve()
			n.in = n.lent.in
		}
		if n.keeper != nil {
			n.keeper.resolve()
			n.held = n.held || n.keeper.held
		}
	}
	if n.theme != nil {
		n.in = n.theme
	}
}

// SetRoot puts obj at the top of a tree on c: its content, its menu or an
// overlay.
func SetRoot(obj core.CanvasObject, c core.Canvas) {
	if obj == nil || c == nil {
		return
	}
	if n := take(obj); n != nil {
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
	for _, o := range rootsOf(c) {
		ClearRoot(o, c)
	}
	delete(canvasThemes, c)
	settleAll()
	finish()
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

// Settle takes the links out of what left its canvas since the last Settle,
// refreshes what came to a canvas or a theme it did not last draw for, tells
// the objects that joined or left a canvas, and releases the renderers of what
// is on none. A canvas calls it in every frame.
//
// Before that it brings every marked object up to date. Those told, or a
// renderer destroyed, can mark more, which belong to this frame as well.
func Settle() {
	for range 8 {
		CatchUpAll()
		settleAll()
		for len(refresh) > 0 {
			refreshAll()
			settleAll()
		}
		finish()
		if len(marked) == 0 || updating > 0 {
			return
		}
	}
}

func refreshAll() {
	Begin()
	defer End()
	now := refresh
	refresh = nil
	for _, r := range now {
		if r.n.outdated() || r.top && r.n.canvas() != nil {
			r.n.stale, r.n.restyle, r.n.told = false, false, r.n.in.id()
			r.n.obj.Refresh()
			Flush()
		}
	}
}

// settleAll is Settle without the refreshes and what finish does, which wait
// for the next one.
func settleAll() {
	Flush()
	for i := 0; i < len(moved); i++ {
		n := moved[i]
		had, first := n.settled != nil, len(refresh)
		n.settle()
		if len(refresh) > first && refresh[first].n != n {
			refresh = slices.Insert(refresh, first, refreshing{n, true})
		}
		if n.foreign && n.settled == nil && foreign[n.obj] == n {
			delete(foreign, n.obj)
		}
		if had && n.settled == nil && !n.held {
			n.cutAbove()
		}
		if i == len(moved)-1 {
			Flush() // an object that carries no node was taken in: it has children
		}
	}
	clear(moved)
	moved = moved[:0]
	settleRivals()
}

func (n *Node) settle() {
	n.resolve()
	c, themed := n.on, uint64(0)
	if c != nil {
		themed = n.in.id()
	}
	if n.settled == c && n.themed == themed {
		return // and so is all under it: what differs has its own entry
	}
	came := n.settled != c
	n.settled, n.themed = c, themed
	if came {
		n.ready = nil
		n.hear()
		if c != nil && n.change != 0 && !n.marked {
			n.wait() // changed while it was away
		}
	}
	if c == nil {
		n.left = true
		n.parted()
	} else if n.outdated() {
		refresh = append(refresh, refreshing{n: n})
	}
	for _, o := range n.kids {
		k := Of(o)
		if k == nil && c != nil {
			if k = take(o); k != nil {
				k.link(n, o) // Settle let go of it while n was on no canvas
				continue
			}
		}
		if k != nil && k.parent == n {
			k.settle()
			if k.foreign && c == nil {
				delete(foreign, o)
			}
		}
	}
	if c == nil && !n.held {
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
	n.kids, n.cut, n.on, n.in, n.at = nil, true, nil, nil, 0
	epoch++
}

// cutAbove cuts what the app moved n under, once n is cut: something no canvas
// has taken. That must let go too, or taking it in later would not reach n's
// children.
func (n *Node) cutAbove() {
	for p := n.parent; p != nil && !p.cut; {
		up := p.parent
		p.cutLinks()
		p = up
	}
}

// Walked is told by a walk of the objects that it found child under the object
// of n. When the tree has child elsewhere, one of two things happened. Another
// object listed child since: the walk is what is on screen, so it decides. Or
// n's children changed and nothing announced it, as when a renderer changes
// them outside its Layout and Refresh: the tree takes that in here, a frame
// late, and builds that check panic on it.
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
		n.Changed() // it did not hear of c's changes until now
		return
	}
	if own.Enabled {
		in := "nothing"
		if c.parent != nil {
			in = fmt.Sprintf("%T", c.parent.obj)
		}
		panic(fmt.Sprintf("bellui: a %T is in a %T, and the object tree has it in %s: "+
			"its children changed and nothing said so. Change them in the renderer's Refresh or Layout, "+
			"never in Objects, or call Refresh after it (in Bellui's own code, tree.Mark)", child, n.obj, in))
	}
	n.mark()
}
