package flow

import "sync"

// Derived is a computed value that automatically recomputes when any of
// its source dependencies change. It implements [Source] so other Derived
// values or listeners can depend on it.
//
//	firstName := flow.New("John")
//	lastName := flow.New("Doe")
//
//	fullName := flow.Derive(func() string {
//	    return firstName.Get() + " " + lastName.Get()
//	}, firstName, lastName)
//
//	fmt.Println(fullName.Get()) // "John Doe"
//	firstName.Set("Jane")
//	fmt.Println(fullName.Get()) // "Jane Doe"
type Derived[T comparable] struct {
	// computeMu runs one recompute at a time. compute ran outside any lock,
	// so with two inputs set on two goroutines an older result could be
	// stored after a newer one (#1829). The recompute that runs last started
	// after every change that triggered one, so it reads them all.
	computeMu sync.Mutex
	mu        sync.RWMutex
	value     T
	compute   func() T
	listeners []listener[T]
	nextID    int
	cancels   []func() // unsubscribe from sources
}

// Derive creates a computed value from a function and its dependencies.
// The function is called immediately to compute the initial value, and
// again whenever any dependency changes.
func Derive[T comparable](compute func() T, deps ...Source) *Derived[T] {
	d := &Derived[T]{
		compute: compute,
		value:   compute(),
	}

	for _, dep := range deps {
		cancel := dep.OnChange(func() {
			d.recompute()
		})
		d.cancels = append(d.cancels, cancel)
	}

	return d
}

// Get returns the current computed value.
func (d *Derived[T]) Get() T {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.value
}

// Listen registers a callback called when the computed value changes. The
// callback receives the value before and after the change. Returns an
// unsubscribe function.
func (d *Derived[T]) Listen(fn func(old, new T)) func() {
	return addListener(&d.mu, &d.listeners, &d.nextID, fn)
}

// OnChange implements Source.
func (d *Derived[T]) OnChange(fn func()) func() {
	return addListener(&d.mu, &d.listeners, &d.nextID, func(_, _ T) { fn() })
}

func (d *Derived[T]) recompute() {
	d.computeMu.Lock()
	ls, old, new, changed := func() (ls []listener[T], old, new T, changed bool) {
		defer d.computeMu.Unlock()
		new = d.compute()

		d.mu.Lock()
		defer d.mu.Unlock()
		old = d.value
		if old == new {
			return nil, old, new, false
		}
		d.value = new
		ls = make([]listener[T], len(d.listeners))
		copy(ls, d.listeners)
		return ls, old, new, true
	}()

	if changed {
		notify(ls, old, new)
	}
}

// Close unsubscribes from all source dependencies.
// After Close, the derived value will no longer update.
// Close may be called more than once, from any goroutine.
func (d *Derived[T]) Close() {
	d.mu.Lock()
	cancels := d.cancels
	d.cancels = nil
	d.mu.Unlock()

	for _, cancel := range cancels {
		cancel()
	}
}
