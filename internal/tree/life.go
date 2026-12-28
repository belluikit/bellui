package tree

import "github.com/belluikit/bellui/v2/core"

// An object is attached while it is on a canvas, and so is what a widget keeps
// at hand without listing it, while that widget is: see Keep. A widget has its
// renderer for that time. Everything here waits for the end of an update, so
// an object that is moved, or taken out and put back, is left alone.

var (
	// Release destroys a widget's renderer. Package cache sets it, as it holds
	// the renderers.
	Release = func(core.CanvasObject) {}

	fresh   []*Node // off canvas perhaps, to look at in the next Settle
	waiting []*Node // off canvas and kept, to look at when something left
	doomed  []*Node // left, and let go of at the end of this update
	someone bool    // something left since waiting was last looked at

	hearing  []core.CanvasObject // may have to be told: see core.Attacher
	attached = map[core.CanvasObject]core.Canvas{}

	finishing bool
)

// Keep makes obj a part of keeper that keeper does not list: a row it will use
// again, or the selection of a text that has none now. Off a canvas, obj
// counts as attached while keeper is. With a nil keeper it is on its own again.
func Keep(obj, keeper core.CanvasObject) {
	n, k := Of(obj), Of(keeper)
	if n == nil || n == k || n.keeper == k {
		return
	}
	n.keeper = k
	epoch++
	if k == nil {
		someone = true
		n.look()
	}
}

// Pin makes obj count as attached wherever it is, or no longer.
func Pin(obj core.CanvasObject, on bool) {
	if n := Of(obj); n != nil && n.pinned != on {
		n.pinned = on
		epoch++
		someone = true
	}
}

// Rendered is told that obj got a renderer. If obj is on no canvas by the end
// of the update, it is released.
func Rendered(obj core.CanvasObject) {
	if n := take(obj); n != nil {
		n.look()
	}
}

// Bare reports, once, whether obj lost its renderer since it was laid out. The
// new one has to lay out again: a Resize to the size obj has does nothing.
func Bare(obj core.CanvasObject) bool {
	n := Of(obj)
	if n == nil || !n.bare {
		return false
	}
	n.bare = false
	return true
}

// Released is told that obj's renderer was destroyed.
func Released(obj core.CanvasObject) {
	if n := Of(obj); n != nil {
		n.bare = true
	}
}

func (n *Node) look() {
	if !n.looked {
		n.looked = true
		fresh = append(fresh, n)
	}
}

func (n *Node) hear() {
	switch n.obj.(type) {
	case core.Attacher, core.Detacher, core.Appearer, core.Disappearer:
		hearing = append(hearing, n.obj)
	}
}

// parted is told that n, just settled, is on no canvas now.
func (n *Node) parted() {
	if !n.held {
		someone = true
		doomed = append(doomed, n)
	} else if n.parent == nil {
		n.look() // what it holds goes with it
	}
}

// sortOut finds out what of fresh, and of waiting when something left, is not
// attached.
func sortOut() {
	all := fresh
	fresh = nil
	if someone {
		all = append(all, waiting...)
		waiting, someone = nil, false
	}
	for _, n := range all {
		n.resolve()
		if n.held && n.on == nil {
			waiting = append(waiting, n) // still looked
			continue
		}
		n.looked = false
		if n.on == nil {
			n.doom()
			if n.cut {
				n.cutAbove()
			}
		}
	}
}

// doom lets go of n, and of what it holds when n was kept: the links under it
// were left when it went off its canvas.
func (n *Node) doom() {
	doomed = append(doomed, n)
	n.hear()
	if !n.left || n.cut {
		return
	}
	for _, o := range n.kids {
		if k := Of(o); k != nil && k.parent == n {
			k.doom()
		}
	}
	n.cutLinks()
}

// finish ends an update: it tells the objects that joined or left a canvas, or
// came into or went out of sight, and releases the renderers of what is not attached.
func finish() {
	if finishing {
		return // called by one of those told
	}
	finishing = true
	defer func() { finishing = false }()
	// Letting go of one can free another. What a call or a Destroy changes
	// without end is left for the next frame.
	for range 8 {
		sortOut()
		tell()
		gone := doomed
		doomed = nil
		for _, n := range gone {
			n.resolve()
			if n.held { // back already, or kept now
				n.look()
				continue
			}
			Release(n.obj)
		}
		settleAll()
		if TellSight() {
			settleAll()
		}
		if len(fresh) == 0 && len(doomed) == 0 && !someone {
			return
		}
	}
}

func tell() {
	all := hearing
	hearing = nil
	for _, o := range all {
		n := Of(o)
		var now core.Canvas
		if n != nil {
			Flush()
			n.resolve()
			if now = n.on; now == nil && n.held {
				continue
			}
		}
		was := attached[o]
		if was == now {
			continue
		}
		if was != nil {
			unwatch(o)
			delete(attached, o)
			if d, ok := o.(core.Detacher); ok {
				d.Detached()
			}
		}
		if now != nil {
			attached[o] = now
			if a, ok := o.(core.Attacher); ok {
				a.Attached(now)
			}
			watch(o)
		}
	}
}
