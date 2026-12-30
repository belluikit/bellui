package dagwidget

import "slices"

// callback is one event of a widget: the handler the app sets and the listeners
// it adds. F is their function type. The zero value has none.
//
// Bellui's own widgets use internal/listen, which this module can't import.
type callback[F any] struct {
	handler   F
	handled   bool // handler is one, and not nil
	listeners []*listener[F]
}

type listener[F any] struct {
	f       F
	removed bool
}

// set replaces the handler. handled says whether f is one: F can't be compared
// with nil here.
func (c *callback[F]) set(f F, handled bool) {
	c.handler, c.handled = f, handled
}

// add adds a listener and returns what removes it. Calling that again does
// nothing.
func (c *callback[F]) add(f F) (remove func()) {
	l := &listener[F]{f: f}
	c.listeners = append(c.listeners, l)
	return func() {
		if l.removed {
			return
		}
		l.removed = true
		// A new slice, as fire may be going through this one.
		c.listeners = slices.DeleteFunc(slices.Clone(c.listeners), func(o *listener[F]) bool { return o == l })
	}
}

// heard reports whether anything is called when the event fires.
func (c *callback[F]) heard() bool { return c.handled || len(c.listeners) > 0 }

// fire passes the handler to call, then each listener in the order they were
// added. One added meanwhile waits for the next event, and a removed one is not
// called any more.
func (c *callback[F]) fire(call func(F)) {
	listeners := c.listeners
	if c.handled {
		call(c.handler)
	}
	for _, l := range listeners {
		if !l.removed {
			call(l.f)
		}
	}
}
