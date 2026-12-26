// Package v2cost measures what each way of guarding an accessor costs.
// Behind docs/design/v2-foundation.md. Not for merge.
package v2cost

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/belluikit/bellui/internal/thread"
)

type w struct {
	mu   sync.Mutex
	rw   sync.RWMutex
	size [2]float32
	text string
	at   atomic.Pointer[string]
	mark uint8
	node *node
}

type node struct {
	parent *node
	dirty  uint8
	theme  any
}

type sizer interface{ Size() [2]float32 }

//go:noinline
func (o *w) fieldCall() string { return o.text }
func (o *w) inlined() string   { return o.text }
func (o *w) owned() string {
	if !thread.IsMainGoroutine() {
		panic("off main")
	}
	return o.text
}
func (o *w) mutexed() string   { o.mu.Lock(); s := o.text; o.mu.Unlock(); return s }
func (o *w) rwmutexed() string { o.rw.RLock(); s := o.text; o.rw.RUnlock(); return s }
func (o *w) atomicd() string   { return *o.at.Load() }
func (o *w) Size() [2]float32  { return o.size }

func (o *w) set(s string) {
	if o.text == s {
		return
	}
	o.text = s
	for n := o.node; n != nil && n.dirty == 0; n = n.parent {
		n.dirty = 1
	}
}

var (
	sinkS string
	sinkF [2]float32
)

func chain(n int) *node {
	var p *node
	for i := 0; i < n; i++ {
		p = &node{parent: p}
	}
	return p
}

func BenchmarkGet(b *testing.B) {
	thread.SetMainGoroutine()
	s := "x"
	o := &w{text: s}
	o.at.Store(&s)
	var i sizer = o
	b.Run("field", func(b *testing.B) {
		for b.Loop() {
			sinkS = o.text
		}
	})
	b.Run("accessor-inlined", func(b *testing.B) {
		for b.Loop() {
			sinkS = o.inlined()
		}
	})
	b.Run("accessor-call", func(b *testing.B) {
		for b.Loop() {
			sinkS = o.fieldCall()
		}
	})
	b.Run("interface-call", func(b *testing.B) {
		for b.Loop() {
			sinkF = i.Size()
		}
	})
	b.Run("owner-check", func(b *testing.B) {
		thread.SetMainGoroutine()
		for b.Loop() {
			sinkS = o.owned()
		}
	})
	b.Run("mutex", func(b *testing.B) {
		for b.Loop() {
			sinkS = o.mutexed()
		}
	})
	b.Run("rwmutex", func(b *testing.B) {
		for b.Loop() {
			sinkS = o.rwmutexed()
		}
	})
	b.Run("atomic-pointer", func(b *testing.B) {
		for b.Loop() {
			sinkS = o.atomicd()
		}
	})
}

func BenchmarkSet(b *testing.B) {
	vals := [2]string{"a", "b"}
	o := &w{node: chain(20)}
	b.Run("mark-already-dirty", func(b *testing.B) {
		i := 0
		for b.Loop() {
			o.set(vals[i&1])
			i++
		}
	})
	b.Run("mark-20-ancestors", func(b *testing.B) {
		i := 0
		for b.Loop() {
			for n := o.node; n != nil; n = n.parent {
				n.dirty = 0
			}
			o.set(vals[i&1])
			i++
		}
	})
	b.Run("unchanged", func(b *testing.B) {
		for b.Loop() {
			o.set(o.text)
		}
	})
}

// Contended: the loop reads while another goroutine writes.
func BenchmarkContended(b *testing.B) {
	run := func(name string, write, read func(*w)) {
		b.Run(name, func(b *testing.B) {
			o := &w{text: "x"}
			s := "x"
			o.at.Store(&s)
			stop := make(chan struct{})
			var wg sync.WaitGroup
			wg.Add(1)
			go func() {
				defer wg.Done()
				for {
					select {
					case <-stop:
						return
					default:
						write(o)
					}
				}
			}()
			for b.Loop() {
				read(o)
			}
			close(stop)
			wg.Wait()
		})
	}
	run("mutex", func(o *w) { o.mu.Lock(); o.text = "y"; o.mu.Unlock() }, func(o *w) { sinkS = o.mutexed() })
	run("rwmutex", func(o *w) { o.rw.Lock(); o.text = "y"; o.rw.Unlock() }, func(o *w) { sinkS = o.rwmutexed() })
}
