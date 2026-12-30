package chart

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"

	"github.com/belluikit/bellui/x/charts/v2/axis"
	"github.com/belluikit/bellui/x/charts/v2/component"
	"github.com/belluikit/bellui/x/charts/v2/internal/decal"
	"github.com/belluikit/bellui/x/charts/v2/series"
)

var (
	cold = color.NRGBA{B: 200, A: 255}
	hot  = color.NRGBA{R: 200, A: 255}
	own  = color.NRGBA{G: 200, A: 255}
)

// coldToHot maps 0 to 10 to blue to red and to symbols of 10 to 30.
func coldToHot(series int) component.VisualMapConfig {
	return component.VisualMapConfig{
		Min: 0, Max: 10, SeriesIndex: series,
		InRange: component.VisualMapRange{Colors: []color.Color{cold, hot}, SymbolSizeMin: 10, SymbolSizeMax: 30},
	}
}

// drawn is what the chart draws with opt, at 800x600.
func drawn(t *testing.T, opt Option) (*Chart, []core.CanvasObject) {
	t.Helper()
	test.NewTempApp(t)
	c := New(opt)
	w := test.NewTempWindow(t, c)
	w.Resize(geo.NewSize(800, 600))
	return c, test.TempWidgetRenderer(t, c).Objects()
}

// fill is an object's colour, or nil.
func fill(o core.CanvasObject) color.Color {
	switch v := o.(type) {
	case *canvas.Rectangle:
		return v.FillColor()
	case *canvas.Circle:
		return v.FillColor()
	case *canvas.Polygon:
		return v.FillColor()
	}
	return nil
}

// inColor is the objects filled with one of colors.
func inColor(objs []core.CanvasObject, colors ...color.Color) []core.CanvasObject {
	var out []core.CanvasObject
	for _, o := range objs {
		for _, c := range colors {
			if fill(o) == c {
				out = append(out, o)
			}
		}
	}
	return out
}

// inPlot drops the objects below the plot, the legend's.
func inPlot(c *Chart, objs []core.CanvasObject) []core.CanvasObject {
	var out []core.CanvasObject
	for _, o := range objs {
		if pr := c.renderSnap.plotRect; o.Position().Y <= pr.Y+pr.H {
			out = append(out, o)
		}
	}
	return out
}

func describe(objs []core.CanvasObject) string {
	s := ""
	for _, o := range objs {
		s += fmt.Sprintf("%T %v %.0f; ", o, fill(o), o.Size().Width)
	}
	return s
}

// Every series the VisualMap covers draws its items in the mapped colours and
// sizes, over the colour it sets for itself.
func TestVisualMap_Items(t *testing.T) {
	data := []float64{0, 10}
	points := []float64{3, 0, 7, 10}
	value := []axis.Config{{Type: axis.TypeValue}}
	for _, tc := range []struct {
		s     series.Series
		sizes bool
		kind  string
	}{
		{&series.BarSeries{SeriesName: "s", Data: data, Color: own, Stack: "x"}, false, "*canvas.Rectangle"},
		{&series.ScatterSeries{SeriesName: "s", Data: points, Color: own}, true, "*canvas.Circle"},
		{&series.ScatterSeries{SeriesName: "s", Data: points, Color: own, Symbol: series.SymbolDiamond}, true, "*canvas.Polygon"},
		{&series.EffectScatterSeries{SeriesName: "s", Data: points, Color: own}, true, "*canvas.Circle"},
		{
			&series.LineSeries{SeriesName: "s", Data: data, Symbol: series.SymbolRect, LineStyle: series.LineStyle{Color: own}},
			true, "*canvas.Rectangle",
		},
	} {
		t.Run(fmt.Sprintf("%T", tc.s), func(t *testing.T) {
			opt := Option{
				VisualMap: []component.VisualMapConfig{coldToHot(-1)},
				Series:    []series.Series{tc.s},
				Legend:    &component.LegendConfig{},
			}
			if _, ok := tc.s.(*series.LineSeries); !ok {
				opt.XAxis = value
			}
			c, objs := drawn(t, opt)
			items := inPlot(c, inColor(objs, cold, hot))
			if len(items) != 2 || fill(items[0]) != cold || fill(items[1]) != hot {
				t.Fatalf("drew %s", describe(items))
			}
			for i, want := range []float32{10, 30} {
				if got := fmt.Sprintf("%T", items[i]); got != tc.kind {
					t.Errorf("item %d is a %s", i, got)
				}
				if got := items[i].Size().Width; tc.sizes && got != want {
					t.Errorf("item %d is %v wide, want %v", i, got, want)
				}
			}
			if n := len(inPlot(c, inColor(objs, own))); n != 0 {
				t.Errorf("%d items in the series' own colour", n)
			}
			if n := len(inColor(objs, own)); n != 1 {
				t.Errorf("the legend shows the series' own colour %d times, want once", n)
			}
		})
	}
}

// The ring around an effect scatter's point has the point's colour and grows
// with it.
func TestVisualMap_EffectScatterRing(t *testing.T) {
	_, objs := drawn(t, Option{
		XAxis: []axis.Config{{Type: axis.TypeValue}}, VisualMap: []component.VisualMapConfig{coldToHot(-1)},
		Series: []series.Series{&series.EffectScatterSeries{SeriesName: "s", Data: []float64{3, 0, 7, 10}}},
	})
	var rings []string
	for _, o := range objs {
		if c, ok := o.(*canvas.Circle); ok && c.StrokeWidth() > 0 {
			rings = append(rings, fmt.Sprintf("%v %.0f", c.StrokeColor(), c.Size().Width))
		}
	}
	if got := fmt.Sprint(rings); got != "[{0 0 200 60} 25 {200 0 0 60} 75]" {
		t.Errorf("rings %s", got)
	}
}

// heatCells samples the middle of each cell of the heatmap drawn in objs.
func heatCells(t *testing.T, objs []core.CanvasObject, cols int) []color.NRGBA {
	t.Helper()
	for _, o := range objs {
		if r, ok := o.(*canvas.Raster); ok {
			img := r.Generator()(10*cols, 10)
			var out []color.NRGBA
			for i := range cols {
				out = append(out, color.NRGBAModel.Convert(img.At(10*i+5, 5)).(color.NRGBA))
			}
			return out
		}
	}
	t.Fatal("no heatmap drawn")
	return nil
}

// A heatmap takes the VisualMap's colours and range, unless it has its own
// stops. A missing value is left out.
func TestVisualMap_Heatmap(t *testing.T) {
	hs := &series.HeatmapSeries{SeriesName: "h", Rows: 1, Cols: 4, Data: []float64{0, 10, 100, math.NaN()}}
	opt := Option{VisualMap: []component.VisualMapConfig{coldToHot(-1)}, Series: []series.Series{hs}}
	_, objs := drawn(t, opt)
	if got := heatCells(t, objs, 4); fmt.Sprint(got) != fmt.Sprint([]color.NRGBA{cold, hot, hot, {}}) {
		t.Errorf("cells %v", got)
	}

	hs.ColorStops = []series.HeatmapColorStop{{Position: 0, Color: own}, {Position: 1, Color: own}}
	_, objs = drawn(t, opt)
	if got := heatCells(t, objs, 4)[0]; got != own {
		t.Errorf("with its own stops a cell is %v", got)
	}

	hs.ColorStops = nil
	opt.VisualMap = nil
	_, objs = drawn(t, opt)
	if got := heatCells(t, objs, 4)[0]; got == cold || got.A == 0 {
		t.Errorf("without a VisualMap a cell is %v", got)
	}
}

// Which series, which dimension, and what when several apply.
func TestVisualMap_Selection(t *testing.T) {
	two := []series.Series{
		&series.BarSeries{SeriesName: "a", Data: []float64{10, 10}, Color: own},
		&series.BarSeries{SeriesName: "b", Data: []float64{0, 0.001}, Color: own},
	}
	byIndex := coldToHot(-1)
	byIndex.Dimension, byIndex.Max = 1, 1
	other := coldToHot(-1)
	other.Dimension = 2
	onlySize := coldToHot(-1)
	onlySize.InRange.Colors = nil
	green := coldToHot(0)
	green.InRange.Colors = []color.Color{color.NRGBA{G: 1, A: 255}}
	for name, tc := range map[string]struct {
		maps []component.VisualMapConfig
		want []color.Color // a, a, b, b
	}{
		"all":                 {[]component.VisualMapConfig{coldToHot(-1)}, []color.Color{hot, hot, cold, color.NRGBA{B: 199, A: 255}}},
		"the first":           {[]component.VisualMapConfig{coldToHot(0)}, []color.Color{hot, hot, own, own}},
		"the second":          {[]component.VisualMapConfig{coldToHot(1)}, []color.Color{own, own, cold, color.NRGBA{B: 199, A: 255}}},
		"none of them":        {[]component.VisualMapConfig{coldToHot(2)}, []color.Color{own, own, own, own}},
		"by index":            {[]component.VisualMapConfig{byIndex}, []color.Color{cold, hot, cold, hot}},
		"no such dimension":   {[]component.VisualMapConfig{other}, []color.Color{own, own, own, own}},
		"sizes only":          {[]component.VisualMapConfig{onlySize}, []color.Color{own, own, own, own}},
		"the last one wins":   {[]component.VisualMapConfig{coldToHot(-1), green}, []color.Color{green.InRange.Colors[0], green.InRange.Colors[0], cold, color.NRGBA{B: 199, A: 255}}},
		"sizes after colours": {[]component.VisualMapConfig{coldToHot(0), onlySize}, []color.Color{hot, hot, own, own}},
	} {
		t.Run(name, func(t *testing.T) {
			_, objs := drawn(t, Option{VisualMap: tc.maps, Series: two})
			var got []color.Color
			var seen []core.CanvasObject
			for _, o := range objs {
				if r, ok := o.(*canvas.Rectangle); ok && len(got) < 4 && r.Size().Width > 50 && r.Size().Width < 400 {
					got, seen = append(got, r.FillColor()), append(seen, o)
				}
			}
			if fmt.Sprint(got) != fmt.Sprint(tc.want) {
				t.Errorf("bars %s, want %v", describe(seen), tc.want)
			}
		})
	}
}

// A symbol mapped to size 0 is not the default size.
func TestVisualMap_SizeZero(t *testing.T) {
	vm := coldToHot(-1)
	vm.InRange.SymbolSizeMin = 0
	_, objs := drawn(t, Option{
		XAxis: []axis.Config{{Type: axis.TypeValue}}, VisualMap: []component.VisualMapConfig{vm},
		Series: []series.Series{&series.ScatterSeries{SeriesName: "s", Data: []float64{3, 0, 7, 10}}},
	})
	for _, o := range inColor(objs, cold) {
		if o.Size().Width != 0 {
			t.Errorf("the point is %v wide", o.Size().Width)
		}
	}
}

// Sizes may shrink as the value grows, down to nothing. A missing value keeps
// the series' own size.
func TestVisualMap_SizesDownAndMissing(t *testing.T) {
	vm := coldToHot(-1)
	vm.InRange.SymbolSizeMin, vm.InRange.SymbolSizeMax = 30, 0
	r := &chartRenderer{visualMap: []component.VisualMapConfig{vm}}
	items := r.itemStyles(0)
	for y, want := range map[float64]float32{0: 30, 5: 15, 10: 0} {
		if got := items.Size(0, y, 7); got != want {
			t.Errorf("at %v the size is %v, want %v", y, got, want)
		}
	}
	if got := items.Size(0, math.NaN(), 7); got != 7 {
		t.Errorf("a missing value has size %v, want the series' own, 7", got)
	}
}

// rasters is the rasters in objs.
func rasters(objs []core.CanvasObject) []*canvas.Raster {
	var out []*canvas.Raster
	for _, o := range objs {
		if r, ok := o.(*canvas.Raster); ok {
			out = append(out, r)
		}
	}
	return out
}

func decals(p ...component.DecalPattern) *component.DecalConfig {
	return &component.DecalConfig{Enabled: true, Patterns: p}
}

// samePixels reports whether two rasters draw the same.
func samePixels(a, b *canvas.Raster) bool {
	w, h := int(a.Size().Width)+1, int(a.Size().Height)+1
	return a.Size() == b.Size() && fmt.Sprint(a.Generator()(w, h).(*image.NRGBA).Pix) == fmt.Sprint(b.Generator()(w, h).(*image.NRGBA).Pix)
}

// Each bar, and its series' swatch in the legend, has the series' pattern over
// it, in an ink that shows on its colour.
func TestDecal_BarsAndLegend(t *testing.T) {
	white := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	navy := color.NRGBA{B: 80, A: 255}
	opt := Option{
		Decal: decals(component.DecalStripe, component.DecalDot),
		Series: []series.Series{
			&series.BarSeries{SeriesName: "a", Data: []float64{1, 2}, Color: white, CornerRadius: 9},
			&series.BarSeries{SeriesName: "b", Data: []float64{3, 4}, Color: navy},
			&series.LineSeries{SeriesName: "c", Data: []float64{3, 4}},
		},
	}
	_, objs := drawn(t, opt)
	var overlaid int
	for i, o := range objs {
		r, ok := o.(*canvas.Raster)
		if !ok {
			continue
		}
		overlaid++
		under, ok := objs[i-1].(*canvas.Rectangle)
		if !ok || under.Position() != r.Position() || under.Size() != r.Size() {
			t.Fatalf("the pattern at %v is not over a bar or swatch", r.Position())
		}
		pattern, ink := decal.Stripe, color.Color(color.Black)
		if under.FillColor() == navy {
			pattern, ink = decal.Dot, color.White
		}
		if !samePixels(r, decal.Rect(pattern, r.Position(), r.Size(), under.CornerRadius(), ink)) {
			t.Errorf("the pattern over %v is not the series' own", under.FillColor())
		}
	}
	if overlaid != 6 {
		t.Errorf("%d patterns, want 4 over the bars and 2 in the legend", overlaid)
	}

	opt.Decal = &component.DecalConfig{Patterns: opt.Decal.Patterns} // not enabled
	if _, objs = drawn(t, opt); len(rasters(objs)) != 0 {
		t.Error("patterns are drawn though not enabled")
	}
}

// A bar cut by the plot's edge has its pattern cut with it.
func TestDecal_CutBar(t *testing.T) {
	c, _ := drawn(t, Option{
		Decal:  decals(component.DecalStripe),
		Series: []series.Series{&series.BarSeries{SeriesName: "a", Data: []float64{1, 2, 3, 4}}},
	})
	cs := c.renderSnap.coordSystems[0]
	vp := cs.Bounds()
	vp.X += vp.W / 8 // in the middle of the first bar
	vp.W -= vp.W / 8
	r := series.NewRenderer(series.TypeBar)
	items := c.renderer.itemStyles(0)
	objs := r.Render(series.RenderContext{Series: c.option.Series[0], Coord: cs, Viewport: vp, Color: own, Items: items})
	for _, o := range objs {
		if o.Position().X < vp.X {
			t.Errorf("a %T reaches out of the plot, to %v", o, o.Position().X)
		}
	}
	if n := len(rasters(objs)); n != 4 {
		t.Errorf("%d patterns, want 4", n)
	}
}

// A pie's slices have a pattern each, in the colours that show on them, under
// the labels.
func TestDecal_Pie(t *testing.T) {
	white, navy := color.NRGBA{R: 255, G: 255, B: 255, A: 255}, color.NRGBA{B: 80, A: 255}
	ps := &series.PieSeries{
		SeriesName: "p", InnerRadius: 0.5, ShowLabels: true, StartAngle: 30, PadAngle: 4,
		Data: []series.PieDataItem{{Name: "x", Value: 1, Color: white}, {Name: "y", Value: 3, Color: navy}},
	}
	c, objs := drawn(t, Option{
		Decal:  decals(component.DecalCross, component.DecalDiagonal),
		Legend: &component.LegendConfig{},
		Series: []series.Series{ps},
	})
	rs := rasters(objs)
	if len(rs) != 1 {
		t.Fatalf("%d patterns, want the pie's alone, and none in the legend", len(rs))
	}
	l := ps.ComputePieLayout(c.renderSnap.plotRect)
	want := decal.Pie([]decal.Sector{
		{Start: 32, End: 118, Pattern: decal.Cross, Color: color.Black},
		{Start: 122, End: 388, Pattern: decal.Diagonal, Color: color.White},
	}, geo.NewPos(l.CenterX, l.CenterY), l.OuterR, l.OuterR/2)
	if rs[0].Position() != want.Position() || !samePixels(rs[0], want) {
		t.Error("the pie's patterns are not its slices'")
	}
	raster, text := -1, -1
	for i, o := range objs {
		switch v := o.(type) {
		case *canvas.Raster:
			raster = i
		case *canvas.Text:
			if v.Text() == "x" {
				text = i
			}
		}
	}
	if text < raster {
		t.Error("the pattern is over the labels")
	}
}

// The public patterns are the drawn ones.
func TestDecal_PatternValues(t *testing.T) {
	for p, want := range map[component.DecalPattern]decal.Pattern{
		component.DecalNone: decal.None, component.DecalStripe: decal.Stripe, component.DecalDot: decal.Dot,
		component.DecalCross: decal.Cross, component.DecalDiagonal: decal.Diagonal,
	} {
		if decal.Pattern(p) != want {
			t.Errorf("pattern %d is %d", p, want)
		}
	}
}
