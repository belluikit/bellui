package series

import (
	"image/color"
	"math"
	"testing"

	"github.com/belluikit/bellui/x/charts/v2/coord"
)

var sankeyPlot = coord.Rect{X: 10, Y: 20, W: 600, H: 400}

// A node is in the column after its last source, links run from node edge to
// node edge at the scale of the nodes, and everything is inside the plot. Only
// two columns were laid out, and a link was a flat bar between the two nodes'
// middles, touching neither (#343).
func TestSankey_Layout(t *testing.T) {
	links := []SankeyLink{
		{0, 3, 30},
		{1, 3, 20},
		{1, 4, 15},
		{2, 3, 12},
		{3, 5, 25},
		{3, 6, 27},
		{3, 7, 10},
		{4, 5, 10},
		{4, 6, 5},
		{0, 6, 8},
	}
	nodes, bands := layoutSankey(8, links, sankeyPlot)
	for i, want := range []int{0, 0, 0, 1, 1, 2, 2, 2} {
		if nodes[i].column != want {
			t.Errorf("node %d is in column %d, want %d", i, nodes[i].column, want)
		}
	}
	scale := nodes[3].h / 62 // node 3: 62 in, 62 out
	outOf, into := map[int]float32{}, map[int]float32{}
	for i, b := range bands {
		l := links[i]
		src, dst := nodes[l.Source], nodes[l.Target]
		if b.x0 != src.x+sankeyNodeWidth || b.x1 != dst.x {
			t.Errorf("link %d runs from x=%v to %v, want %v to %v", i, b.x0, b.x1, src.x+sankeyNodeWidth, dst.x)
		}
		if math.Abs(float64(b.h-float32(l.Value)*scale)) > 0.01 {
			t.Errorf("link %d is %v high, want %v", i, b.h, float32(l.Value)*scale)
		}
		for what, at := range map[string][2]float32{"leaves": {b.y0, src.y}, "arrives": {b.y1, dst.y}} {
			n := src
			if what == "arrives" {
				n = dst
			}
			if at[0] < n.y-0.01 || at[0]+b.h > n.y+n.h+0.01 {
				t.Errorf("link %d %s at %v..%v, off its node %v..%v", i, what, at[0], at[0]+b.h, n.y, n.y+n.h)
			}
		}
		outOf[l.Source] += b.h
		into[l.Target] += b.h
	}
	for i, n := range nodes {
		if got := max(outOf[i], into[i]); math.Abs(float64(got-n.h)) > 0.05 {
			t.Errorf("node %d is %v high with %v of links", i, n.h, got)
		}
		if n.y < sankeyPlot.Y-0.01 || n.y+n.h > sankeyPlot.Y+sankeyPlot.H+0.01 {
			t.Errorf("node %d at %v..%v is outside the plot", i, n.y, n.y+n.h)
		}
		for j, m := range nodes[:i] {
			if m.column == n.column && m.y < n.y+n.h && n.y < m.y+m.h {
				t.Errorf("nodes %d and %d overlap", j, i)
			}
		}
	}
	// Links side by side don't cover each other.
	for i := range bands {
		for j := range bands[:i] {
			a, b := bands[i], bands[j]
			if links[i].Source == links[j].Source && a.y0 < b.y0+b.h-0.01 && b.y0 < a.y0+a.h-0.01 {
				t.Errorf("links %d and %d leave at the same place", j, i)
			}
			if links[i].Target == links[j].Target && a.y1 < b.y1+b.h-0.01 && b.y1 < a.y1+a.h-0.01 {
				t.Errorf("links %d and %d arrive at the same place", j, i)
			}
		}
	}
}

// Columns are moved towards what they are linked to: two parallel flows given
// in opposite orders don't cross.
func TestSankey_Uncrosses(t *testing.T) {
	_, bands := layoutSankey(4, []SankeyLink{{0, 3, 10}, {1, 2, 10}}, sankeyPlot)
	if (bands[0].y0 < bands[1].y0) != (bands[0].y1 < bands[1].y1) {
		t.Errorf("the links cross: %+v", bands)
	}
}

// Links arrive in the order of their sources, whatever order they are given in,
// and a node nothing leaves is in the last column.
func TestSankey_OrderAndLastColumn(t *testing.T) {
	nodes, bands := layoutSankey(3, []SankeyLink{{1, 2, 10}, {0, 2, 10}}, sankeyPlot)
	if (nodes[1].y < nodes[0].y) != (bands[0].y1 < bands[1].y1) {
		t.Errorf("the links cross on their way in: %+v", bands)
	}
	nodes, _ = layoutSankey(4, []SankeyLink{{0, 1, 5}, {1, 2, 5}, {0, 3, 5}}, sankeyPlot)
	if nodes[3].column != 2 {
		t.Errorf("a node nothing leaves is in column %d, want the last, 2", nodes[3].column)
	}
}

// Links that name no node, a node's link to itself, cycles and empty data don't
// hang, panic or draw nonsense.
func TestSankey_OddData(t *testing.T) {
	render := func(nodes int, links ...SankeyLink) int {
		s := &SankeySeries{Nodes: make([]SankeyNode, nodes), Links: links}
		filled, _ := pathsIn(NewRenderer(TypeSankey).Render(RenderContext{Series: s, Viewport: sankeyPlot, Color: color.White}))
		for _, p := range filled {
			for _, pt := range pathPoints(p) {
				if math.IsNaN(float64(pt.X)) || math.IsNaN(float64(pt.Y)) {
					t.Errorf("drawn at %v", pt)
				}
			}
		}
		return len(filled)
	}
	if n := render(2, SankeyLink{0, 5, 1}, SankeyLink{-1, 1, 1}, SankeyLink{0, 0, 3}, SankeyLink{0, 1, 0}, SankeyLink{0, 1, math.NaN()}); n != 0 {
		t.Errorf("drew %d links of none", n)
	}
	if n := render(3, SankeyLink{0, 1, 1}, SankeyLink{1, 2, 1}, SankeyLink{2, 0, 1}); n != 3 {
		t.Errorf("drew %d links of a cycle of 3", n)
	}
	render(1)
	render(200, SankeyLink{0, 1, 1})
}
