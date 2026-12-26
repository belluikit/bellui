// Package v2probe holds the layout and redraw probes behind
// docs/design/v2-foundation.md. Not for merge.
package v2probe

import (
	"fmt"
	"strings"
	"testing"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/container"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/layout"
	"github.com/belluikit/bellui/test"
	"github.com/belluikit/bellui/widget"
)

// heighter is the contract under test: how tall at this width, with no change
// to the object's own size as far as a caller can tell.
type heighter interface{ HeightFor(w float32) float32 }

var wraps int // times text was wrapped to answer a question

// text answers HeightFor by wrapping a second label, so asking never disturbs
// the drawn one. cached keeps the last answers per width.
type text struct {
	*widget.Label
	ruler  *widget.Label
	cached bool
	memo   map[float32]float32
}

func newText(s string, cached bool) *text {
	mk := func() *widget.Label { l := widget.NewLabel(s); l.Wrapping = bellui.TextWrapWord; return l }
	return &text{Label: mk(), ruler: mk(), cached: cached, memo: map[float32]float32{}}
}

func (t *text) HeightFor(w float32) float32 {
	if t.cached {
		if h, ok := t.memo[w]; ok {
			return h
		}
	}
	wraps++
	// force a real wrap: a different width first would double the cost, so
	// only the asked width is laid out; Resize to the same width is free.
	t.ruler.Resize(geo.NewSize(w, 10))
	h := t.ruler.MinSize().Height
	if t.cached {
		t.memo[w] = h
	}
	return h
}

// col is a VBox that asks each child its height at the width it will get.
type col struct {
	cached bool
	memo   *map[float32]float32
	calls  *int
}

func heightOf(o core.CanvasObject, w float32) float32 {
	switch x := o.(type) {
	case heighter:
		return x.HeightFor(w)
	case *bellui.Container:
		if l, ok := x.Layout.(col); ok {
			return l.heightFor(x.Objects, w)
		}
	}
	return o.MinSize().Height
}

func (c col) heightFor(objs []core.CanvasObject, w float32) float32 {
	*c.calls++
	if c.cached {
		if h, ok := (*c.memo)[w]; ok {
			return h
		}
	}
	h := float32(0)
	for i, o := range objs {
		if i > 0 {
			h += 4
		}
		h += heightOf(o, w)
	}
	if c.cached {
		(*c.memo)[w] = h
	}
	return h
}

func (c col) MinSize(objs []core.CanvasObject) geo.Size {
	var m geo.Size
	for _, o := range objs {
		s := o.MinSize()
		m.Width = geo.Max(m.Width, s.Width)
		m.Height += s.Height
	}
	return m
}

func (c col) Layout(objs []core.CanvasObject, s geo.Size) {
	y := float32(0)
	for _, o := range objs {
		h := heightOf(o, s.Width)
		o.Move(geo.NewPos(0, y))
		o.Resize(geo.NewSize(s.Width, h))
		y += h + 4
	}
}

const lorem = "A wrapped paragraph long enough to take several lines at the width of a phone, in a column inside a column."

func nest(depth int, cached bool, calls *int) core.CanvasObject {
	var o core.CanvasObject = newText(lorem, cached)
	for i := 0; i < depth; i++ {
		m := map[float32]float32{}
		o = container.New(col{cached: cached, memo: &m, calls: calls}, o)
	}
	return o
}

// TestNestedCost: questions asked by one layout of a text under n columns.
func TestNestedCost(t *testing.T) {
	test.NewTempApp(t)
	for _, cached := range []bool{false, true} {
		for _, d := range []int{1, 2, 4, 8, 12, 16} {
			calls := 0
			wraps = 0
			o := nest(d, cached, &calls)
			o.Resize(geo.NewSize(300, 500))
			fmt.Printf("NEST cached=%-5v depth=%-2d container questions=%-4d text wraps=%d\n", cached, d, calls, wraps)
		}
	}
}

// TestSinglePass: does one pass settle where today's boxes need two?
func TestSinglePass(t *testing.T) {
	test.NewTempApp(t)
	today := func() (float32, float32) {
		l := widget.NewLabel(lorem)
		l.Wrapping = bellui.TextWrapWord
		row := container.NewVBox(l, widget.NewLabel("after"))
		c := container.NewVBox(row, widget.NewLabel("below"))
		c.Resize(geo.NewSize(160, 600))
		a := c.Objects[1].Position().Y
		c.Refresh()
		c.Layout.Layout(c.Objects, c.Size())
		return a, c.Objects[1].Position().Y
	}
	calls := 0
	m1, m2 := map[float32]float32{}, map[float32]float32{}
	row := container.New(col{true, &m1, &calls}, newText(lorem, true), widget.NewLabel("after"))
	c := container.New(col{true, &m2, &calls}, row, widget.NewLabel("below"))
	c.Resize(geo.NewSize(160, 600))
	p1 := c.Objects[1].Position().Y
	c.Layout.Layout(c.Objects, c.Size())
	p2 := c.Objects[1].Position().Y
	a, b := today()
	fmt.Printf("SETTLE today: pass1=%.1f pass2=%.1f   width-aware: pass1=%.1f pass2=%.1f\n", a, b, p1, p2)
}

func form(n int, cached bool) (*bellui.Container, *bellui.Container) {
	var a, b []core.CanvasObject
	calls := 0
	for i := 0; i < n; i++ {
		s := fmt.Sprintf("%d %s", i, strings.Repeat(lorem+" ", 1+i%2))
		l := widget.NewLabel(s)
		l.Wrapping = bellui.TextWrapWord
		a = append(a, l, widget.NewButton("Go", nil))
		b = append(b, newText(s, cached), widget.NewButton("Go", nil))
	}
	m := map[float32]float32{}
	return container.New(layout.NewVBoxLayout(), a...), container.New(col{cached, &m, &calls}, b...)
}

// Resizing between fresh widths: today's box, run to its settled state (two
// passes), against one width-aware pass.
func BenchmarkResizeTodayTwoPass(b *testing.B) {
	test.NewTempApp(b)
	c, _ := form(30, false)
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		s := geo.NewSize(300+float32(i%200), 900)
		c.Resize(s)
		c.Layout.Layout(c.Objects, s)
	}
}

func BenchmarkResizeTodayOnePass(b *testing.B) {
	test.NewTempApp(b)
	c, _ := form(30, false)
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		c.Resize(geo.NewSize(300+float32(i%200), 900))
	}
}

func BenchmarkResizeWidthAware(b *testing.B) { // the ruler wraps, then the label wraps: worst case
	test.NewTempApp(b)
	_, c := form(30, false)
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		c.Resize(geo.NewSize(300+float32(i%200), 900))
	}
}

// Redraw: n setters in one handler. Today each refreshes at once; with redraw
// asked for once a frame, the same handler costs about one refresh.
func BenchmarkSetters(b *testing.B) {
	test.NewTempApp(b)
	for _, n := range []int{1, 10, 100} {
		b.Run(fmt.Sprintf("SetText-x%d", n), func(b *testing.B) {
			l := widget.NewLabel("x")
			w := test.NewTempWindow(b, l)
			w.Resize(geo.NewSize(300, 100))
			b.ReportAllocs()
			for i := 0; b.Loop(); i++ {
				for j := 0; j < n; j++ {
					l.SetText(fmt.Sprintf("value %d", i*n+j))
				}
			}
		})
	}
}

// shared answers HeightFor by wrapping the drawn label itself, so the Resize
// that follows at the same width reuses the wrap.
type shared struct{ *widget.Label }

func (s shared) HeightFor(w float32) float32 {
	s.Label.Resize(geo.NewSize(w, s.Label.Size().Height))
	return s.Label.MinSize().Height
}

func BenchmarkResizeWidthAwareShared(b *testing.B) {
	test.NewTempApp(b)
	var objs []core.CanvasObject
	calls := 0
	for i := 0; i < 30; i++ {
		l := widget.NewLabel(fmt.Sprintf("%d %s", i, strings.Repeat(lorem+" ", 1+i%2)))
		l.Wrapping = bellui.TextWrapWord
		objs = append(objs, shared{l}, widget.NewButton("Go", nil))
	}
	c := container.New(col{false, nil, &calls}, objs...)
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		c.Resize(geo.NewSize(300+float32(i%200), 900))
	}
}

// Redraw on widgets whose Refresh is heavier than a label's.
func BenchmarkSettersHeavy(b *testing.B) {
	test.NewTempApp(b)
	for _, n := range []int{1, 100} {
		b.Run(fmt.Sprintf("Button.SetText-x%d", n), func(b *testing.B) {
			o := widget.NewButton("x", nil)
			test.NewTempWindow(b, o)
			for i := 0; b.Loop(); i++ {
				for j := 0; j < n; j++ {
					o.SetText(fmt.Sprint(i*n + j))
				}
			}
		})
		b.Run(fmt.Sprintf("List.Refresh-x%d", n), func(b *testing.B) {
			o := widget.NewList(func() int { return 1000 }, func() core.CanvasObject { return widget.NewLabel("x") },
				func(i widget.ListItemID, o core.CanvasObject) { o.(*widget.Label).SetText(fmt.Sprint(i)) })
			w := test.NewTempWindow(b, o)
			w.Resize(geo.NewSize(300, 800))
			for i := 0; b.Loop(); i++ {
				for j := 0; j < n; j++ {
					o.Refresh()
				}
			}
		})
		b.Run(fmt.Sprintf("VBox200.Add-x%d", n), func(b *testing.B) {
			for i := 0; b.Loop(); i++ {
				c := container.NewVBox()
				for j := 0; j < n; j++ {
					c.Add(widget.NewLabel("x"))
				}
			}
		})
	}
}
