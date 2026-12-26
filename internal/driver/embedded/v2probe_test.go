package embedded_test

// Probe for docs/design/v2-foundation.md, not for merge: what a goroutine pays
// to change a widget 300 times, and what a frame can see meanwhile.

import (
	"fmt"
	"image"
	"image/color"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/canvas"
	"github.com/belluikit/bellui/container"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/driver/embedded"
	intNoos "github.com/belluikit/bellui/internal/driver/embedded"
	"github.com/belluikit/bellui/widget"
)

// pull keeps its state under a lock; its renderer reads it at refresh time,
// and a setter asks for one refresh however often it is called.
type pull struct {
	widget.BaseWidget
	mu        sync.Mutex
	a, b      int
	pending   atomic.Bool
	refreshes atomic.Int64
	torn      atomic.Int64
}

func (p *pull) set(f func()) {
	p.mu.Lock()
	f()
	p.mu.Unlock()
	if p.pending.CompareAndSwap(false, true) {
		bellui.Do(func() { p.pending.Store(false); p.Refresh() })
	}
}
func (p *pull) SetA(v int) { p.set(func() { p.a = v }) }
func (p *pull) SetB(v int) { p.set(func() { p.b = v }) }
func (p *pull) A() int     { p.mu.Lock(); defer p.mu.Unlock(); return p.a }

func (p *pull) CreateRenderer() core.WidgetRenderer {
	t := canvas.NewText("", color.Black)
	return &pullR{WidgetRenderer: widget.NewSimpleRenderer(t), p: p, t: t}
}

type pullR struct {
	core.WidgetRenderer
	p *pull
	t *canvas.Text
}

func (r *pullR) Refresh() {
	r.p.mu.Lock()
	a, b := r.p.a, r.p.b
	r.p.mu.Unlock()
	r.p.refreshes.Add(1)
	if a != b {
		r.p.torn.Add(1)
	}
	r.t.Text = fmt.Sprint(a, b)
	r.t.Refresh()
}

func TestV2ProbeThreading(t *testing.T) {
	const n = 300
	events := make(chan embedded.Event)
	d := intNoos.NewNoOSDriver(func(image.Image) {}, func(f func()) { f() }, events, squareSize)
	runOn(t, d)
	l, p := widget.NewLabel(""), &pull{}
	p.ExtendBaseWidget(p)
	box := container.NewWithoutLayout(l, p)
	d.CreateWindow("probe").SetContent(box)
	runUntilCleanup(t, d, events)

	run := func(name string, f func()) {
		start := time.Now()
		done := make(chan struct{})
		go func() { f(); close(done) }()
		<-done
		el := time.Since(start)
		bellui.DoAndWait(func() {})
		fmt.Printf("THREAD %-26s %8.3f ms for %d changes\n", name, float64(el.Microseconds())/1000, n)
	}
	run("hop per setter", func() {
		for i := 0; i < n; i++ {
			l.SetText(fmt.Sprint(i))
		}
	})
	run("one Do around all", func() {
		bellui.DoAndWait(func() {
			for i := 0; i < n; i++ {
				l.SetText(fmt.Sprint(i))
			}
		})
	})
	stale := 0
	run("locked state, pulled", func() {
		for i := 0; i < n; i++ {
			p.SetA(i)
			if p.A() != i {
				stale++
			}
			time.Sleep(50 * time.Microsecond) // work between two related setters
			p.SetB(i)
		}
	})
	time.Sleep(50 * time.Millisecond)
	fmt.Printf("THREAD pulled: refreshes=%d of %d setter calls, stale reads=%d, refreshes that saw a!=b: %d\n", p.refreshes.Load(), 2*n, stale, p.torn.Load())
}
