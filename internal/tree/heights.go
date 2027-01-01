package tree

import (
	"fmt"
	"sync/atomic"
	"unsafe"

	"github.com/belluikit/bellui/v2/core"
)

// A node keeps its object's last two answers to "how tall are you at this
// width" (#2161). Changed drops them, with those of everything above it. It is
// told of what can change a height: a refresh, other children, a min size set,
// being shown or hidden. A new width drops nothing, except above an object that
// can't say its height at a width: see Widened. A repaint drops nothing.
//
// Under the ci build tag every kept answer is worked out again when it is asked
// for, and a wrong one panics.

// heights are the answers kept on a node, all worked out under the same things.
type heights struct {
	gen   uint64 // 0 for none
	theme uint64
	around
	w, h [2]float32 // the latest first
	n    int8
}

// around is what applies where the code runs, and not where the object is: the
// theme and the directions pushed around a layout.
type around struct {
	theme ThemeWords
	dirs  Dirs
}

// ThemeWords are the words of a theme's interface, to tell one from another: a
// theme may be of a type that can't be compared.
type ThemeWords [2]unsafe.Pointer

func ambient() around { return around{AmbientTheme(), AmbientDirs()} }

var (
	// AmbientTheme and AmbientDirs return what is around the caller. The
	// packages that hold them set these, as this one can't import them.
	AmbientTheme = func() ThemeWords { return ThemeWords{} }
	AmbientDirs  = func() Dirs { return Dirs{} }

	heightGen atomic.Uint64 // starts at 1, see init; themes can change on any goroutine

	asking    *Node  // whose height is being worked out
	refreshed *Node  // the outermost object in a refresh now
	unheard   uint64 // counts the questions to objects that would not tell the asker of a change
	keeps     uint64 // counts the answers kept
	dropped   uint64 // keeps as refreshed's refresh began

	checking = strict // work every kept answer out again
)

func init() { heightGen.Store(1) }

// CheckHeights turns the check of kept answers on or off, and returns what it
// was. With it on no answer is taken as it is, so a test of which are, or of how
// fast that is, turns it off.
func CheckHeights(on bool) (was bool) {
	was, checking = checking, on
	return was
}

// ResetHeights drops every answer. It is for what any height may depend on: the
// app's theme, the fonts, a canvas's scale, the way the device is held.
func ResetHeights() { heightGen.Add(1) }

// Question is one that no kept answer was there for.
type Question struct {
	n       *Node
	width   float32
	asker   *Node
	unheard uint64

	check bool    // there was one,
	kept  float32 // this, and it is being checked
}

// Ask looks up how tall obj is at width, and reports whether the answer is
// kept. If not, work it out and give it to [Question.Answer].
func Ask(obj core.CanvasObject, width float32) (q Question, height float32, ok bool) {
	n := Of(obj)
	if n == nil {
		return q, 0, false
	}
	Flush()
	if asking != nil && !n.under(asking) {
		unheard++
	}
	if h := n.kept; h != nil && !n.cut && h.gen == heightGen.Load() && h.theme == n.themeID() && h.around == ambient() {
		for i := range h.n {
			if h.w[i] != width {
				continue
			}
			if !checking {
				return q, h.h[i], true
			}
			q.check, q.kept = true, h.h[i]
		}
	}
	q.n, q.width, q.asker, q.unheard = n, width, asking, unheard
	asking = n
	return q, 0, false
}

// Answer keeps height as the answer to q, and returns it. byWidth says that the
// object knows how its height follows its width, and did not just give the
// height of its MinSize.
func (q *Question) Answer(height float32, byWidth bool) float32 {
	n := q.n
	if n == nil {
		return height
	}
	asking = q.asker
	n.plain = !byWidth
	if q.check && differ(height, q.kept) {
		panic(fmt.Sprintf("bellui: the height of a %T at width %v was kept as %v, and is %v: "+
			"it changed, and neither it nor what it holds was refreshed", n.obj, q.width, q.kept, height))
	}
	Flush() // working it out can make renderers, which bring children
	if q.unheard != unheard {
		return height // a change would not be heard of here
	}
	h := n.kept
	if h == nil {
		h = &heights{}
		n.kept = h
	}
	gen, theme, now := heightGen.Load(), n.themeID(), ambient()
	if h.gen != gen || h.theme != theme || h.around != now {
		*h = heights{gen: gen, theme: theme, around: now}
	}
	if h.n > 0 && h.w[0] != q.width {
		h.w[1], h.h[1], h.n = h.w[0], h.h[0], 2
	}
	h.w[0], h.h[0], h.n = q.width, height, max(h.n, 1)
	keeps++
	n.parent.holdsKept()
	return height
}

func (n *Node) themeID() uint64 {
	n.resolve()
	return n.in.id()
}

// under reports whether n is somewhere under p.
func (n *Node) under(p *Node) bool {
	for n = n.parent; n != nil; n = n.parent {
		if n == p {
			return true
		}
	}
	return false
}

// Changed is told that the height of n's object may have changed, and drops the
// answers it is part of.
func (n *Node) Changed() {
	for ; n != nil && !n.quiet; n = n.parent {
		n.measured = false
		if n.kept != nil {
			n.kept.gen = 0
		}
		// Another object lists n too, and is not told: rare, so drop all.
		if len(rivals) > 0 && len(rivals[n]) > 0 {
			ResetHeights()
		}
	}
}

// Changed is [Node.Changed] for obj's node.
func Changed(obj core.CanvasObject) {
	if n := Of(obj); n != nil {
		n.Changed()
	}
}

// Refreshing is told that n's object starts a refresh, and drops the answers of
// what it holds too: a refresh often lays them out, and so asks them, before it
// refreshes them. Give what it returns to [Node.DoneRefreshing].
func (n *Node) Refreshing() (r Refresh) {
	r.within, r.dropped = refreshed, dropped
	if !n.quiet {
		n.Changed()
		// What is under an object that is being refreshed was dropped with it,
		// unless it was asked again since: a container lays its children out
		// before it refreshes them. A container tells of each child as it
		// refreshes it; a widget may change what it holds and not tell.
		if refreshed == nil || !n.under(refreshed) {
			refreshed, dropped = n, keeps
			n.dropUnder()
		} else if _, widget := n.obj.(core.Widget); widget && keeps != dropped {
			n.dropUnder()
		}
	}
	r.keeps = keeps
	return r
}

// Refresh is a refresh that has begun: see [Node.Refreshing].
type Refresh struct {
	within  *Node
	dropped uint64
	keeps   uint64
}

// DoneRefreshing ends r. Answers asked for in the middle of it go as well.
func (n *Node) DoneRefreshing(r Refresh) {
	refreshed, dropped = r.within, r.dropped
	if keeps != r.keeps {
		n.Changed()
	}
}

// holdsKept notes on n, and on all above it, that something they hold keeps an
// answer. Where that is noted already, it is noted above too: see link.
func (n *Node) holdsKept() {
	for ; n != nil && !n.holds; n = n.parent {
		n.holds = true
	}
}

// dropUnder drops the answers of all that n holds. Most refreshes find none, and
// an object may hold thousands (#2179).
func (n *Node) dropUnder() {
	if !n.holds {
		return
	}
	n.holds = false
	for _, o := range n.kids {
		if k := Of(o); k != nil && k.parent == n {
			if k.kept != nil {
				k.kept.gen = 0
			}
			k.dropUnder()
		}
	}
}

// Quiet makes n's object, and what it holds, change without a word while on is
// true, and returns what it was. It is for a refresh that changes no height, as
// when text wraps again for the width it was given.
func (n *Node) Quiet(on bool) (was bool) {
	was, n.quiet = n.quiet, on
	return was
}

// Drawn is told that a canvas primitive asks to be drawn again. That changes no
// height, as a new min size is announced when it is set. But a type that embeds
// the primitive may have a MinSize of its own, and this is all there is to hear
// of a change in it.
func (n *Node) Drawn(primitive core.CanvasObject) {
	if n.obj != nil && n.obj != primitive {
		n.Changed()
	}
}

// Widening is told that n's object is getting another width, and Widened that
// it has been laid out at it.
//
// The answers above it allowed for that, with one exception: an object that only
// knows its MinSize, which may have followed the width. If it did, the answers
// it is part of go. They are then a frame late, and not wrong for good.
func (n *Node) Widening() { n.widening = true }

// Widened ends what Widening began.
func (n *Node) Widened() {
	n.widening = false
	if n.plain && !n.stillRight(n.obj.MinSize().Height) {
		n.Changed()
	}
	n.widenedIn()
}

// WidenedLayout is Widened for a container. Its layout has to answer by width,
// but may give the height of its MinSize all the same, so it is asked again.
func (n *Node) WidenedLayout(l core.Layout, objs []core.CanvasObject) {
	n.widening = false
	if h := n.kept; l != nil && h != nil && h.gen == heightGen.Load() && !n.stillRight(l.HeightForWidth(objs, h.w[0])) {
		n.Changed()
	}
	n.widenedIn()
}

// widenedIn finds what holds n and only knows its MinSize.
func (n *Node) widenedIn() {
	for n = n.parent; n != nil; n = n.parent {
		if n.plain {
			if !n.widening { // else it looks for itself when it is done
				n.Changed()
			}
			return
		}
	}
}

// stillRight reports whether the latest answer kept is height.
func (n *Node) stillRight(height float32) bool {
	h := n.kept
	return h != nil && h.gen == heightGen.Load() && !differ(h.h[0], height)
}

func differ(a, b float32) bool { return a-b > 0.01 || b-a > 0.01 }

// Remeasured is told that a canvas found obj to have another MinSize. Nothing
// else tells of a change in an object with none of Bellui's bases.
func Remeasured(obj core.CanvasObject) {
	if n := Of(obj); n != nil && (n.foreign || n.plain) {
		n.Changed()
	}
}

// Repainted is told that obj, which is no primitive, asks to be drawn again. A
// widget or a container of Bellui's announced it if it was refreshed. For an
// object with none of Bellui's bases this may be all that is heard of a change.
func Repainted(obj core.CanvasObject) {
	if n := Of(obj); n != nil && n.foreign {
		n.Changed()
	}
}
