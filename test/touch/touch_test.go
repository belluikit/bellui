package touch_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/test/touch"
	"github.com/belluikit/bellui/v2/widget"
)

// pad records what it gets. It takes drags that start sideways, if picky.
type pad struct {
	widget.BaseWidget
	picky                     bool
	drags, ends, taps, double int
	held, second              int
}

func newPad(picky bool) *pad {
	p := &pad{picky: picky}
	p.ExtendBaseWidget(p)
	return p
}

func (p *pad) CreateRenderer() core.WidgetRenderer {
	return widget.NewSimpleRenderer(canvas.NewRectangle(nil))
}
func (p *pad) Dragged(*event.DragEvent)          { p.drags++ }
func (p *pad) DragEnd()                          { p.ends++ }
func (p *pad) ClaimsDrag(d geo.Delta) bool       { return !p.picky || d.DX*d.DX > d.DY*d.DY }
func (p *pad) Tapped(*event.PointEvent)          { p.taps++ }
func (p *pad) LongPressed(*event.PointEvent)     { p.held++ }
func (p *pad) TappedSecondary(*event.PointEvent) { p.second++ }

type doublePad struct{ pad }

func (p *doublePad) DoubleTapped(*event.PointEvent) { p.double++ }

// under puts inner over outer, both as large as the window.
func under(t *testing.T, outer *pad, inner core.CanvasObject) *touch.Screen {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, container.NewStack(outer, inner))
	w.Resize(geo.NewSize(200, 200))
	return touch.NewScreen(w.Canvas())
}

// A swipe goes to the innermost widget that claims it, which test.Drag doesn't
// ask.
func TestScreen_ASwipeGoesToWhoClaimsIt(t *testing.T) {
	outer, inner := newPad(false), newPad(true)
	s := under(t, outer, inner)
	mid := geo.NewPos(100, 100)

	s.Swipe(1, mid, mid.AddXY(0, -80))
	assert.Positive(t, outer.drags, "the upward swipe is the outer one's")
	assert.Equal(t, 1, outer.ends)
	assert.Zero(t, inner.drags+inner.ends)

	outer.drags = 0
	s.Swipe(1, mid, mid.AddXY(80, 0))
	assert.Positive(t, inner.drags, "the sideways swipe is the inner one's")
	assert.Equal(t, 1, inner.ends)
	assert.Zero(t, outer.drags)
	assert.Zero(t, outer.taps+inner.taps, "a swipe is no tap")
}

func TestScreen_Taps(t *testing.T) {
	p := newPad(false)
	s := under(t, newPad(false), p)
	at := geo.NewPos(100, 100)
	s.Down(1, at)
	s.Up(1, at)
	assert.Equal(t, 1, p.taps)

	d := &doublePad{}
	d.ExtendBaseWidget(d)
	s = under(t, newPad(false), d)
	for range 2 {
		s.Down(1, at)
		s.Up(1, at)
	}
	assert.Equal(t, 1, d.double, "two quick taps on one screen are a double tap")
	assert.Zero(t, d.taps)
}

// A hold is reported while the finger is still down.
func TestScreen_AHold(t *testing.T) {
	p := newPad(false)
	s := under(t, newPad(false), p)
	at := geo.NewPos(100, 100)
	s.Down(1, at)
	assert.Eventually(t, func() (held bool) {
		bellui.DoAndWait(func() { held = p.held == 1 })
		return held
	}, 5*time.Second, 5*time.Millisecond)
	bellui.DoAndWait(func() { s.Up(1, at) })
	assert.Equal(t, 1, p.held)
	assert.Equal(t, 1, p.second, "lifting it is the secondary tap")
	assert.Zero(t, p.taps)
}

// What is over the content takes the touch.
func TestScreen_Overlays(t *testing.T) {
	test.NewTempApp(t)
	below, above := newPad(false), newPad(false)
	w := test.NewTempWindow(t, below)
	w.Resize(geo.NewSize(200, 200))
	above.Resize(geo.NewSize(200, 200))
	w.Canvas().Overlays().Add(above)
	s := touch.NewScreen(w.Canvas())
	s.Down(1, geo.NewPos(100, 100))
	s.Up(1, geo.NewPos(100, 100))
	assert.Equal(t, 1, above.taps)
	assert.Zero(t, below.taps)
}
