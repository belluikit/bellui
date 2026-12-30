package series

import (
	"image/color"
	"math"
	"sort"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"

	"github.com/belluikit/bellui/x/charts/v2/coord"
	"github.com/belluikit/bellui/x/charts/v2/internal/polyfill"
)

// SankeyNode represents a node in a sankey diagram.
type SankeyNode struct {
	Name  string
	Color color.Color
}

// SankeyLink represents a flow between two nodes.
type SankeyLink struct {
	Source, Target int     // indices into SankeySeries.Nodes
	Value          float64 // flow magnitude
}

// SankeySeries configures a sankey flow diagram.
type SankeySeries struct {
	SeriesName string
	Nodes      []SankeyNode
	Links      []SankeyLink
}

func (s *SankeySeries) SeriesType() Type { return TypeSankey }
func (s *SankeySeries) Name() string     { return s.SeriesName }
func (s *SankeySeries) sealed()          {}

func init() {
	RegisterRenderer(TypeSankey, func() Renderer { return &sankeyRenderer{} })
}

type sankeyRenderer struct{}

func (r *sankeyRenderer) Render(ctx RenderContext) []core.CanvasObject {
	ss, ok := ctx.Series.(*SankeySeries)
	if !ok || len(ss.Nodes) == 0 {
		return nil
	}

	// Links to nodes that aren't there, to themselves or without a flow have
	// nothing to draw.
	var links []SankeyLink
	for _, l := range ss.Links {
		if l.Source >= 0 && l.Source < len(ss.Nodes) && l.Target >= 0 && l.Target < len(ss.Nodes) &&
			l.Source != l.Target && l.Value > 0 && !math.IsInf(l.Value, 0) {
			links = append(links, l)
		}
	}
	nodes, bands := layoutSankey(len(ss.Nodes), links, ctx.Viewport)

	nodeColor := func(i int) color.Color {
		if c := ss.Nodes[i].Color; c != nil {
			return c
		}
		return DefaultPalette[i%len(DefaultPalette)]
	}

	var objects []core.CanvasObject
	for i, b := range bands {
		r, g, bl, _ := nodeColor(links[i].Source).RGBA()
		fill := color.NRGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(bl >> 8), A: 60}
		if path := polyfill.Fill(b.outline(), fill, ctx.Viewport); path != nil {
			objects = append(objects, path)
		}
	}

	for i, n := range ss.Nodes {
		p := nodes[i]
		rect := canvas.NewRectangle(nodeColor(i))
		rect.SetCornerRadius(2)
		rect.Move(geo.NewPos(p.x, p.y))
		rect.Resize(geo.NewSize(sankeyNodeWidth, p.h))
		objects = append(objects, rect)

		if n.Name != "" {
			label := canvas.NewText(n.Name, backgroundLabelColor(ctx, color.NRGBA{R: 220, G: 220, B: 220, A: 255}))
			label.SetTextSize(10)
			labelW := float32(len(n.Name))*6 + 4
			if p.x < ctx.Viewport.X+ctx.Viewport.W/2 {
				label.Move(geo.NewPos(p.x+sankeyNodeWidth+4, p.y+p.h/2-6))
			} else {
				label.SetAlignment(bellui.TextAlignTrailing)
				label.Move(geo.NewPos(p.x-labelW-4, p.y+p.h/2-6))
			}
			label.Resize(geo.NewSize(labelW, 12))
			objects = append(objects, label)
		}
	}
	return objects
}

const (
	sankeyNodeWidth float32 = 20
	sankeyNodeGap   float32 = 8
	sankeyMinNode   float32 = 4
	sankeyMargin    float32 = 10
)

// sankeyNode is where a node is drawn.
type sankeyNode struct {
	x, y, h float32
	column  int
}

// sankeyBand is a link: a band of height h from the source's right edge to the
// target's left one.
type sankeyBand struct {
	x0, y0, x1, y1, h float32
}

// outline is the band as a polygon: its edges leave and arrive level.
func (b sankeyBand) outline() []geo.Position {
	const steps = 24
	at := func(t float32) geo.Position {
		// A cubic with its control points halfway across.
		u := 1 - t
		mid := (b.x0 + b.x1) / 2
		return geo.NewPos(
			u*u*u*b.x0+3*u*u*t*mid+3*u*t*t*mid+t*t*t*b.x1,
			(u*u*u+3*u*u*t)*b.y0+(3*u*t*t+t*t*t)*b.y1)
	}
	pts := make([]geo.Position, 0, 2*(steps+1))
	for i := 0; i <= steps; i++ {
		pts = append(pts, at(float32(i)/steps))
	}
	for i := steps; i >= 0; i-- {
		p := at(float32(i) / steps)
		pts = append(pts, geo.NewPos(p.X, p.Y+b.h))
	}
	return pts
}

// layoutSankey places n nodes and the links between them in vp. A node is in
// the column after the last of its sources, one without targets in the last
// column. Heights are to one scale, set by the fullest column. The columns are
// then moved up and down a few times towards what they are linked to, which
// takes out most of the crossings.
func layoutSankey(n int, links []SankeyLink, vp coord.Rect) ([]sankeyNode, []sankeyBand) {
	in, out := make([][]int, n), make([][]int, n) // link indices
	for i, l := range links {
		out[l.Source] = append(out[l.Source], i)
		in[l.Target] = append(in[l.Target], i)
	}

	// Columns, sources first. A cycle never becomes free: its nodes are taken
	// in order, and a link back to an earlier column is drawn as it lies.
	nodes := make([]sankeyNode, n)
	waiting := make([]int, n)
	done := make([]bool, n)
	for i := range waiting {
		waiting[i] = len(in[i])
	}
	last := 0
	for placed := 0; placed < n; placed++ {
		next := -1
		for i := range nodes {
			if !done[i] && (next < 0 || waiting[i] == 0 && waiting[next] > 0) {
				next = i
			}
		}
		done[next] = true
		last = max(last, nodes[next].column)
		for _, li := range out[next] {
			t := links[li].Target
			if !done[t] {
				nodes[t].column = max(nodes[t].column, nodes[next].column+1)
			}
			waiting[t]--
		}
	}
	for i := range nodes {
		if len(out[i]) == 0 && len(in[i]) > 0 {
			nodes[i].column = last
		}
	}
	columns := make([][]int, last+1)
	for i := range nodes {
		c := nodes[i].column
		columns[c] = append(columns[c], i)
		nodes[i].x = vp.X + sankeyMargin
		if last > 0 {
			nodes[i].x += (vp.W - sankeyNodeWidth - 2*sankeyMargin) * float32(c) / float32(last)
		}
	}

	// One scale for every column: pixels per flow.
	flow := make([]float64, n)
	for i := range nodes {
		var fi, fo float64
		for _, li := range in[i] {
			fi += links[li].Value
		}
		for _, li := range out[i] {
			fo += links[li].Value
		}
		flow[i] = max(fi, fo)
	}
	scale := math.Inf(1)
	gap := sankeyNodeGap
	for _, col := range columns {
		// Many nodes: smaller gaps rather than no room for the nodes.
		if k := float32(len(col) - 1); k > 0 {
			gap = min(gap, vp.H*0.5/k)
		}
	}
	for _, col := range columns {
		var sum float64
		for _, i := range col {
			sum += flow[i]
		}
		if room := float64(vp.H - gap*float32(len(col)-1)); sum > 0 {
			scale = min(scale, room/sum)
		}
	}
	if math.IsInf(scale, 1) {
		scale = 0
	}
	for i := range nodes {
		nodes[i].h = float32(flow[i] * scale)
		if flow[i] == 0 {
			nodes[i].h = sankeyMinNode
		}
	}

	// spread puts a column's nodes in order, a gap apart and inside vp, as near
	// to where they are as that allows.
	spread := func(col []int) {
		sort.SliceStable(col, func(a, b int) bool {
			return nodes[col[a]].y+nodes[col[a]].h/2 < nodes[col[b]].y+nodes[col[b]].h/2
		})
		y := vp.Y
		for _, i := range col {
			nodes[i].y = max(nodes[i].y, y)
			y = nodes[i].y + nodes[i].h + gap
		}
		y = vp.Y + vp.H
		for k := len(col) - 1; k >= 0; k-- {
			nodes[col[k]].y = max(vp.Y, min(nodes[col[k]].y, y-nodes[col[k]].h))
			y = nodes[col[k]].y - gap
		}
	}
	for _, col := range columns {
		var total float32
		for _, i := range col {
			total += nodes[i].h + gap
		}
		y := vp.Y + (vp.H-total+gap)/2
		for _, i := range col {
			nodes[i].y = y
			y += nodes[i].h + gap
		}
	}
	// towards moves a node to the mean of what it is linked to on one side.
	towards := func(i int, side []int, other func(SankeyLink) int) {
		var sum, weight float64
		for _, li := range side {
			o := nodes[other(links[li])]
			sum += float64(o.y+o.h/2) * links[li].Value
			weight += links[li].Value
		}
		if weight > 0 {
			nodes[i].y = float32(sum/weight) - nodes[i].h/2
		}
	}
	source := func(l SankeyLink) int { return l.Source }
	target := func(l SankeyLink) int { return l.Target }
	for range 6 {
		for c := 1; c < len(columns); c++ {
			for _, i := range columns[c] {
				towards(i, in[i], source)
			}
			spread(columns[c])
		}
		for c := len(columns) - 2; c >= 0; c-- {
			for _, i := range columns[c] {
				towards(i, out[i], target)
			}
			spread(columns[c])
		}
	}

	// Links leave and arrive in the order of their other ends, stacked down
	// the node's edge.
	bands := make([]sankeyBand, len(links))
	for i := range nodes {
		byOther := func(side []int, other func(SankeyLink) int) {
			sort.SliceStable(side, func(a, b int) bool {
				oa, ob := nodes[other(links[side[a]])], nodes[other(links[side[b]])]
				return oa.y+oa.h/2 < ob.y+ob.h/2
			})
		}
		byOther(out[i], target)
		byOther(in[i], source)
		y := nodes[i].y
		for _, li := range out[i] {
			h := float32(links[li].Value * scale)
			bands[li].x0, bands[li].y0, bands[li].h = nodes[i].x+sankeyNodeWidth, y, h
			y += h
		}
		y = nodes[i].y
		for _, li := range in[i] {
			bands[li].x1, bands[li].y1 = nodes[i].x, y
			y += float32(links[li].Value * scale)
		}
	}
	return nodes, bands
}
