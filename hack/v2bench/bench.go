// Package v2bench times a real screen on the production canvas code, without
// a painter. Behind docs/design/v2-foundation.md. Not for merge.
package v2bench

import (
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/internal/driver/common"
	"github.com/belluikit/bellui/internal/thread"
	"github.com/belluikit/bellui/internal/v2mode"
)

type host struct {
	common.SizeableCanvas
	content core.CanvasObject
	size    geo.Size
}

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
	c.Initialize(hst, func() {})
	c.SetContentTreeAndFocusMgr(content)
	content.Resize(hst.size)
	frame := func() { c.EnsureMinSize(); c.WalkTrees(none, none) }
	for i := 0; i < 4; i++ {
		frame()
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
	out("refresh", median(d, func(int) { content.Refresh(); frame() }))
}

// Report prints the calls the owner check caught, most frequent first.
func Report() {
	m := v2mode.Wrong()
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	slices.SortFunc(ks, func(a, b string) int { return m[b] - m[a] })
	fmt.Printf("WRONG kinds=%d\n", len(ks))
	for _, k := range ks[:min(25, len(ks))] {
		fmt.Printf("WRONG %d %s\n", m[k], k)
	}
}

var _ = bellui.Do
