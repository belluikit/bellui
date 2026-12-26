package common

import "sync"

// v2pend holds the refreshes asked for since the last frame.
type v2pend struct {
	mu       sync.Mutex
	list     []func()
	flushing bool
	ran      int
}

// Pend keeps f for the next frame, and asks for one. While the pending ones
// run it reports false: a refresh they ask for runs at once.
func (c *Canvas) Pend(f func()) bool {
	c.v2.mu.Lock()
	if c.v2.flushing {
		c.v2.mu.Unlock()
		return false
	}
	c.v2.list = append(c.v2.list, f)
	c.v2.mu.Unlock()
	c.SetDirty()
	return true
}

func (c *Canvas) flushPending() {
	c.v2.mu.Lock()
	list := c.v2.list
	c.v2.list = nil
	c.v2.flushing = true
	c.v2.mu.Unlock()
	defer func() { c.v2.mu.Lock(); c.v2.flushing = false; c.v2.mu.Unlock() }()
	for _, f := range list {
		f()
	}
}
