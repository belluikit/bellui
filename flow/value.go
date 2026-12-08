// Package flow provides reactive state management for Bellui applications.
//
// [Value] holds an observable value that notifies listeners when it changes.
// [Derived] computes a value from dependencies and auto-updates when they change.
//
// This package has no Bellui dependencies — it is pure Go with generics.
// Widget binding helpers are in the widget package (widget.BindEntry, etc.).
//
// Example:
//
//	name := flow.New("World")
//	count := flow.New(0)
//
//	greeting := flow.Derive(func() string {
//	    return fmt.Sprintf("Hello %s (%d)", name.Get(), count.Get())
//	}, name, count)
//
//	name.Listen(func(old, new string) {
//	    fmt.Printf("name changed: %q → %q\n", old, new)
//	})
//
//	name.Set("Bellui")   // triggers listener + recomputes greeting
//	count.Set(1)        // recomputes greeting
package flow

import "sync"

// Source is the interface shared by Value and Derived — anything that
// can be listened to for changes.
type Source interface {
	// OnChange registers a callback called when the value changes.
	// Returns an unsubscribe function.
	OnChange(fn func()) func()
}

// Value is an observable value of type T. When the value changes via Set(),
// all registered listeners are notified. Safe for concurrent use.
type Value[T comparable] struct {
	// writeMu orders writers, Set and Modify, so Modify's fn can run without
	// mu: a Get inside it would otherwise never return, and a panic in it left
	// mu locked (#1829).
	writeMu   sync.Mutex
	mu        sync.RWMutex
	value     T
	listeners []listener[T]
	nextID    int
}

// listener is one subscriber. fn receives the value before and after the
// change, both captured under the lock that made it, so a listener sees the
// transition it is told about even when another Set races in.
type listener[T any] struct {
	id int
	fn func(old, new T)
}

// addListener appends fn to *ls under mu and returns the unsubscribe function.
func addListener[T any](mu sync.Locker, ls *[]listener[T], nextID *int, fn func(old, new T)) func() {
	mu.Lock()
	id := *nextID
	*nextID++
	*ls = append(*ls, listener[T]{id: id, fn: fn})
	mu.Unlock()

	return func() {
		mu.Lock()
		defer mu.Unlock()
		for i, l := range *ls {
			if l.id == id {
				*ls = append((*ls)[:i], (*ls)[i+1:]...)
				return
			}
		}
	}
}

// notify calls each listener with the transition. Callers copy ls under the
// lock and call this after releasing it.
func notify[T any](ls []listener[T], old, new T) {
	for _, l := range ls {
		l.fn(old, new)
	}
}

// New creates a Value with the given initial value.
func New[T comparable](initial T) *Value[T] {
	return &Value[T]{value: initial}
}

// Get returns the current value.
func (v *Value[T]) Get() T {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.value
}

// Set updates the value. If the new value differs from the current one,
// all listeners are notified. Safe to call from any goroutine.
func (v *Value[T]) Set(new T) {
	v.writeMu.Lock()
	ls, old, changed := v.store(new)
	v.writeMu.Unlock()

	if changed {
		notify(ls, old, new)
	}
}

// store sets the value under mu, and returns a copy of the listeners to
// notify without the lock, with the value it replaced, unless it is unchanged.
// The caller holds writeMu.
func (v *Value[T]) store(new T) (ls []listener[T], old T, changed bool) {
	v.mu.Lock()
	defer v.mu.Unlock()
	old = v.value
	if old == new {
		return nil, old, false
	}
	v.value = new
	ls = make([]listener[T], len(v.listeners))
	copy(ls, v.listeners)
	return ls, old, true
}

// Listen registers a typed callback that is called whenever the value changes.
// The callback receives the value before and after the change. Returns an
// unsubscribe function.
func (v *Value[T]) Listen(fn func(old, new T)) func() {
	return addListener(&v.mu, &v.listeners, &v.nextID, fn)
}

// OnChange implements Source.
func (v *Value[T]) OnChange(fn func()) func() {
	return addListener(&v.mu, &v.listeners, &v.nextID, func(_, _ T) { fn() })
}

// Modify atomically reads, modifies, and sets the value using the given function.
// Useful for read-modify-write operations:
//
//	count.Modify(func(v int) int { return v + 1 })
//
// fn is called once, and no other Set or Modify runs until it returns. It may
// read the value with Get, but must not Set or Modify the same value, which
// would wait for fn to return. Listeners are notified after fn returns,
// without any lock held. A panic in fn leaves the value unchanged.
func (v *Value[T]) Modify(fn func(T) T) {
	v.writeMu.Lock()
	ls, old, new, changed := func() (ls []listener[T], old, new T, changed bool) {
		defer v.writeMu.Unlock()
		old = v.Get()
		new = fn(old)
		ls, _, changed = v.store(new)
		return ls, old, new, changed
	}()

	if changed {
		notify(ls, old, new)
	}
}
