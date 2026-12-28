package layout_test

import (
	"fmt"
	"testing"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/kids"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/test"
)

// box is player's aspectbox layout: w x (w/ratio + band).
type box struct{ ratio, band float32 }

func (b box) Layout(objs []core.CanvasObject, s geo.Size) {
	w, h := s.Width, s.Width/b.ratio+b.band
	if h > s.Height {
		h, w = s.Height, max((s.Height-b.band)*b.ratio, 0)
	}
	for _, o := range objs {
		o.Resize(geo.NewSize(w, h))
		o.Move(geo.NewPos((s.Width-w)/2, (s.Height-h)/2))
	}
}

func (b box) MinSize(objs []core.CanvasObject) geo.Size {
	m := layout.NewStackLayout().MinSize(objs)
	w := max(m.Width, (m.Height-b.band)*b.ratio)
	return geo.NewSize(w, w/b.ratio+b.band)
}

func (b box) HeightForWidth(_ []core.CanvasObject, w float32) float32 { return w/b.ratio + b.band }

// wantAt is the reverse question: how wide o would like to be at height h.
func wantAt(o core.CanvasObject, h float32) float32 {
	least := o.MinSize().Width
	c, ok := o.(*bellui.Container)
	if !ok {
		if f, ok := o.(core.FitWidther); ok {
			return max(least, f.FitWidth())
		}
		return least
	}
	switch l := c.Layout.(type) {
	case box:
		return max(least, (h-l.band)*l.ratio)
	case *row:
		sum, n := float32(0), 0
		for _, k := range kids.Of(c) {
			sum += wantAt(k, h)
			n++
		}
		return max(least, sum+l.pad*float32(n-1))
	default: // a stack
		for _, k := range kids.Of(c) {
			least = max(least, wantAt(k, h))
		}
		return least
	}
}

type rule int

const (
	today    rule = iota // never asks
	leftover             // after flex and fit widths took theirs
	first                // before anything else is shared
	guarded              // as first, but only while each sibling still fits the row
)

func (r rule) String() string { return [...]string{"today", "leftover", "first", "guarded"}[r] }

// row is FlexHBoxLayout with a rule for the reverse question. grows marks the
// children it asks.
type row struct {
	rule  rule
	pad   float32
	flex  []float32
	grows []bool
}

func (r *row) flexRow(extra []float32, objs []core.CanvasObject) *layout.FlexHBoxLayout {
	f := &layout.FlexHBoxLayout{Flex: r.flex, Padding: r.pad, ExactPadding: true, MinWidth: make([]float32, len(objs))}
	copy(f.MinWidth, extra)
	return f
}

// give are the widths of the children when each asked child gets share of what it wants.
func (r *row) give(objs []core.CanvasObject, s geo.Size, share float32) []float32 {
	w := make([]float32, len(objs))
	for i, o := range objs {
		if r.grows[i] {
			least := o.MinSize().Width
			w[i] = least + (wantAt(o, s.Height)-least)*share
		}
	}
	return w
}

func (r *row) Layout(objs []core.CanvasObject, s geo.Size) {
	lay := func(share float32) { r.flexRow(r.give(objs, s, share), objs).Layout(objs, s) }
	fits := func() bool {
		x := float32(0)
		for _, o := range objs {
			if o.HeightForWidth(o.Size().Width) > s.Height+0.01 {
				return false
			}
			x = max(x, o.Position().X+o.Size().Width)
		}
		return x <= s.Width+0.01
	}
	switch r.rule {
	case today, leftover:
		lay(0)
		if r.rule == leftover {
			last := objs[len(objs)-1]
			free := s.Width - last.Position().X - last.Size().Width
			for i, o := range objs {
				if want := wantAt(o, s.Height) - o.Size().Width; r.grows[i] && free > 0 && want > 0 {
					w := make([]float32, len(objs))
					w[i] = o.Size().Width + min(free, want)
					r.flexRow(w, objs).Layout(objs, s)
				}
			}
		}
	case first:
		lay(1)
	case guarded:
		if lay(1); fits() {
			return
		}
		lo, hi := float32(0), float32(1)
		for range 10 {
			mid := (lo + hi) / 2
			if lay(mid); fits() {
				lo = mid
			} else {
				hi = mid
			}
		}
		lay(lo)
	}
}

func (r *row) MinSize(objs []core.CanvasObject) geo.Size { return r.flexRow(nil, objs).MinSize(objs) }

func (r *row) HeightForWidth(objs []core.CanvasObject, w float32) float32 {
	return r.flexRow(nil, objs).HeightForWidth(objs, w)
}

func rect(w, h float32) *canvas.Rectangle {
	r := canvas.NewRectangle(nil)
	r.SetMinSize(geo.NewSize(w, h))
	return r
}

func TestReverseProbe(t *testing.T) {
	test.NewTempApp(t)
	rules := []rule{today, leftover, first, guarded}

	// Broken answers: a sibling that gets less height than it needs at the
	// width it got, or a row wider than its space, though the row has at least
	// the height HeightForWidth answered.
	for _, kind := range []string{"text", "flex text"} {
		for _, r := range rules {
			bad, n, side := 0, 0, float32(0)
			for words := 1; words <= 30; words++ {
				for _, width := range []float32{250, 400, 610} {
					for _, more := range []float32{0, 20, 100} {
						text, sq := wrapped(words), bellui.NewContainer(box{ratio: 1}, rect(20, 20))
						l := &row{rule: r, pad: 6, flex: []float32{0, 0}, grows: []bool{false, true}}
						if kind == "flex text" {
							l.flex[0] = 1
						}
						c := bellui.NewContainer(l, text, sq)
						h := c.HeightForWidth(width) + more
						c.Resize(geo.NewSize(width, h))
						n++
						side += min(sq.Size().Width, h) / h
						if text.HeightForWidth(text.Size().Width) > h+0.01 || sq.Position().X+sq.Size().Width > width+0.5 {
							bad++
						}
					}
				}
			}
			t.Logf("%-9s beside a square, %-8v: %3d of %d rows broken; the square fills %.0f%% of the height", kind, r, bad, n, 100*side/float32(n))
		}
	}

	// DaySong's cover row on a short screen: listen_tab.pxf, coverRow.
	for _, h := range []float32{200, 220, 260, 300} {
		const band = 40
		out := fmt.Sprintf("DaySong's row, %v high:", h)
		for _, r := range []rule{today, leftover, first, guarded, -1} {
			rr, grows := r, true
			if r == -1 {
				rr, grows = today, false // what the template does: 206 by hand
			}
			cover := rect(0, 0)
			group := bellui.NewContainer(box{ratio: 1, band: band}, cover)
			layer := bellui.NewContainer(&row{rule: rr, pad: 6, flex: []float32{1, 0}, grows: []bool{false, false}}, group, rect(40, 120))
			var mid core.CanvasObject = bellui.NewContainer(layout.NewStackLayout(), layer)
			if r == -1 {
				mid = bellui.NewContainer(layout.NewStackLayout(), layer, rect(206, 0))
			}
			c := bellui.NewContainer(&row{rule: rr, pad: 6, flex: []float32{1, 0, 0, 1}, grows: []bool{false, false, grows, false}},
				rect(0, 0), rect(40, 120), mid, rect(0, 0))
			c.Resize(geo.NewSize(780, h))
			name := r.String
			if r == -1 {
				name = func() string { return "206 by hand" }
			}
			out += fmt.Sprintf("  %s: cover %.0f", name(), cover.Size().Width)
		}
		t.Log(out)
	}

	// Asked before the height is known, a row of a text and a square has none
	// or two heights that agree with themselves: h = text(width - h).
	for _, words := range []int{2, 6, 12, 24} {
		text, sols, prev := wrapped(words), 0, false
		for h := float32(20); h < 380; h++ {
			ok := text.HeightForWidth(400-6-h) <= h
			if ok != prev {
				sols++
			}
			prev = ok
		}
		t.Logf("a row 400 wide that sizes the square first, %d words: fits begins or ends %d times over all heights", words*4, sols)
	}
}
