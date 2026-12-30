package chart

import (
	"image/color"
	"testing"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"

	"github.com/belluikit/bellui/x/charts/v2/internal/ripple"
	"github.com/belluikit/bellui/x/charts/v2/series"
)

// rings are the rings drawn: circles with a stroke and no fill.
func rings(objs []core.CanvasObject) (rs []*canvas.Circle) {
	for _, o := range objs {
		if c, ok := o.(*canvas.Circle); ok && c.StrokeWidth() > 0 && c.FillColor() == color.Transparent {
			rs = append(rs, c)
		}
	}
	return rs
}

func rippleChart(t *testing.T, animate bool) (*Chart, *chartRenderer) {
	t.Helper()
	c := New(Option{Series: []series.Series{&series.EffectScatterSeries{
		SeriesName: "s", Data: []float64{1, 10, 2, 20}, SymbolSize: 10, RippleScale: 3, AnimateRipple: animate,
	}}})
	w := test.NewTempWindow(t, c)
	w.SetPadded(false)
	w.Resize(geo.NewSize(400, 300))
	r := test.TempWidgetRenderer(t, c).(*chartRenderer)
	r.fullRebuild(geo.NewSize(400, 300))
	return c, r
}

// The rings stand still unless the series asks for them to move (#343, owner's
// call: a ripple draws the window on every frame).
func TestRipple_IsOptIn(t *testing.T) {
	test.NewTempApp(t)
	_, r := rippleChart(t, false)
	if r.rippleTick != nil {
		t.Error("the rings are animated without AnimateRipple")
	}
	rs := rings(r.objects)
	if len(rs) != 2 || rs[0].Size().Width != 30 {
		t.Fatalf("%d rings, want 2 of 30 across", len(rs))
	}
}

func TestRipple_MovesTheRings(t *testing.T) {
	test.NewTempApp(t)
	c, r := rippleChart(t, true)
	if r.rippleTick == nil {
		t.Fatal("AnimateRipple animates nothing")
	}
	rs := rings(r.objects)
	objects := len(r.objects)
	center := rs[0].Position1().AddXY(rs[0].Size().Width/2, rs[0].Size().Height/2)

	at := func(phase float32) (width float32, alpha uint8) {
		r.rippleStart = time.Now().Add(-time.Duration(phase * float32(ripple.Period)))
		r.tickRipple()
		c := rs[0]
		mid := c.Position1().AddXY(c.Size().Width/2, c.Size().Height/2)
		if d := mid.Subtract(center); d.X*d.X+d.Y*d.Y > 0.01 {
			t.Errorf("at phase %v the ring is centred on %v, want %v", phase, mid, center)
		}
		return c.Size().Width, c.StrokeColor().(color.NRGBA).A
	}
	w0, a0 := at(0.1)
	w1, a1 := at(0.9)
	if w0 > 14.5 || w0 < 11 || w1 < 26 || w1 > 30.1 {
		t.Errorf("the ring is %.1f across at the start and %.1f at the end, want about 12 and 28", w0, w1)
	}
	if a0 < 150 || a1 > 30 {
		t.Errorf("the ring's alpha goes from %d to %d, want it to fade", a0, a1)
	}
	if len(r.objects) != objects || rings(r.objects)[0] != rs[0] {
		t.Error("moving the rings drew the chart again")
	}

	// Out of sight, nothing is drawn for it.
	c.Hide()
	before := rs[0].Size()
	at(0.1)
	if rs[0].Size() != before {
		t.Error("a hidden chart's rings move")
	}
	c.Show()

	// A rebuild keeps where the ripple has got to.
	r.rippleStart = time.Now().Add(-ripple.Period / 2)
	r.fullRebuild(geo.NewSize(400, 300))
	if w := rings(r.objects)[0].Size().Width; w < 19 || w > 23 {
		t.Errorf("after a rebuild halfway the ring is %.1f across, want about 20", w)
	}
}

// The ripple stops with the renderer, and when nothing is left to move.
func TestRipple_Stops(t *testing.T) {
	test.NewTempApp(t)
	c, r := rippleChart(t, true)
	r.Destroy()
	if r.rippleTick != nil {
		t.Error("the ripple runs on after Destroy")
	}
	r.fullRebuild(geo.NewSize(400, 300))
	if r.rippleTick == nil {
		t.Error("the ripple did not start again")
	}
	c.option.Series[0].(*series.EffectScatterSeries).AnimateRipple = false
	r.fullRebuild(geo.NewSize(400, 300))
	if r.rippleTick != nil {
		t.Error("the ripple runs on with nothing to move")
	}
}

// stillApp is the test app of a user who turned animations off.
type stillApp struct{ bellui.App }

type stillSettings struct{ bellui.Settings }

func (a stillApp) Settings() bellui.Settings { return stillSettings{a.App.Settings()} }

func (stillSettings) ShowAnimations() bool { return false }

func TestRipple_StandsStillWithAnimationsOff(t *testing.T) {
	a := test.NewTempApp(t)
	bellui.SetCurrentApp(stillApp{a})
	defer bellui.SetCurrentApp(a)
	_, r := rippleChart(t, true)
	if r.rippleTick != nil {
		t.Error("the ripple runs with the user's animations off")
	}
	if rs := rings(r.objects); len(rs) != 2 || rs[0].Size().Width != 30 {
		t.Errorf("%d rings, want 2 standing at 30 across", len(rs))
	}
}
