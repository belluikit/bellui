package chart_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"

	"github.com/belluikit/bellui/x/charts/v2/axis"
	"github.com/belluikit/bellui/x/charts/v2/chart"
	"github.com/belluikit/bellui/x/charts/v2/series"
)

// wideFontTheme draws all text in a font that is wider than the app's.
type wideFontTheme struct{ bellui.Theme }

func (wideFontTheme) Font(bellui.TextStyle) bellui.Resource { return theme.DefaultTextMonospaceFont() }

// inWideFont shows o in a ThemeOverride with a wider font, and returns the texts that are
// drawn. test.LaidOutObjects makes new renderers, which are outside the override.
func inWideFont(t *testing.T, o core.CanvasObject) map[string]*canvas.Text {
	w := test.NewTempWindow(t, container.NewThemeOverride(o, wideFontTheme{test.Theme()}))
	w.Resize(geo.NewSize(500, 400))
	test.Frame(w.Canvas())
	texts := map[string]*canvas.Text{}
	var walk func(core.CanvasObject)
	walk = func(o core.CanvasObject) {
		if !o.Visible() {
			return
		}
		var in []core.CanvasObject
		switch o := o.(type) {
		case *canvas.Text:
			texts[o.Text()] = o
		case core.Widget:
			in = test.WidgetRenderer(o).Objects()
		case *bellui.Container:
			in = o.Objects()
		}
		for _, c := range in {
			walk(c)
		}
	}
	walk(w.Content())
	return texts
}

// The names and labels of a chart have room for their text in a ThemeOverride with a
// wider font (bellui#2319).
func TestThemeOverride_RoomForText(t *testing.T) {
	test.NewTempApp(t)
	fits := func(texts map[string]*canvas.Text, names ...string) {
		t.Helper()
		for _, name := range names {
			require.NotNil(t, texts[name], name)
			assert.LessOrEqual(t, texts[name].MinSize().Width, texts[name].Size().Width+0.5, name)
		}
	}
	const axisName = "iiiiiiiiiiiiiiiiiiii name"
	fits(inWideFont(t, chart.New(chart.Option{
		YAxis:  []axis.Config{{Name: axisName}},
		Series: []series.Series{&series.LineSeries{Data: []float64{1, 2, 3}}},
	})), axisName)
	fits(inWideFont(t, chart.New(chart.Option{Series: []series.Series{&series.HeatmapSeries{
		Data: []float64{1, 2, 3, 4}, Rows: 2, Cols: 2,
		XLabels: []string{"iiiiii 1", "iiiiii 2"}, YLabels: []string{"iiiiii a", "iiiiii b"},
	}}})), "iiiiii 1", "iiiiii 2", "iiiiii a", "iiiiii b")

	// Labels that would run into each other are left out.
	names := make([]string, 12)
	for i := range names {
		names[i] = "iiiiiiii " + string(rune('a'+i))
	}
	texts := inWideFont(t, chart.New(chart.Option{
		XAxis:  []axis.Config{{Type: axis.TypeCategory, Data: names}},
		Series: []series.Series{&series.LineSeries{Data: make([]float64, 12)}},
	}))
	var last *canvas.Text
	for _, name := range names {
		if x := texts[name]; x != nil {
			middle := func(x *canvas.Text) float32 { return x.Position().X + x.Size().Width/2 }
			if last != nil {
				assert.GreaterOrEqual(t, middle(x)-middle(last), x.MinSize().Width, "%q runs into %q", last.Text(), name)
			}
			last = x
		}
	}
	require.NotNil(t, last)
}
