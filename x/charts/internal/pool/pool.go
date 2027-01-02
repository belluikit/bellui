// Package pool provides canvas object pooling to reduce GC pressure
// when rendering charts with many data points.
package pool

import (
	"image/color"
	"sync"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/theme"
)

// ObjectPool manages reusable canvas objects. A nil pool has none, and makes a new
// object each time.
type ObjectPool struct {
	chart     core.CanvasObject // what the objects are drawn in, or nil
	lines     []*canvas.Line
	rects     []*canvas.Rectangle
	circles   []*canvas.Circle
	polygons  []*canvas.Polygon
	texts     []*canvas.Text
	mu        sync.Mutex
	lineIdx   int
	rectIdx   int
	circleIdx int
	polyIdx   int
	textIdx   int
}

// New creates an ObjectPool.
func New() *ObjectPool {
	return &ObjectPool{}
}

// NewFor makes the pool of chart, whose font its texts are measured in.
func NewFor(chart core.CanvasObject) *ObjectPool {
	return &ObjectPool{chart: chart}
}

// TextWidth returns the width of a plain text as the chart draws it.
func (p *ObjectPool) TextWidth(text string, size float32) float32 {
	var chart core.CanvasObject
	if p != nil {
		chart = p.chart
	}
	return theme.MeasureTextForWidget(text, size, bellui.TextStyle{}, chart).Width
}

// Reset returns all objects to the pool for reuse. Call at the start of each render cycle.
func (p *ObjectPool) Reset() {
	p.mu.Lock()
	p.lineIdx = 0
	p.rectIdx = 0
	p.circleIdx = 0
	p.polyIdx = 0
	p.textIdx = 0
	p.mu.Unlock()
}

// Line returns a reusable Line object.
func (p *ObjectPool) Line(p1, p2 geo.Position, c color.Color, width float32) *canvas.Line {
	if p == nil {
		return New().Line(p1, p2, c, width)
	}
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.lineIdx < len(p.lines) {
		l := p.lines[p.lineIdx]
		p.lineIdx++
		l.SetPosition1(p1)
		l.SetPosition2(p2)
		l.SetStrokeColor(c)
		l.SetStrokeWidth(width)
		l.Show()
		return l
	}

	l := canvas.NewLine(c)
	l.SetPosition1(p1)
	l.SetPosition2(p2)
	l.SetStrokeWidth(width)
	p.lines = append(p.lines, l)
	p.lineIdx++
	return l
}

// Rect returns a reusable Rectangle object.
func (p *ObjectPool) Rect(pos geo.Position, size geo.Size, fill color.Color) *canvas.Rectangle {
	if p == nil {
		return New().Rect(pos, size, fill)
	}
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.rectIdx < len(p.rects) {
		r := p.rects[p.rectIdx]
		p.rectIdx++
		r.SetFillColor(fill)
		r.SetStrokeColor(nil)
		r.SetStrokeWidth(0)
		r.SetCornerRadius(0)
		r.Move(pos)
		r.Resize(size)
		r.Show()
		return r
	}

	r := canvas.NewRectangle(fill)
	r.Move(pos)
	r.Resize(size)
	p.rects = append(p.rects, r)
	p.rectIdx++
	return r
}

// Circle returns a reusable Circle object.
func (p *ObjectPool) Circle(center geo.Position, radius float32, fill color.Color) *canvas.Circle {
	if p == nil {
		return New().Circle(center, radius, fill)
	}
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.circleIdx < len(p.circles) {
		c := p.circles[p.circleIdx]
		p.circleIdx++
		c.SetFillColor(fill)
		c.SetStrokeColor(nil)
		c.SetStrokeWidth(0)
		c.SetPosition1(geo.NewPos(center.X-radius, center.Y-radius))
		c.SetPosition2(geo.NewPos(center.X+radius, center.Y+radius))
		c.Show()
		return c
	}

	c := canvas.NewCircle(fill)
	c.SetPosition1(geo.NewPos(center.X-radius, center.Y-radius))
	c.SetPosition2(geo.NewPos(center.X+radius, center.Y+radius))
	p.circles = append(p.circles, c)
	p.circleIdx++
	return c
}

// Polygon returns a reusable regular Polygon object with the given number of
// sides, filling the square box of the given size centred on center. Its
// first vertex points up.
func (p *ObjectPool) Polygon(center geo.Position, size float32, sides uint, fill color.Color) *canvas.Polygon {
	if p == nil {
		return New().Polygon(center, size, sides, fill)
	}
	p.mu.Lock()
	defer p.mu.Unlock()

	var poly *canvas.Polygon
	if p.polyIdx < len(p.polygons) {
		poly = p.polygons[p.polyIdx]
		poly.SetStrokeColor(nil)
		poly.SetStrokeWidth(0)
		poly.SetCornerRadius(0)
		poly.SetAngle(0)
		poly.Show()
	} else {
		poly = &canvas.Polygon{}
		p.polygons = append(p.polygons, poly)
	}
	p.polyIdx++
	poly.SetFillColor(fill)
	poly.SetSides(sides)
	poly.Move(geo.NewPos(center.X-size/2, center.Y-size/2))
	poly.Resize(geo.NewSize(size, size))
	return poly
}

// Text returns a reusable Text object.
func (p *ObjectPool) Text(text string, c color.Color, size float32) *canvas.Text {
	if p == nil {
		return New().Text(text, c, size)
	}
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.textIdx < len(p.texts) {
		t := p.texts[p.textIdx]
		p.textIdx++
		t.SetText(text)
		t.SetColor(c)
		t.SetTextSize(size)
		t.Show()
		// A reused text starts as a new one does: what its last use set
		// (bold, an alignment, a direction the chart pinned it to right to
		// left, #1758) does not carry over to a use that does not set it.
		t.SetAlignment(bellui.TextAlignLeading)
		t.SetTextStyle(bellui.TextStyle{})
		t.Move(geo.Position{})
		t.Resize(geo.Size{})
		return t
	}

	t := canvas.NewText(text, c)
	t.SetTextSize(size)
	p.texts = append(p.texts, t)
	p.textIdx++
	return t
}

// Stats returns the current pool utilization.
func (p *ObjectPool) Stats() (lines, rects, circles, polygons, texts int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.lines), len(p.rects), len(p.circles), len(p.polygons), len(p.texts)
}
