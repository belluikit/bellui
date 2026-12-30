package interact

import (
	"slices"
	"testing"

	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/x/charts/v2/axis"
	"github.com/belluikit/bellui/x/charts/v2/coord"
	"github.com/belluikit/bellui/x/charts/v2/series"
)

func makeTestCoord() *coord.Cartesian2D {
	xScale := axis.NewLinearScale(5, nil, nil)
	yScale := axis.NewLinearScale(5, nil, nil)
	xScale.SetRange(0, 4)
	yScale.SetRange(0, 100)
	c := coord.NewCartesian2D(xScale, yScale)
	c.SetBounds(coord.Rect{X: 0, Y: 0, W: 400, H: 300})
	return c
}

func TestHitTester_FindNearest_Line(t *testing.T) {
	ht := NewHitTester()
	cs := makeTestCoord()
	data := []float64{10, 50, 90, 30, 70}
	ht.AddLineSeries(0, "test", series.TypeLine, cs, data)

	// Click near the pixel position of data[1] (value 50)
	p1 := cs.DataToPixel(1, 50)
	hit := ht.FindNearest(geo.NewPos(p1.X+2, p1.Y+2), 20)
	if hit == nil {
		t.Fatal("expected a hit")
	}
	if hit.DataIndex != 1 {
		t.Errorf("expected DataIndex 1, got %d", hit.DataIndex)
	}
	if hit.SeriesName != "test" {
		t.Errorf("expected SeriesName 'test', got %q", hit.SeriesName)
	}
}

func TestHitTester_FindNearest_Miss(t *testing.T) {
	ht := NewHitTester()
	cs := makeTestCoord()
	ht.AddLineSeries(0, "test", series.TypeLine, cs, []float64{10, 50})

	// Click far from any point
	hit := ht.FindNearest(geo.NewPos(9999, 9999), 20)
	if hit != nil {
		t.Error("expected no hit for distant click")
	}
}

func TestHitTester_FindAllAtX(t *testing.T) {
	ht := NewHitTester()
	cs := makeTestCoord()
	ht.AddLineSeries(0, "A", series.TypeLine, cs, []float64{10, 50, 90})
	ht.AddLineSeries(1, "B", series.TypeLine, cs, []float64{20, 60, 80})

	// Click near X position of data[1]
	p1 := cs.DataToPixel(1, 50)
	hits := ht.FindAllAtX(geo.NewPos(p1.X, 150), 30)
	if len(hits) != 2 {
		t.Errorf("expected 2 hits (axis trigger), got %d", len(hits))
	}
}

// Bars and candles take part in the axis trigger: a pane with only bars or
// candles had no axis tooltip or crosshair, and a bar beside a line at the
// same X was left out of the hits (#343).
func TestHitTester_FindAllAtX_BarsAndCandles(t *testing.T) {
	cs := makeTestCoord()
	p1 := cs.DataToPixel(1, 50)

	bars := NewHitTester()
	bars.AddBarSeries(0, "bars", cs, []float64{40, 60, 80}, 40)
	if hits := bars.FindAllAtX(geo.NewPos(p1.X+5, 10), 30); len(hits) != 1 || hits[0].DataIndex != 1 {
		t.Errorf("bars only: FindAllAtX = %+v, want bar 1", hits)
	}

	candles := NewHitTester()
	candles.AddCandlestickBars(0, "candles", cs, []series.CandlestickData{
		{Open: 10, Close: 20, Low: 5, High: 25},
		{Open: 20, Close: 30, Low: 15, High: 35},
	}, 20)
	if hits := candles.FindAllAtX(geo.NewPos(p1.X-5, 10), 30); len(hits) != 1 || hits[0].DataIndex != 1 {
		t.Errorf("candles only: FindAllAtX = %+v, want candle 1", hits)
	}

	mixed := NewHitTester()
	mixed.AddLineSeries(0, "line", series.TypeLine, cs, []float64{10, 50, 90})
	mixed.AddBarSeries(1, "bars", cs, []float64{40, 60, 80}, 40)
	hits := mixed.FindAllAtX(geo.NewPos(p1.X, 150), 30)
	if len(hits) != 2 || hits[0].SeriesName != "line" || hits[1].SeriesName != "bars" {
		t.Errorf("line and bars: FindAllAtX = %+v, want the line's and the bar's point 1, in series order", hits)
	}

	mixed.Clear()
	if hits := mixed.FindAllAtX(geo.NewPos(p1.X, 150), 30); hits != nil {
		t.Errorf("after Clear, FindAllAtX = %+v, want nothing", hits)
	}
}

func TestHitTester_BarRect(t *testing.T) {
	ht := NewHitTester()
	cs := makeTestCoord()
	data := []float64{50, 80}
	ht.AddBarSeries(0, "bars", cs, data, 40) // barWidth=40px

	// Click inside the first bar
	p0 := cs.DataToPixel(0, 50)
	baseline := cs.DataToPixel(0, 0)
	midY := (p0.Y + baseline.Y) / 2
	hit := ht.FindNearest(geo.NewPos(p0.X, midY), 100)
	if hit == nil {
		t.Fatal("expected hit inside bar")
	}
	if hit.DataIndex != 0 {
		t.Errorf("expected DataIndex 0, got %d", hit.DataIndex)
	}
}

func TestHitTester_Pie(t *testing.T) {
	ht := NewHitTester()
	center := geo.NewPos(200, 200)
	radius := float32(100)
	sectors := []PieSectorData{
		MakePieSector(0, 0, 180, "Top", 50),
		MakePieSector(1, 180, 360, "Bottom", 50),
	}
	ht.AddPieSeries(0, "pie", center, radius, sectors)

	// Click at top (angle ~0, inside radius)
	hit := ht.FindNearest(geo.NewPos(200, 110), 200)
	if hit == nil {
		t.Fatal("expected hit in pie")
	}
	if hit.DataIndex != 0 {
		t.Errorf("expected top sector (index 0), got %d", hit.DataIndex)
	}

	// Click outside radius
	hit = ht.FindNearest(geo.NewPos(200, 50), 200)
	if hit != nil {
		t.Error("expected no hit outside pie radius")
	}
}

func TestHitTester_Clear(t *testing.T) {
	ht := NewHitTester()
	cs := makeTestCoord()
	ht.AddLineSeries(0, "test", series.TypeLine, cs, []float64{10})
	ht.Clear()

	p := cs.DataToPixel(0, 10)
	hit := ht.FindNearest(geo.NewPos(p.X, p.Y), 20)
	if hit != nil {
		t.Error("expected no hit after Clear")
	}
}

// FindAllAtY is one hit per series at the nearest Y within the threshold.
func TestHitTester_FindAllAtY(t *testing.T) {
	ht := NewHitTester()
	bar := func(i int, x, y float32) series.HitBar {
		return series.HitBar{DataIndex: i, Rect: [4]float32{0, y - 5, x, 10}, PixelPos: geo.NewPos(x, y)}
	}
	ht.AddHitBars(0, "bars", series.TypeBar, []series.HitBar{bar(0, 300, 50), bar(1, 20, 100)})
	ht.AddHitPoints(1, "points", series.TypeScatter, []series.HitPoint{
		{DataIndex: 0, PixelPos: geo.NewPos(10, 100)},
		{DataIndex: 1, PixelPos: geo.NewPos(90, 100.5)}, // the same row
		{DataIndex: 2, PixelPos: geo.NewPos(10, 50)},
	})
	for _, tc := range []struct {
		y, threshold float32
		want         []int // per series, its data index
	}{
		{y: 52, threshold: 30, want: []int{0, 2}},
		{y: 98, threshold: 30, want: []int{1, 0}},
		{y: 130, threshold: 30, want: []int{1, 0}}, // on the threshold
		{y: 131, threshold: 30},
		{y: 75, threshold: 10},
	} {
		hits := ht.FindAllAtY(geo.NewPos(500, tc.y), tc.threshold)
		var got []int
		for i, h := range hits {
			if h.SeriesIndex != i {
				t.Errorf("y=%g: hit %d is of series %d", tc.y, i, h.SeriesIndex)
			}
			got = append(got, h.DataIndex)
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("y=%g within %g: data %v, want %v", tc.y, tc.threshold, got, tc.want)
		}
	}
	if hits := NewHitTester().FindAllAtY(geo.NewPos(1, 1), 30); hits != nil {
		t.Errorf("an empty tester hit %+v", hits)
	}
}
