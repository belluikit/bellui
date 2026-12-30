package chart

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/test"

	"github.com/belluikit/bellui/x/charts/v2/coord"
	"github.com/belluikit/bellui/x/charts/v2/interact"
	"github.com/belluikit/bellui/x/charts/v2/series"
)

// A map's tooltip, its clicks and its drill-down have the data: a choropleth's
// had the latitude of the region's centre for the value, a geo scatter's pixel
// positions (#1649). A map series shares its projection or there is none, and
// then a geo scatter had no hits at all.
func TestMapHits_HaveTheData(t *testing.T) {
	regions := &series.ChoroplethSeries{
		SeriesName: "c", GeoJSON: []byte(twoRegions), MapZoom: 1,
		RegionData: map[string]float64{"Atlantis": 3, "Lemuria": 7, "A missing one": 5},
	}
	points := &series.GeoScatterSeries{SeriesName: "g", Data: []float64{50, 20, -60, 40}, MapZoom: 1}
	// Elsewhere than the series' own centre, so that only the shared projection
	// places the hits. Its tiles are never served.
	base := &series.MapSeries{Center: [2]float64{20, 10}, Zoom: 1, TileURL: "http://127.0.0.1:1/{z}/{x}/{y}.png"}

	for _, tc := range []struct {
		name     string
		s        series.Series
		lon, lat float64
		text     string
		index    int
		value    interact.DataValue
	}{
		{"choropleth", regions, -20, -15, "c: Lemuria (7.0)", 1, interact.DataValue{X: 1, Y: 7, Label: "Lemuria"}},
		{"geo scatter", points, -60, 40, "g: Point 1 (40.0)", 1, interact.DataValue{X: -60, Y: 40, Label: "Point 1"}},
	} {
		for _, withMap := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, map %v", tc.name, withMap), func(t *testing.T) {
				list, gc := []series.Series{tc.s}, coord.NewGeoCoord(0, 0, 1)
				if withMap {
					list, gc = append([]series.Series{base}, list...), coord.NewGeoCoord(20, 10, 1)
				}
				c := markerChart(t, Option{Series: list})
				gc.SetBounds(c.renderSnap.plotRect)
				pos := gc.DataToPixel(tc.lon, tc.lat)

				c.handleHover(pos)
				if got := tooltipTexts(c); !reflect.DeepEqual(got, []string{tc.text}) {
					t.Errorf("tooltip %q, want %q", got, tc.text)
				}
				c.HoverOut() // a tap with the tooltip up pins it

				var clicked, drilled []interact.HitResult
				c.SetOnClick(func(h interact.HitResult) { clicked = append(clicked, h) })
				c.option.Drilldown = &DrilldownConfig{DataProvider: func(h interact.HitResult, _ []string) *Option {
					drilled = append(drilled, h)
					return &Option{}
				}}
				tapAt(c, pos.X, pos.Y)
				for name, got := range map[string][]interact.HitResult{"OnClick": clicked, "drill-down": drilled} {
					if len(got) != 1 || got[0].Value != tc.value || got[0].DataIndex != tc.index {
						t.Errorf("%s: %+v, want one hit of item %d with %+v", name, got, tc.index, tc.value)
					}
				}
				if got := c.DrillPath(); !reflect.DeepEqual(got, []string{tc.value.Label}) {
					t.Errorf("breadcrumb %q, want %q", got, tc.value.Label)
				}
			})
		}
	}
}

// tooltipTexts is the texts of the tooltip c shows.
func tooltipTexts(c *Chart) []string {
	r := test.WidgetRenderer(c).(*chartRenderer)
	var texts []string
	for _, o := range r.objects[len(r.cachedBaseObjs):] {
		if x, ok := o.(*canvas.Text); ok {
			texts = append(texts, x.Text())
		}
	}
	return texts
}
