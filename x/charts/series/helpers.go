package series

import (
	"image/color"

	"github.com/belluikit/bellui/v2/geo"

	"github.com/belluikit/bellui/x/charts/v2/axis"
	"github.com/belluikit/bellui/x/charts/v2/coord"
	"github.com/belluikit/bellui/x/charts/v2/internal/barlayout"
	"github.com/belluikit/bellui/x/charts/v2/internal/contrast"
)

// ResolveColor returns override if non-nil, otherwise fallback.
func ResolveColor(override, fallback color.Color) color.Color {
	if override != nil {
		return override
	}
	return fallback
}

// ResolveFloat32 returns value if positive, otherwise defaultVal.
func ResolveFloat32(value, defaultVal float32) float32 {
	if value > 0 {
		return value
	}
	return defaultVal
}

// placement is where a series that has a value per index draws them: the
// index on the X axis and the value on the Y axis, or, lying, the other way
// round, against a category Y axis (#764, #1676). Across is along the axis the
// index is on, and along is the axis the value is on.
type placement struct {
	cs    coord.System
	lying bool
}

func placementOf(cs coord.System) placement {
	return placement{cs: cs, lying: barlayout.Horizontal(cs.XScale(), cs.YScale())}
}

// at is the pixel of value v at index i.
func (p placement) at(i int, v float64) geo.Position {
	if p.lying {
		return p.cs.DataToPixel(v, float64(i))
	}
	return p.cs.DataToPixel(float64(i), v)
}

func (p placement) across(pos geo.Position) float32 {
	if p.lying {
		return pos.Y
	}
	return pos.X
}

func (p placement) along(pos geo.Position) float32 {
	if p.lying {
		return pos.X
	}
	return pos.Y
}

func (p placement) pos(across, along float32) geo.Position {
	if p.lying {
		return geo.NewPos(along, across)
	}
	return geo.NewPos(across, along)
}

func (p placement) size(across, along float32) geo.Size {
	return geo.NewSize(p.pos(across, along).Components())
}

// flip is pts with the index across X, for the line shapes, which take them
// so, or such points back where they are drawn.
func (p placement) flip(pts []geo.Position) []geo.Position {
	if !p.lying {
		return pts
	}
	out := make([]geo.Position, len(pts))
	for i, pt := range pts {
		out[i] = geo.NewPos(pt.Y, pt.X)
	}
	return out
}

// category is the room one index of a series of n has for its bar, candle, box
// or pictorial symbols. Against a category axis it is a category's, whatever
// the series' own length (#1675).
//
// On any other X axis the plot width is shared by the series' points inside
// the plot. Unzoomed that is every point; zoomed in, fewer points share the
// width and the shapes widen with it. They used to keep their unzoomed width
// (#343).
func (p placement) category(n int) float32 {
	b := p.cs.Bounds()
	if p.lying {
		return b.H * float32(p.cs.YScale().(*axis.CategoryScale).BandWidth())
	}
	if x, ok := p.cs.XScale().(*axis.CategoryScale); ok {
		return b.W * float32(x.BandWidth())
	}
	inside := 0
	for i := 0; i < n; i++ {
		if x := p.cs.DataToPixel(float64(i), 0).X; x >= b.X-0.5 && x <= b.X+b.W+0.5 {
			inside++
		}
	}
	if inside == 0 {
		inside = n
	}
	return b.W / float32(inside)
}

// backgroundLabelColor is the colour of a label drawn on the plot background:
// ctx.TextColor, or fallback when the renderer runs without a chart to set it.
func backgroundLabelColor(ctx RenderContext, fallback color.Color) color.Color {
	if ctx.TextColor != nil {
		return ctx.TextColor
	}
	return fallback
}

// labelColorOn returns black or white, whichever contrasts more with fill,
// for a label drawn on a coloured shape: a white label on an amber or teal
// tile was faint (#343).
func labelColorOn(fill color.Color) color.Color { return contrast.On(fill) }
