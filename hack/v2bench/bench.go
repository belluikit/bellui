// Package v2bench times a real screen on the production canvas code, without
// a painter. Behind docs/design/v2-foundation.md. Not for merge.
package v2bench

import (
	"fmt"
	"github.com/belluikit/bellui/internal/cache"
	"os"
	"runtime/pprof"
	"slices"
	"strings"
	"time"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/internal/driver/common"
	"github.com/belluikit/bellui/internal/layoutgen"
	"github.com/belluikit/bellui/internal/thread"
	"github.com/belluikit/bellui/internal/tree"
	"github.com/belluikit/bellui/internal/v2mode"
)

type host struct {
	common.SizeableCanvas
	content core.CanvasObject
	size    geo.Size
	c       *common.Canvas
}

func (h *host) Refresh(o core.CanvasObject)          { h.c.Refresh(o) }
func (h *host) MarkMinSizeDirty(o core.CanvasObject) { h.c.MarkMinSizeDirty(o) }
func (h *host) SetDirty()                            { h.c.SetDirty() }
func (h *host) Pend(f func()) bool                   { pended++; return h.c.Pend(f) }

var pended int

func (h *host) Size() geo.Size             { return h.size }
func (h *host) Scale() float32             { return 1 }
func (h *host) Content() core.CanvasObject { return h.content }
func (h *host) MinSize() geo.Size          { return h.content.MinSize() }
func (h *host) Resize(s geo.Size)          { h.size = s; h.content.Resize(s) }

func none(*common.RenderCacheNode, geo.Position) {}

// median runs f for about d and returns the median time of a call.
func median(d time.Duration, f func(i int)) time.Duration {
	for i := 0; i < 3; i++ {
		f(i)
	}
	var t []time.Duration
	for start, i := time.Now(), 0; time.Since(start) < d || i < 5; i++ {
		s := time.Now()
		f(i)
		t = append(t, time.Since(s))
	}
	slices.Sort(t)
	return t[len(t)/2]
}

// Screen prints one line per measurement: name, metric, objects, ns.
func Screen(name string, content core.CanvasObject, w, h float32) {
	thread.SetMainGoroutine()
	hst := &host{content: content, size: geo.NewSize(w, h)}
	c := &common.Canvas{}
	hst.c = c
	c.Initialize(hst, func() {})
	c.SetContentTreeAndFocusMgr(content)
	content.Resize(hst.size)
	frame := func() { c.EnsureMinSize(); c.WalkTrees(none, none) }
	for i := 0; i < 4; i++ {
		frame()
	}
	if os.Getenv("V2RESIZE") != "" { // one figure, long enough to compare
		if p := os.Getenv("V2PROF"); p != "" {
			f, _ := os.Create(p)
			_ = pprof.StartCPUProfile(f)
			defer func() { pprof.StopCPUProfile(); _ = f.Close() }()
		}
		for i := 0; i < 4; i++ {
			t := median(700*time.Millisecond, func(i int) {
				content.Resize(geo.NewSize(w-float32(i%40), h))
				frame()
			})
			fmt.Printf("V2R\t%d\n", t.Nanoseconds())
		}
		return
	}
	if os.Getenv("V2DUMP") != "" {
		dump(content, 0)
	}
	n := 0
	c.WalkTrees(func(*common.RenderCacheNode, geo.Position) { n++ }, none)
	d := 80 * time.Millisecond
	out := func(m string, t time.Duration) {
		fmt.Fprintf(os.Stdout, "V2B\t%s\t%s\t%d\t%d\n", name, m, n, t.Nanoseconds())
	}
	out("static", median(d, func(int) { frame() }))
	out("resize", median(d, func(i int) {
		content.Resize(geo.NewSize(w-float32(i%40), h))
		frame()
	}))
	content.Resize(hst.size)
	frame()
	core.Asks, core.Worked, tree.Touches = 0, 0, 0
	clear(tree.TouchLog)
	epoch := layoutgen.Epoch()
	content.Resize(geo.NewSize(w-3, h))
	frame()
	fmt.Printf("ASKS\t%s\t%d objects\t%d asks\t%d worked\t%d touches\n", name, n, core.Asks, core.Worked, tree.Touches)
	fmt.Printf("DROPALL\t%d\n", layoutgen.Epoch()-epoch)
	for k, v := range tree.TouchLog {
		fmt.Printf("TOUCH\t%d\t%s\n", v, k)
	}
	content.Resize(hst.size)
	frame()
	var ws []core.Widget
	c.WalkTrees(func(n *common.RenderCacheNode, _ geo.Position) {
		if wd, ok := n.Obj().(core.Widget); ok && len(ws) < 40 {
			ws = append(ws, wd)
		}
	}, none)
	for _, k := range []int{1, 5} {
		out(fmt.Sprintf("burst%d", k), median(d, func(int) {
			for i := 0; i < k; i++ {
				for _, wd := range ws {
					wd.Refresh()
				}
			}
			frame()
		}))
	}
	// how much of the first frame after a new width is still wrong
	place := func() map[core.CanvasObject][4]float32 {
		m := map[core.CanvasObject][4]float32{}
		c.WalkTrees(func(n *common.RenderCacheNode, p geo.Position) {
			s := n.Obj().Size()
			if _, prim := n.Obj().(core.Widget); !prim {
				if _, box := n.Obj().(*bellui.Container); !box {
					return
				}
			}
			m[n.Obj()] = [4]float32{p.X, p.Y, s.Width, s.Height}
		}, none)
		return m
	}
	wrong, late := 0, 0
	for _, nw := range []float32{w * 0.8, w * 1.5, w * 0.7, w} {
		content.Resize(geo.NewSize(nw, h))
		frame()
		first := place()
		last := first
		for i := 0; i < 6; i++ {
			content.Refresh()
			frame()
			now := place()
			if !same(last, now) {
				late = max(late, i+1)
			}
			last = now
		}
		if os.Getenv("V2WRONG") != "" {
			c.WalkTrees(nil, nil)
			explain(name, nw, content, first, last, "", false)
		}
		for o, p := range last {
			if q, ok := first[o]; ok && q != p {
				wrong++
			}
		}
	}
	out("wrong-first", time.Duration(wrong)*1000)
	out("late-frames", time.Duration(late)*1000)
	out("refresh", median(d, func(int) { content.Refresh(); frame() }))
}

// explain prints the first objects down each branch that ended elsewhere.
func explain(name string, w float32, o core.CanvasObject, a, b map[core.CanvasObject][4]float32, path string, under bool) {
	x, ok := a[o]
	y := b[o]
	path += fmt.Sprintf(" > %T", o)
	if box, is := o.(*bellui.Container); is {
		path += fmt.Sprintf("[%T]", box.Layout)
	}
	path += fmt.Sprintf("(%.0fx%.0f)", y[2], y[3])
	var ch []core.CanvasObject
	switch v := o.(type) {
	case *bellui.Container:
		ch = v.Objects
	case core.Widget:
		if r, ok := cache.PeekRenderer(v); ok {
			ch = r.Objects()
		}
	}
	if ok && (x[2] != y[2] || x[3] != y[3]) {
		deeper := false
		for _, k := range ch {
			p, q := a[k], b[k]
			deeper = deeper || p[2] != q[2] || p[3] != q[3]
		}
		if !deeper {
			ps := strings.Split(path, " > ")
			fmt.Printf("WHY\t%s\t%.0f\t%v -> %v\t%s\n", name, w, x, y, strings.Join(ps[max(0, len(ps)-7):], " > "))
		}
	}
	for _, k := range ch {
		if k != nil && k.Visible() {
			explain(name, w, k, a, b, path, under)
		}
	}
}

func same(a, b map[core.CanvasObject][4]float32) bool {
	for o, p := range a {
		if q, ok := b[o]; ok && q != p {
			return false
		}
	}
	return true
}

// Report prints the calls the owner check caught, most frequent first.
func Report() {
	m := v2mode.Wrong()
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	slices.SortFunc(ks, func(a, b string) int { return m[b] - m[a] })
	fmt.Printf("WRONG kinds=%d\nPENDED %d\n", len(ks), pended)
	for _, k := range ks[:min(25, len(ks))] {
		fmt.Printf("WRONG %d %s\n", m[k], k)
	}
}

var _ = bellui.Do
