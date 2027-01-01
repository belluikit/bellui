package editor

import (
	"image/color"
	"math"
	"slices"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
)

// SpanKind selects how a [DecoratedSpan] is rendered.
type SpanKind int

const (
	// SpanUnderline draws an underline beneath the span (see UnderlineStyle for
	// solid links vs. wavy/dotted diagnostics).
	SpanUnderline SpanKind = iota
	// SpanBackground fills the span's cells with a (usually translucent) wash.
	SpanBackground
	// SpanBox strokes a rectangle around the span without filling it.
	SpanBox
	// SpanStrikeThrough draws a line through the middle of the span.
	SpanStrikeThrough
)

// DecoratedSpan is a single character-range decoration: a range plus a render
// style. It is the unit returned by a [SpanDecorator] and the building block on
// which diagnostics squiggles (Phase 3) and redaction overlays (Phase 4) sit.
type DecoratedSpan struct {
	// Range is the character range to decorate.
	Range TextRange
	// Kind selects the shape (underline, background, box, strike-through).
	Kind SpanKind
	// Color is the decoration color. A nil color falls back to a diagnostic red.
	Color color.Color
	// UnderlineStyle selects solid vs. wavy/dotted for SpanUnderline. Ignored
	// for other kinds.
	UnderlineStyle UnderlineStyle
	// Opaque, when true with SpanBackground, paints a fully opaque rectangle
	// that covers the text (redaction) instead of a translucent wash.
	Opaque bool
}

// SpanDecorator supplies character-range decorations for the editor overlay.
//
// Spans() is called on every text change and scroll, so implementations should
// be cheap to recompute (return a precomputed slice, or derive it quickly).
type SpanDecorator interface {
	// Spans returns the ranges this decorator wants to draw, each with a render
	// style. Return nil for nothing to draw.
	Spans() []DecoratedSpan
}

// StaticSpanDecorator renders a fixed set of spans supplied by the host. It is
// the building block diagnostics (Phase 3) and redaction (Phase 4) layer on.
type StaticSpanDecorator struct {
	decoratorOwner
	spans []DecoratedSpan
}

// NewStaticSpanDecorator creates a decorator that draws spans.
func NewStaticSpanDecorator(spans []DecoratedSpan) *StaticSpanDecorator {
	return &StaticSpanDecorator{spans: slices.Clone(spans)}
}

// Spans implements [SpanDecorator]. It returns the spans of
// [StaticSpanDecorator.SetSpans].
func (d *StaticSpanDecorator) Spans() []DecoratedSpan { return slices.Clone(d.spans) }

// SetSpans sets the spans to draw.
func (d *StaticSpanDecorator) SetSpans(spans []DecoratedSpan) {
	d.spans = slices.Clone(spans)
	d.redraw()
}

// SearchMatchSpanDecorator highlights search matches as character-range
// backgrounds — the span-level upgrade of the row-level
// [SearchHighlightDecorator]. The active match (the one the find bar has
// navigated to) is drawn in a stronger color so it stands out from the rest.
type SearchMatchSpanDecorator struct {
	decoratorOwner
	matches     []TextRange
	active      int         // in matches; any other number for none
	color       color.Color // nil = the default
	activeColor color.Color // nil = the default
}

// NewSearchMatchSpanDecorator creates a decorator that highlights matches, the first
// one as the active one.
func NewSearchMatchSpanDecorator(matches []TextRange) *SearchMatchSpanDecorator {
	return &SearchMatchSpanDecorator{matches: slices.Clone(matches)}
}

// Matches returns the highlighted ranges.
func (d *SearchMatchSpanDecorator) Matches() []TextRange { return slices.Clone(d.matches) }

// SetMatches sets the highlighted ranges.
func (d *SearchMatchSpanDecorator) SetMatches(matches []TextRange) {
	if slices.Equal(d.matches, matches) {
		return
	}
	d.matches = slices.Clone(matches)
	d.redraw()
}

// Active returns the index of the active match.
func (d *SearchMatchSpanDecorator) Active() int { return d.active }

// SetActive sets the index of the active match, which has a color of its own. With
// an index that no match has, such as -1, none is active.
func (d *SearchMatchSpanDecorator) SetActive(index int) {
	if d.active == index {
		return
	}
	d.active = index
	d.redraw()
}

// Color returns the color behind the matches that are not active, or nil for the default, a translucent
// orange.
func (d *SearchMatchSpanDecorator) Color() color.Color { return d.color }

// SetColor sets the color behind the matches that are not active. With nil it is a translucent orange.
func (d *SearchMatchSpanDecorator) SetColor(c color.Color) {
	if same(d.color, c) {
		return
	}
	d.color = c
	d.redraw()
}

// ActiveColor returns the color behind the active match, or nil for the default, a
// stronger orange.
func (d *SearchMatchSpanDecorator) ActiveColor() color.Color { return d.activeColor }

// SetActiveColor sets the color behind the active match. With nil it is a stronger
// orange.
func (d *SearchMatchSpanDecorator) SetActiveColor(c color.Color) {
	if same(d.activeColor, c) {
		return
	}
	d.activeColor = c
	d.redraw()
}

// Spans implements [SpanDecorator].
func (d *SearchMatchSpanDecorator) Spans() []DecoratedSpan {
	c := d.color
	if c == nil {
		c = color.NRGBA{R: 255, G: 180, B: 50, A: 70}
	}
	ac := d.activeColor
	if ac == nil {
		ac = color.NRGBA{R: 255, G: 150, B: 0, A: 140}
	}
	spans := make([]DecoratedSpan, 0, len(d.matches))
	for i, m := range d.matches {
		col := c
		if i == d.active {
			col = ac
		}
		spans = append(spans, DecoratedSpan{Range: m, Kind: SpanBackground, Color: col})
	}
	return spans
}

// defaultSpanColor is used when a DecoratedSpan leaves Color nil.
var defaultSpanColor = color.NRGBA{R: 220, G: 50, B: 50, A: 255}

// spanObjects renders a single DecoratedSpan over one of its per-row
// rectangles (already in viewport coordinates), on a canvas of the given scale.
func spanObjects(span DecoratedSpan, rect geo.Rectangle, scale float32) []core.CanvasObject {
	col := span.Color
	if col == nil {
		col = defaultSpanColor
	}

	switch span.Kind {
	case SpanBackground:
		if span.Opaque {
			col = toOpaque(col)
			rect = covering(rect, scale)
		}
		r := canvas.NewRectangle(col)
		r.Move(rect.Pos)
		r.Resize(rect.Size)
		return []core.CanvasObject{r}

	case SpanBox:
		r := canvas.NewRectangle(color.Transparent)
		r.SetStrokeColor(col)
		r.SetStrokeWidth(1)
		r.Move(rect.Pos)
		r.Resize(rect.Size)
		return []core.CanvasObject{r}

	case SpanStrikeThrough:
		y := rect.Pos.Y + rect.Size.Height/2
		ln := canvas.NewLine(col)
		ln.SetStrokeWidth(max(float32(1), rect.Size.Height/14))
		ln.SetPosition1(geo.NewPos(rect.Pos.X, y))
		ln.SetPosition2(geo.NewPos(rect.Pos.X+rect.Size.Width, y))
		return []core.CanvasObject{ln}

	default: // SpanUnderline
		return underlineObjects(rect.Pos.X, rect.Pos.X+rect.Size.Width,
			rect.Pos.Y+rect.Size.Height, rect.Size.Height, span.UnderlineStyle, col)
	}
}

// covering grows a box that hides text on every side, so that nothing of a letter
// shows beside it (#2276). The GPU painters put the box and the letters on whole
// pixels separately. The box loses up to half a pixel by that, and a letter with its
// smoothed edge can reach almost two at its side, and one above and below. The rest
// is for a wide letter, which goes a little past its cell. More would hide the bottom
// of the letters in the line above.
func covering(rect geo.Rectangle, scale float32) geo.Rectangle {
	x, y := 2.5/scale+rect.Size.Height/40, 1.5/scale
	return geo.NewRectangle(rect.Pos.X-x, rect.Pos.Y-y, rect.Size.Width+2*x, rect.Size.Height+2*y)
}

// underlineObjects builds the canvas objects for an underline spanning
// [x0, x1] just below bottomY, sized relative to rowHeight. Wavy underlines are
// a polyline approximating a sine wave; intended for short ranges.
func underlineObjects(x0, x1, bottomY, rowHeight float32, style UnderlineStyle, col color.Color) []core.CanvasObject {
	if x1 <= x0 {
		return nil
	}
	thickness := max(float32(1), rowHeight/14)

	switch style {
	case UnderlineWavy:
		amp := max(float32(1), thickness)
		wavelen := max(float32(4), thickness*4)
		center := bottomY - thickness - amp
		step := wavelen / 6

		var objs []core.CanvasObject
		prev := geo.NewPos(x0, center)
		for x := x0 + step; ; x += step {
			if x > x1 {
				x = x1
			}
			y := center + amp*float32(math.Sin(float64(2*math.Pi*(x-x0)/wavelen)))
			cur := geo.NewPos(x, y)
			seg := canvas.NewLine(col)
			seg.SetStrokeWidth(thickness)
			seg.SetPosition1(prev)
			seg.SetPosition2(cur)
			objs = append(objs, seg)
			prev = cur
			if x >= x1 {
				break
			}
		}
		return objs

	case UnderlineDotted:
		y := bottomY - thickness
		step := thickness * 2
		var objs []core.CanvasObject
		for x := x0; x < x1; x += step {
			w := thickness
			if x+w > x1 {
				w = x1 - x
			}
			dot := canvas.NewRectangle(col)
			dot.Move(geo.NewPos(x, y))
			dot.Resize(geo.NewSize(w, thickness))
			objs = append(objs, dot)
		}
		return objs

	default: // UnderlineSolid
		y := bottomY - thickness
		ln := canvas.NewLine(col)
		ln.SetStrokeWidth(thickness)
		ln.SetPosition1(geo.NewPos(x0, y))
		ln.SetPosition2(geo.NewPos(x1, y))
		return []core.CanvasObject{ln}
	}
}

// toOpaque returns col with its alpha forced to fully opaque, for redaction
// fills.
func toOpaque(col color.Color) color.Color {
	r, g, b, _ := col.RGBA()
	return color.NRGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: 255}
}
