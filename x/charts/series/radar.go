package series

import (
	"image/color"
	"math"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"

	"github.com/belluikit/bellui/x/charts/v2/coord"
	"github.com/belluikit/bellui/x/charts/v2/internal/polyfill"
)

// RadarIndicator defines one axis of a radar chart.
type RadarIndicator struct {
	Name string
	Max  float64 // maximum value on this axis (0 = auto)
}

// RadarSeries configures a radar/spider chart series.
type RadarSeries struct {
	SeriesName string
	Indicators []RadarIndicator // one per spoke
	Data       [][]float64      // each inner slice is one data series (len must match Indicators)

	// DataNames names the data series in the legend, which then lists them in
	// place of the RadarSeries and can hide each.
	DataNames []string

	// Visual options
	ShowArea bool    // fill the polygon area
	Opacity  float32 // area fill opacity (0-1), default 0.3
}

// SeriesType returns TypeRadar.
func (s *RadarSeries) SeriesType() Type { return TypeRadar }

// Name returns the series display name.
func (s *RadarSeries) Name() string { return s.SeriesName }

func (s *RadarSeries) sealed() {}

func init() {
	RegisterRenderer(TypeRadar, func() Renderer { return &radarRenderer{} })
}

type radarRenderer struct{}

func (r *radarRenderer) Render(ctx RenderContext) []core.CanvasObject {
	rs, ok := ctx.Series.(*RadarSeries)
	if !ok || len(rs.Indicators) == 0 || len(rs.Data) == 0 {
		return nil
	}

	vp := ctx.Viewport
	centerX := vp.X + vp.W/2
	centerY := vp.Y + vp.H/2
	maxR := vp.W / 2
	if vp.H/2 < maxR {
		maxR = vp.H / 2
	}
	maxR *= 0.8 // leave margin for labels

	nAxes := len(rs.Indicators)
	angleStep := 2 * math.Pi / float64(nAxes)

	// Compute max values per indicator
	maxVals := make([]float64, nAxes)
	for i, ind := range rs.Indicators {
		if ind.Max > 0 {
			maxVals[i] = ind.Max
		} else {
			maxVals[i] = 1
			for _, d := range rs.Data {
				if i < len(d) && d[i] > maxVals[i] {
					maxVals[i] = d[i]
				}
			}
		}
	}

	var objects []core.CanvasObject
	gridColor := color.NRGBA{R: 100, G: 100, B: 100, A: 80}
	labelColor := backgroundLabelColor(ctx, color.NRGBA{R: 180, G: 180, B: 180, A: 255})

	// Draw concentric rings (3 levels)
	for level := 1; level <= 3; level++ {
		frac := float32(level) / 3.0
		for i := 0; i < nAxes; i++ {
			a1 := float64(i)*angleStep - math.Pi/2
			a2 := float64((i+1)%nAxes)*angleStep - math.Pi/2
			x1 := centerX + float32(math.Cos(a1))*maxR*frac
			y1 := centerY + float32(math.Sin(a1))*maxR*frac
			x2 := centerX + float32(math.Cos(a2))*maxR*frac
			y2 := centerY + float32(math.Sin(a2))*maxR*frac
			ring := bellui.With(canvas.NewLine(gridColor), func(l *canvas.Line) {
				l.SetPosition1(geo.NewPos(x1, y1))
				l.SetPosition2(geo.NewPos(x2, y2))
				l.SetStrokeWidth(0.5)
			})
			objects = append(objects, ring)
		}
	}

	// Draw spokes and labels
	for i, ind := range rs.Indicators {
		angle := float64(i)*angleStep - math.Pi/2
		ex := centerX + float32(math.Cos(angle))*maxR
		ey := centerY + float32(math.Sin(angle))*maxR

		spoke := bellui.With(canvas.NewLine(gridColor), func(l *canvas.Line) {
			l.SetPosition1(geo.NewPos(centerX, centerY))
			l.SetPosition2(geo.NewPos(ex, ey))
			l.SetStrokeWidth(0.5)
		})
		objects = append(objects, spoke)

		// Label
		lx := centerX + float32(math.Cos(angle))*maxR*1.08
		ly := centerY + float32(math.Sin(angle))*maxR*1.08
		label := canvas.NewText(ind.Name, labelColor)
		label.SetTextSize(10)
		labelW := float32(len(ind.Name))*6 + 4
		if lx < centerX {
			label.SetAlignment(bellui.TextAlignTrailing)
			label.Move(geo.NewPos(lx-labelW, ly-6))
		} else {
			label.SetAlignment(bellui.TextAlignLeading)
			label.Move(geo.NewPos(lx, ly-6))
		}
		label.Resize(geo.NewSize(labelW, 12))
		objects = append(objects, label)
	}

	// Draw data polygons
	palette := DefaultPalette

	for di, data := range rs.Data {
		if len(data) < nAxes {
			continue
		}
		c := palette[di%len(palette)]

		// Compute polygon points
		pts := make([]geo.Position, nAxes)
		for i := 0; i < nAxes; i++ {
			angle := float64(i)*angleStep - math.Pi/2
			normVal := float32(data[i] / maxVals[i])
			if normVal > 1 {
				normVal = 1
			}
			px := centerX + float32(math.Cos(angle))*maxR*normVal
			py := centerY + float32(math.Sin(angle))*maxR*normVal
			pts[i] = geo.NewPos(px, py)
		}

		// Area fill
		if rs.ShowArea {
			opacity := rs.Opacity
			if opacity <= 0 {
				opacity = 0.3
			}
			cr, cg, cb, _ := c.RGBA()
			fillColor := color.NRGBA{
				R: uint8(cr >> 8), G: uint8(cg >> 8), B: uint8(cb >> 8),
				A: uint8(opacity * 255),
			}
			if fill := polyfill.Fill(pts, fillColor, coord.Rect{}); fill != nil {
				objects = append(objects, fill)
			}
		}

		// Outline
		for i := 0; i < nAxes; i++ {
			next := (i + 1) % nAxes
			line := bellui.With(canvas.NewLine(c), func(l *canvas.Line) {
				l.SetPosition1(pts[i])
				l.SetPosition2(pts[next])
				l.SetStrokeWidth(2)
			})
			objects = append(objects, line)
		}

		// Dots at vertices
		for _, pt := range pts {
			dot := canvas.NewCircle(c)
			dot.SetPosition1(geo.NewPos(pt.X-3, pt.Y-3))
			dot.SetPosition2(geo.NewPos(pt.X+3, pt.Y+3))
			objects = append(objects, dot)
		}
	}

	return objects
}
