package tree_test

import (
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

// swaps is a widget that draws what it was given last, and counts its redraws.
type swaps struct {
	widget.BaseWidget
	next  []core.CanvasObject
	grow  geo.Size // it gives itself this size as it refreshes, if set
	drawn int
	made  int // how many renderers it was given
}

func newSwaps(objs ...core.CanvasObject) *swaps {
	s := &swaps{next: objs}
	s.ExtendBaseWidget(s)
	return s
}

func (s *swaps) CreateRenderer() core.WidgetRenderer {
	s.made++
	return &swapsRenderer{s: s, objs: s.next}
}

type swapsRenderer struct {
	s    *swaps
	objs []core.CanvasObject
}

func (r *swapsRenderer) Refresh() {
	r.s.drawn++
	r.objs = r.s.next
	if !r.s.grow.IsZero() {
		r.s.Resize(r.s.grow)
	}
	r.Layout(r.s.Size())
}

func (r *swapsRenderer) Layout(size geo.Size) {
	for _, o := range r.objs {
		o.Resize(size)
	}
}
func (r *swapsRenderer) MinSize() geo.Size            { return geo.NewSize(20, 20) }
func (r *swapsRenderer) Objects() []core.CanvasObject { return r.objs }
func (r *swapsRenderer) Destroy()                     {}

func shown(t *testing.T, obj core.CanvasObject) core.Canvas {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, obj)
	w.Resize(geo.NewSize(200, 200))
	test.Frame(w.Canvas())
	return w.Canvas()
}

func TestMarks_FiveChangesRedrawOnce(t *testing.T) {
	for name, change := range map[string]func(*swaps){
		"layout": func(s *swaps) { s.Refresh() },
		"paint":  func(s *swaps) { s.Repaint() },
	} {
		t.Run(name, func(t *testing.T) {
			s := newSwaps(canvas.NewRectangle(color.Black))
			c := shown(t, s)
			s.drawn = 0
			for range 5 {
				change(s)
			}
			assert.Zero(t, s.drawn, "it waits for the frame")
			test.Frame(c)
			assert.Equal(t, 1, s.drawn)
			test.Frame(c)
			assert.Equal(t, 1, s.drawn, "and the next frame has nothing to do")
		})
	}
}

func TestMarks_AQuestionBringsUpToDate(t *testing.T) {
	l := widget.NewLabel("a")
	shown(t, container.NewVBox(l))
	was := l.MinSize()
	l.SetText("a much longer text")
	assert.Greater(t, l.MinSize().Width, was.Width)
}

// TestMarks_ChildrenChange pins that the tree sees a widget's children change
// with either mark, by itself. That is why there is no mark for it.
func TestMarks_ChildrenChange(t *testing.T) {
	for name, change := range map[string]func(*swaps){
		"layout": func(s *swaps) { s.Refresh() },
		"paint":  func(s *swaps) { s.Repaint() },
	} {
		t.Run(name, func(t *testing.T) {
			var last core.CanvasObject = widget.NewLabel("0")
			s := newSwaps(last)
			c := shown(t, container.NewStack(s))
			for range 3 {
				inner := newSwaps(canvas.NewRectangle(color.Black))
				s.next = []core.CanvasObject{container.NewStack(inner)}
				change(s)
				test.Frame(c)

				assert.Same(t, s, tree.Parent(s.next[0]))
				assert.Equal(t, c, tree.CanvasNow(inner), "it is on the canvas, and so is what it holds")
				assert.Nil(t, tree.CanvasNow(last), "the one before it is not")

				inner.drawn = 0
				inner.Refresh()
				assert.Zero(t, inner.drawn)
				test.Frame(c)
				assert.Equal(t, 1, inner.drawn, "a change of the new one is drawn")
				last = s.next[0]
			}
		})
	}
}

// counts is a layout that counts how often it lays out.
type counts struct {
	under core.Layout
	n     int
}

func (l *counts) MinSize(objs []core.CanvasObject) geo.Size { return l.under.MinSize(objs) }

func (l *counts) HeightForWidth(objs []core.CanvasObject, width float32) float32 {
	return l.under.HeightForWidth(objs, width)
}

func (l *counts) Layout(objs []core.CanvasObject, size geo.Size) {
	l.n++
	l.under.Layout(objs, size)
}

// TestMarks_HundredAdds pins that 100 Add calls lay the box out once, and on a
// canvas twice more as a window does: for its children, and to fit it. Each call
// did before, over all that was added so far: 3.3 ms.
func TestMarks_HundredAdds(t *testing.T) {
	add := func(l *counts, on bool) (*counts, core.CanvasObject) {
		box := container.New(l)
		var c core.Canvas
		if on {
			c = shown(t, box)
		} else {
			box.Resize(geo.NewSize(200, 200))
		}
		l.n = 0
		var last core.CanvasObject
		for range 100 {
			last = widget.NewLabel("x")
			box.Add(last)
		}
		assert.Zero(t, l.n, "on a canvas: %v", on)
		if on {
			test.Frame(c)
		}
		return l, last
	}
	for _, on := range []bool{true, false} {
		l, last := add(&counts{under: layout.NewVBoxLayout()}, on)
		assert.Greater(t, last.Position().Y, float32(1000))
		assert.Equal(t, map[bool]int{false: 1, true: 3}[on], l.n, "on a canvas: %v", on)
	}
}

// TestMarks_SettersNeedNoRefresh pins that what a setter changed is drawn in
// the next frame, with no Refresh call.
func TestMarks_SettersNeedNoRefresh(t *testing.T) {
	l := widget.NewLabel("before")
	c := shown(t, container.NewVBox(l))
	l.SetText("after")
	test.Frame(c)
	found := false
	tree.CatchUpAll()
	var look func(o core.CanvasObject)
	look = func(o core.CanvasObject) {
		if x, ok := o.(*canvas.Text); ok && x.Text() == "after" {
			found = true
		}
		if w, ok := o.(core.Widget); ok {
			for _, k := range test.WidgetRenderer(w).Objects() {
				look(k)
			}
		}
	}
	look(l)
	assert.True(t, found)
}

func TestMarks_LeavingACanvasKeepsTheChange(t *testing.T) {
	s := newSwaps(canvas.NewRectangle(color.Black))
	box := container.NewStack(s)
	c := shown(t, box)
	next := canvas.NewRectangle(color.White)
	s.next = []core.CanvasObject{next}
	s.Refresh()
	box.Remove(s)
	test.Frame(c)
	box.Add(s)
	c.Capture() // draws it, and so makes the renderer it lost
	assert.Equal(t, c, tree.CanvasNow(next))
}

func TestMarks_ManyChangesOfOneAreOne(t *testing.T) {
	s := newSwaps(canvas.NewRectangle(color.Black))
	c := shown(t, s)
	s.drawn = 0
	for range 5000 { // more than the queue holds
		s.Refresh()
	}
	assert.Zero(t, s.drawn)
	test.Frame(c)
	assert.Equal(t, 1, s.drawn)
}

// TestMarks_NothingWaitsInAnUpdate pins that a refresh made by another one runs
// at once: a renderer reads the result right after.
func TestMarks_NothingWaitsInAnUpdate(t *testing.T) {
	s := newSwaps(canvas.NewRectangle(color.Black))
	c := shown(t, s)
	s.drawn = 0
	tree.Begin()
	s.Refresh()
	tree.End()
	assert.Equal(t, 1, s.drawn)
	test.Frame(c)
	assert.Equal(t, 1, s.drawn)
}

// TestMarks_NoRendererForAClosedWindow pins that what was marked as its window
// closed gets no other renderer for that.
func TestMarks_NoRendererForAClosedWindow(t *testing.T) {
	test.NewTempApp(t)
	s := newSwaps(canvas.NewRectangle(color.Black))
	w := test.NewWindow(s)
	test.Frame(w.Canvas())
	require.Equal(t, 1, s.made)
	s.Refresh()
	w.Close()
	tree.Settle()
	assert.False(t, cache.IsRendered(s))
	assert.Equal(t, 1, s.made)
}

// TestMarks_WhereANewChildIs pins that a question about an object its widget has
// not listed yet brings that widget up to date first.
func TestMarks_WhereANewChildIs(t *testing.T) {
	s := newSwaps(canvas.NewRectangle(color.Black))
	c := shown(t, s)
	next := canvas.NewRectangle(color.White)
	s.next = []core.CanvasObject{next}
	s.Refresh()
	assert.Equal(t, c, tree.CanvasNow(next))
}

// TestMarks_AWidgetThatSizesItself pins that its size is right after a change:
// a pop-up gives itself one as it refreshes.
func TestMarks_AWidgetThatSizesItself(t *testing.T) {
	s := newSwaps(canvas.NewRectangle(color.Black))
	shown(t, container.NewWithoutLayout(s))
	s.grow = geo.NewSize(70, 80)
	s.Refresh()
	assert.Equal(t, s.grow, s.Size())
}

// TestMarks_TheQueueIsBounded pins that containers an app fills with no window
// open do not pile up in the queue, as no frame comes to empty it.
func TestMarks_TheQueueIsBounded(t *testing.T) {
	test.NewTempApp(t)
	tree.CatchUpAll()
	l := &counts{under: layout.NewVBoxLayout()}
	for range 3000 {
		container.New(l).Add(canvas.NewRectangle(color.Black))
	}
	assert.Greater(t, l.n, 1000)
}
