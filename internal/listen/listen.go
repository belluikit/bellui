// Package listen holds the listeners of a widget's event, such as those
// Button.AddTappedListener adds (#2126).
package listen

import (
	"slices"

	"github.com/belluikit/bellui/v2/internal/own"
)

// List is the listeners of one event, in the order they were added. F is their
// function type. The zero value has none.
//
// It belongs to the goroutine that owns the widgets, like the widget it is in.
type List[F any] struct {
	entries []*entry[F]
}

type entry[F any] struct {
	f       F
	removed bool
}

// Add adds f and returns what removes it. Calling that again does nothing.
func (l *List[F]) Add(f F) (remove func()) {
	own.Check()
	e := &entry[F]{f: f}
	l.entries = append(l.entries, e)
	return func() {
		own.Check()
		if e.removed {
			return
		}
		e.removed = true
		// A new slice, as Each may be going through this one.
		l.entries = slices.DeleteFunc(slices.Clone(l.entries), func(o *entry[F]) bool { return o == e })
	}
}

// Each passes every listener to call. A listener may add and remove others
// meanwhile: an added one waits for the next event, and a removed one is not
// called any more.
func (l *List[F]) Each(call func(F)) {
	for _, e := range l.entries {
		if !e.removed {
			call(e.f)
		}
	}
}

// Empty reports whether nothing listens.
func (l *List[F]) Empty() bool { return len(l.entries) == 0 }
