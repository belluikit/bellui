package pipeline

import "sync"

// wake lets a paused loop sleep until something it waits on changes, instead
// of looking every 10 ms (#1712). A waiter takes C before it checks what it
// waits on, then blocks on it: Notify closes the channel it took, so a change
// made between the check and the block still wakes it.
type wake struct {
	mu sync.Mutex
	ch chan struct{}
}

// C returns a channel that closes at the next Notify.
func (w *wake) C() <-chan struct{} {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.ch == nil {
		w.ch = make(chan struct{})
	}
	return w.ch
}

// Notify wakes every waiter.
func (w *wake) Notify() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.ch != nil {
		close(w.ch)
		w.ch = nil
	}
}
