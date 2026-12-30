package series

import (
	"fmt"
	"image/color"
	"math"
	"testing"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"

	"github.com/belluikit/bellui/x/charts/v2/axis"
	"github.com/belluikit/bellui/x/charts/v2/coord"
)

// exchanged returns the coordinate system of an upright plot, 300 by 200, and of
// the same plot with its axes exchanged, away from the origin, where the pixel
// (x, y) of the upright one is (1200-y, 300-x).
func exchanged(inverse bool) (up, lying *coord.Cartesian2D) {
	scales := func() (axis.Scale, axis.Scale) {
		lo, hi := -100.0, 100.0
		v := axis.NewLinearScale(5, &lo, &hi)
		v.SetRange(lo, hi)
		return axis.NewCategoryScale([]string{"a", "b", "c", "d", "e"}), v
	}
	c, v := scales()
	up = coord.NewCartesian2D(c, v)
	up.SetBounds(coord.Rect{W: 300, H: 200})
	up.SetInvert(false, inverse)
	c, v = scales()
	lying = coord.NewCartesian2D(v, c)
	lying.SetBounds(coord.Rect{X: 1000, W: 200, H: 300})
	lying.SetInvert(inverse, false)
	return up, lying
}

// corners are the two ends of a line, or the corners of anything else. Which
// comes first says nothing.
func corners(o core.CanvasObject) (geo.Position, geo.Position) {
	p, q := o.Position(), geo.Position{}
	if l, ok := o.(*canvas.Line); ok {
		p, q = l.Position1(), l.Position2()
	} else {
		q = geo.NewPos(p.X+o.Size().Width, p.Y+o.Size().Height)
	}
	return p, q
}

// falls reports whether a line runs down to the right, rather than up.
func falls(p, q geo.Position) bool { return (q.X-p.X)*(q.Y-p.Y) > 0 }

// extent is the top left and bottom right of both.
func extent(p, q geo.Position) (geo.Position, geo.Position) {
	return geo.NewPos(min(p.X, q.X), min(p.Y, q.Y)), geo.NewPos(max(p.X, q.X), max(p.Y, q.Y))
}

// Against a category Y axis every series with a value per index draws what it
// draws against a category X axis, with the axes exchanged, and has its hit
// areas there (#1676).
func TestLyingSeries_AreUprightOnesExchanged(t *testing.T) {
	data := []float64{20, 60.5, -35, 80, 43}
	candles := []CandlestickData{
		{Open: 10, Close: 30, Low: 5, High: 40},
		{Open: 30, Close: -20, Low: -50, High: 35},
		{Open: -20, Close: 5, Low: -20, High: 5}, // no wicks
	}
	boxes := []BoxplotData{{10, 20, 30, 40, 50}, {-60, -30, -20, 10, 70}}
	dash := LineStyle{Dash: []float32{6, 4}}
	for name, s := range map[string]Series{
		"bar":              &BarSeries{Data: data},
		"line":             &LineSeries{Data: data, Symbol: SymbolCircle},
		"line with gaps":   &LineSeries{Data: []float64{20, math.NaN(), -35, 80, 43}, ConnectNulls: true},
		"smooth line":      &LineSeries{Data: data, Smooth: true, LineStyle: dash},
		"smooth solid":     &LineSeries{Data: data, Smooth: true},
		"step at start":    &LineSeries{Data: data, Step: StepStart},
		"step in middle":   &LineSeries{Data: data, Step: StepMiddle},
		"step at end":      &LineSeries{Data: data, Step: StepEnd, LineStyle: dash},
		"area":             &LineSeries{Data: data, AreaStyle: &AreaStyle{}, Stack: "s"},
		"smooth area":      &LineSeries{Data: data, AreaStyle: &AreaStyle{}, Smooth: true, Stack: "s"},
		"pictorial":        &PictorialSeries{Data: data},
		"pictorial circle": &PictorialSeries{Data: data, Symbol: SymbolCircle},
		"candlestick":      &CandlestickSeries{Data: candles},
		"boxplot":          &BoxplotSeries{Data: boxes},
	} {
		for _, inverse := range []bool{false, true} {
			for _, progress := range []float32{1, 0.25} {
				t.Run(fmt.Sprintf("%s/inverse=%v/%g", name, inverse, progress), func(t *testing.T) {
					up, lying := exchanged(inverse)
					draw := func(cs coord.System) []core.CanvasObject {
						return NewRenderer(s.SeriesType()).Render(RenderContext{
							Series: s, Coord: cs, Viewport: cs.Bounds(), Color: color.White,
							Animate: progress < 1, AnimProgress: progress,
							StackOffsets: map[string][]float64{"s": {5, 10, -5, 10}},
						})
					}
					slack := 0.02
					if s.SeriesType() == TypeCandlestick && progress < 1 {
						slack = 1 // a body starts as a pixel on one side of its middle
					}
					want, got := draw(up), draw(lying)
					if len(want) < 2 && s.SeriesType() != TypeLine || len(want) == 0 || len(got) != len(want) {
						t.Fatalf("drew %d objects, upright %d", len(got), len(want))
					}
					for i := range want {
						a, b := corners(want[i])
						a, b = geo.NewPos(1200-a.Y, 300-a.X), geo.NewPos(1200-b.Y, 300-b.X)
						ga, gb := corners(got[i])
						_, line := want[i].(*canvas.Line)
						same := !line || falls(a, b) == falls(ga, gb)
						a, b = extent(a, b)
						ga, gb = extent(ga, gb)
						if !same || !near(ga, a, slack) || !near(gb, b, slack) {
							t.Errorf("object %d, %T, is from %v to %v, want %v to %v", i, got[i], ga, gb, a, b)
						}
					}
					reg, ok := s.(HitRegistrar)
					if !ok {
						return
					}
					var wantHits, gotHits hitList
					reg.RegisterHitAreas(&wantHits, 0, up, up.Bounds())
					reg.RegisterHitAreas(&gotHits, 0, lying, lying.Bounds())
					if len(wantHits.hits) < 3 || len(gotHits.hits) != len(wantHits.hits) {
						t.Fatalf("%d hit areas, upright %d", len(gotHits.hits), len(wantHits.hits))
					}
					for i, w := range wantHits.hits {
						g := gotHits.hits[i]
						if g.DataIndex != w.DataIndex || g.Value != w.Value {
							t.Errorf("hit %d is %+v, want the upright one's data, %+v", i, g, w)
						}
						if p := geo.NewPos(1200-w.PixelPos.Y, 300-w.PixelPos.X); !near(g.PixelPos, p, slack) {
							t.Errorf("hit %d is at %v, want %v", i, g.PixelPos, p)
						}
						r := [4]float32{1200 - w.Rect[1] - w.Rect[3], 300 - w.Rect[0] - w.Rect[2], w.Rect[3], w.Rect[2]}
						if w.Rect != ([4]float32{}) && (!near(geo.NewPos(g.Rect[0], g.Rect[1]), geo.NewPos(r[0], r[1]), slack) ||
							!near(geo.NewPos(g.Rect[2], g.Rect[3]), geo.NewPos(r[2], r[3]), slack)) {
							t.Errorf("hit %d's area is %v, want %v", i, g.Rect, r)
						}
					}
				})
			}
		}
	}
}

// hitList collects hit areas of both kinds.
type hitList struct{ hits []HitBar }

func (l *hitList) AddHitPoints(_ int, _ string, _ Type, points []HitPoint) {
	for _, p := range points {
		l.hits = append(l.hits, HitBar{DataIndex: p.DataIndex, PixelPos: p.PixelPos, Value: p.Value})
	}
}

func (l *hitList) AddHitBars(_ int, _ string, _ Type, bars []HitBar) {
	l.hits = append(l.hits, bars...)
}

func near(a, b geo.Position, slack float64) bool {
	return math.Hypot(float64(a.X-b.X), float64(a.Y-b.Y)) <= slack
}

// A lying bar of value 0, and a candle that did not move, are in the plot though
// they have no width: their category's tooltip lists them, as upright.
func TestLyingSeries_HitsWithoutWidth(t *testing.T) {
	_, lying := exchanged(false)
	for _, s := range []HitRegistrar{
		&BarSeries{Data: []float64{0, 10}},
		&CandlestickSeries{Data: []CandlestickData{{Open: 5, Close: 5, Low: 5, High: 5}, {Open: 1, Close: 2, Low: 1, High: 2}}},
	} {
		var l hitList
		s.RegisterHitAreas(&l, 0, lying, lying.Bounds())
		if len(l.hits) != 2 {
			t.Errorf("%T: %d hit areas, want 2", s, len(l.hits))
		}
	}
}

// The room of an index is a category's, for series of every length, and on a
// value X axis it is the series' own (#1675).
func TestPlacementCategory(t *testing.T) {
	up, lying := exchanged(false)
	lo, hi := 0.0, 10.0
	x := axis.NewLinearScale(5, &lo, &hi)
	x.SetRange(lo, hi)
	value := coord.NewCartesian2D(x, up.YScale())
	value.SetBounds(coord.Rect{W: 300, H: 200})
	for _, n := range []int{1, 2, 5} {
		for name, tc := range map[string]struct {
			cs   coord.System
			want float32
		}{"category X": {up, 60}, "category Y": {lying, 60}, "value X": {value, 300 / float32(n)}} {
			if got := placementOf(tc.cs).category(n); math.Abs(float64(got-tc.want)) > 1e-3 {
				t.Errorf("%s, %d points: %g, want %g", name, n, got, tc.want)
			}
		}
	}
}

// A line has a point for every pixel it runs along, which is the plot's height
// against a category Y axis.
func TestLyingLine_Points(t *testing.T) {
	_, lying := exchanged(false)
	lying.SetBounds(coord.Rect{W: 40, H: 300})
	const n = 250
	lying.YScale().SetRange(0, n-1)
	data := make([]float64, n)
	for i := range data {
		data[i] = float64(i % 7)
	}
	objs := NewRenderer(TypeLine).Render(RenderContext{Series: &LineSeries{Data: data}, Coord: lying, Viewport: lying.Bounds(), Color: color.White})
	if len(objs) != n-1 {
		t.Errorf("drew %d segments of %d points, want %d", len(objs), n, n-1)
	}
}

// A whisker runs from its own end of the box, on an Inverse Y axis too, where
// it ran across the box.
func TestBoxplot_WhiskersOutsideTheBox(t *testing.T) {
	for _, inverse := range []bool{false, true} {
		up, _ := exchanged(inverse)
		objs := NewRenderer(TypeBoxplot).Render(RenderContext{
			Series: &BoxplotSeries{Data: []BoxplotData{{10, 20, 30, 40, 50}}}, Coord: up, Viewport: up.Bounds(), Color: color.White,
		})
		whiskers := 0
		for _, o := range objs {
			if l, ok := o.(*canvas.Line); ok && l.Position1().X == l.Position2().X {
				whiskers++
				if h := max(l.Position1().Y, l.Position2().Y) - min(l.Position1().Y, l.Position2().Y); math.Abs(float64(h-10)) > 0.02 {
					t.Errorf("inverse=%v: a whisker from %v to %v, want it 10 long", inverse, l.Position1(), l.Position2())
				}
			}
		}
		if whiskers != 2 {
			t.Errorf("inverse=%v: %d whiskers", inverse, whiskers)
		}
	}
}
