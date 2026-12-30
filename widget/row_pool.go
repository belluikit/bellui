package widget

import (
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/internal/tree"
)

// rowPool holds the rows and cells a collection scrolled out of view, to use
// again. They stay attached, with their renderers, for as long as the
// collection is, and go when it leaves its window (#740).
//
// It is not a sync.Pool: that one drops rows at a garbage collection without
// saying so, and their renderers would stay.
type rowPool[T core.CanvasObject] struct {
	free []T
}

// put keeps o, which keeper no longer shows.
func (p *rowPool[T]) put(o T, keeper core.CanvasObject) {
	tree.Keep(o, keeper)
	p.free = append(p.free, o)
}

// get takes a row out, if there is one.
func (p *rowPool[T]) get() (o T, ok bool) {
	last := len(p.free) - 1
	if last < 0 {
		return o, false
	}
	var none T
	o, p.free[last] = p.free[last], none
	p.free = p.free[:last]
	return o, true
}

// keptBy makes o a part of owner that owner does not always list, such as the
// selection of a text: it has its renderer for as long as owner is attached.
func keptBy[T core.CanvasObject](o T, owner core.CanvasObject) T {
	tree.Keep(o, owner)
	return o
}

// drain lets go of every row.
func (p *rowPool[T]) drain() {
	for _, o := range p.free {
		tree.Keep(o, nil)
	}
	p.free = nil
}
