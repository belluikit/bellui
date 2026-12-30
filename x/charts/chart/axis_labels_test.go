package chart

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"

	"github.com/belluikit/bellui/x/charts/v2/axis"
	"github.com/belluikit/bellui/x/charts/v2/interact"
	"github.com/belluikit/bellui/x/charts/v2/series"
)

// xLabels are the category labels drawn, left to right, and the gap between
// the closest two.
func xLabels(r *chartRenderer) (labels []string, closest float32) {
	type span struct {
		text   string
		lo, hi float32
	}
	var spans []span
	for _, o := range r.objects {
		if txt, ok := o.(*canvas.Text); ok && strings.HasPrefix(txt.Text(), "cat ") {
			mid := txt.Position().X + txt.Size().Width/2
			w := bellui.MeasureText(txt.Text(), txt.TextSize(), txt.TextStyle()).Width
			spans = append(spans, span{txt.Text(), mid - w/2, mid + w/2})
		}
	}
	sort.Slice(spans, func(i, j int) bool { return spans[i].lo < spans[j].lo })
	closest = 1e9
	for i, s := range spans {
		labels = append(labels, s.text)
		if i > 0 {
			closest = min(closest, s.lo-spans[i-1].hi)
		}
	}
	return labels, closest
}

// Category labels that would run into each other are thinned out to every n-th,
// with their tick marks; all were drawn, over each other (#343).
func TestCategoryAxis_ThinsItsLabels(t *testing.T) {
	test.NewTempApp(t)
	build := func(n int) (*Chart, *chartRenderer) {
		data, cats := make([]float64, n), make([]string, n)
		for i := range data {
			data[i], cats[i] = float64(i), fmt.Sprintf("cat %d", i)
		}
		c := New(Option{
			XAxis:    []axis.Config{{Type: axis.TypeCategory, Data: cats}},
			YAxis:    []axis.Config{axis.DefaultConfig(axis.TypeValue)},
			Series:   []series.Series{&series.LineSeries{SeriesName: "s", Data: data}},
			DataZoom: &interact.ZoomConfig{Enabled: true, MinSpan: 0.01, MaxSpan: 1},
		})
		c.Resize(geo.NewSize(400, 300))
		r := c.CreateRenderer().(*chartRenderer)
		r.fullRebuild(geo.NewSize(400, 300))
		return c, r
	}

	_, r := build(5)
	if got, _ := xLabels(r); len(got) != 5 {
		t.Errorf("5 categories show %v, want all of them", got)
	}
	for _, n := range []int{20, 60, 300} {
		_, r := build(n)
		got, closest := xLabels(r)
		if closest < 1 {
			t.Errorf("%d categories: the labels %v come within %.1f of each other", n, got, closest)
		}
		if len(got) < 4 || got[0] != "cat 0" {
			t.Errorf("%d categories show %v, want several from the first", n, got)
		}
	}

	// Zoomed, the labels kept are still multiples of one step from the first.
	c, r := build(300)
	c.SetZoomWindow(interact.DataWindow{Start: 0.31, End: 0.71})
	r.fullRebuild(geo.NewSize(400, 300))
	got, closest := xLabels(r)
	if closest < 1 || len(got) < 2 {
		t.Fatalf("zoomed: the labels %v come within %.1f of each other", got, closest)
	}
	var first, second int
	fmt.Sscanf(got[0], "cat %d", &first)
	fmt.Sscanf(got[1], "cat %d", &second)
	if step := second - first; first%step != 0 {
		t.Errorf("zoomed: the labels %v start off their step of %d, so panning would swap them", got, step)
	}
}
