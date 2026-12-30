// Package listen holds what is called when an event of a widget fires.
//
// Bellui's own widgets use bellui's internal/listen, which this module can't
// import.
package listen

import "slices"

// Callback is one event of a widget: the handler the app sets and the listeners
// it adds. F is their function type. The zero value has none.
type Callback[F any] struct {
	handler   F
	handled   bool // handler is one, and not nil
	listeners []*listener[F]
}

type listener[F any] struct {
	f       F
	removed bool
}

// Handler returns the handler, or nil.
func (c *Callback[F]) Handler() F { return c.handler }

// Handled reports whether there is a handler.
func (c *Callback[F]) Handled() bool { return c.handled }

// Heard reports whether anything is called when the event fires.
func (c *Callback[F]) Heard() bool { return c.handled || len(c.listeners) > 0 }

// Set replaces the handler. handled says whether f is one: F can't be compared
// with nil here.
func (c *Callback[F]) Set(f F, handled bool) {
	c.handler, c.handled = f, handled
}

// Add adds a listener and returns what removes it. Calling that again does
// nothing.
func (c *Callback[F]) Add(f F) (remove func()) {
	l := &listener[F]{f: f}
	c.listeners = append(c.listeners, l)
	return func() {
		if l.removed {
			return
		}
		l.removed = true
		// A new slice, as Fire may be going through this one.
		c.listeners = slices.DeleteFunc(slices.Clone(c.listeners), func(o *listener[F]) bool { return o == l })
	}
}

// Fire passes the handler to call, then each listener in the order they were
// added. One added meanwhile waits for the next event, and a removed one is not
// called any more.
func (c *Callback[F]) Fire(call func(F)) {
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
