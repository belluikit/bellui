package canvas

import (
	"image"
	"image/color"
	"math"
	"slices"
	"sort"

	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/own"
)

// GradientStop defines a color at a specific position in a multi-stop gradient.
type GradientStop struct {
	Color    color.Color
	Position float64 // 0.0–1.0
}

// LinearGradient defines a Gradient travelling straight at a given angle.
// The supported angles are multiples of 45 degrees: 0/180 (vertical), 90/270 (horizontal)
// and 45/135/225/315 (diagonal); negative equivalents are accepted. Any other
// value is drawn as vertical (0).
type LinearGradient struct {
	baseObject

	startColor color.Color
	endColor   color.Color
	angle      float64
	stops      []GradientStop
}

// Generate calculates an image of the gradient with the specified width and height.
func (g *LinearGradient) Generate(iw, ih int) image.Image {
	w, h := float64(iw), float64(ih)
	var generator func(x, y float64) float64
	switch g.angle {
	case 90, -270: // horizontal flipped
		generator = func(x, _ float64) float64 {
			return (w - x) / w
		}
	case 270, -90: // horizontal
		generator = func(x, _ float64) float64 {
			return x / w
		}
	case 45, -315: // diagonal negative flipped
		generator = func(x, y float64) float64 {
			return math.Abs((w - x + y) / (w + h)) // ((w+h)-(x+h-y)) / (w+h)
		}
	case 225, -135: // diagonal negative
		generator = func(x, y float64) float64 {
			return math.Abs((x + h - y) / (w + h))
		}
	case 135, -225: // diagonal positive flipped
		generator = func(x, y float64) float64 {
			return math.Abs((w + h - (x + y)) / (w + h))
		}
	case 315, -45: // diagonal positive
		generator = func(x, y float64) float64 {
			return math.Abs((x + y) / (w + h))
		}
	case 180, -180: // vertical flipped
		generator = func(_, y float64) float64 {
			return (h - y) / h
		}
	default: // vertical
		generator = func(_, y float64) float64 {
			return y / h
		}
	}
	if len(g.stops) > 0 {
		return computeGradientMultiStop(generator, iw, ih, g.stops)
	}
	return computeGradient(generator, iw, ih, g.startColor, g.endColor)
}

// Hide will set this gradient to not be visible
func (g *LinearGradient) Hide() {
	g.baseObject.Hide()

	repaint(g)
}

// Move the gradient to a new position, relative to its parent / canvas
func (g *LinearGradient) Move(pos geo.Position) {
	if g.Position() == pos {
		return
	}

	g.baseObject.Move(pos)

	repaint(g)
}

// Resize resizes the gradient to a new size.
func (g *LinearGradient) Resize(size geo.Size) {
	if size == g.Size() {
		return
	}
	g.baseObject.Resize(size)

	// refresh needed to invalidate cached textures
	g.Refresh()
}

// Refresh causes this gradient to be redrawn with its configured state.
func (g *LinearGradient) Refresh() {
	Refresh(g)
}

// RadialGradient defines a Gradient travelling radially from a center point outward.
type RadialGradient struct {
	baseObject

	startColor    color.Color
	endColor      color.Color
	centerOffsetX float64
	centerOffsetY float64
	stops         []GradientStop
}

// Generate calculates an image of the gradient with the specified width and height.
func (g *RadialGradient) Generate(iw, ih int) image.Image {
	w, h := float64(iw), float64(ih)
	// define center plus offset
	centerX := w/2 + w*g.centerOffsetX
	centerY := h/2 + h*g.centerOffsetY

	// handle negative offsets
	var a, b float64
	if g.centerOffsetX < 0 {
		a = w - centerX
	} else {
		a = centerX
	}
	if g.centerOffsetY < 0 {
		b = h - centerY
	} else {
		b = centerY
	}

	generator := func(x, y float64) float64 {
		// calculate distance from center for gradient multiplier
		dx, dy := centerX-x, centerY-y
		da := math.Sqrt(dx*dx + dy*dy*a*a/b/b)
		if da > a {
			return 1
		}
		return da / a
	}
	if len(g.stops) > 0 {
		return computeGradientMultiStop(generator, iw, ih, g.stops)
	}
	return computeGradient(generator, iw, ih, g.startColor, g.endColor)
}

// Hide will set this gradient to not be visible
func (g *RadialGradient) Hide() {
	g.baseObject.Hide()

	repaint(g)
}

// Move the gradient to a new position, relative to its parent / canvas
func (g *RadialGradient) Move(pos geo.Position) {
	g.baseObject.Move(pos)

	repaint(g)
}

// Resize resizes the gradient to a new size.
func (g *RadialGradient) Resize(size geo.Size) {
	if size == g.Size() {
		return
	}
	g.baseObject.Resize(size)

	// refresh needed to invalidate cached textures
	g.Refresh()
}

// Refresh causes this gradient to be redrawn with its configured state.
func (g *RadialGradient) Refresh() {
	Refresh(g)
}

func calculatePixel(d float64, startColor, endColor color.Color) color.Color {
	// fetch RGBA values
	aR, aG, aB, aA := startColor.RGBA()
	bR, bG, bB, bA := endColor.RGBA()

	// Get difference
	dR := float64(bR) - float64(aR)
	dG := float64(bG) - float64(aG)
	dB := float64(bB) - float64(aB)
	dA := float64(bA) - float64(aA)

	// Apply gradations
	pixel := &color.RGBA64{
		R: uint16(float64(aR) + d*dR),
		B: uint16(float64(aB) + d*dB),
		G: uint16(float64(aG) + d*dG),
		A: uint16(float64(aA) + d*dA),
	}

	return pixel
}

func computeGradientMultiStop(generator func(x, y float64) float64, w, h int, stops []GradientStop) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	if len(stops) == 0 {
		return img
	}

	// Clamp positions to [0,1] and sort by position.
	sorted := make([]GradientStop, len(stops))
	copy(sorted, stops)
	for i := range sorted {
		if sorted[i].Position < 0 {
			sorted[i].Position = 0
		} else if sorted[i].Position > 1 {
			sorted[i].Position = 1
		}
	}
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Position < sorted[j].Position
	})
	stops = sorted

	if len(stops) == 1 {
		for x := 0; x < w; x++ {
			for y := 0; y < h; y++ {
				img.Set(x, y, stops[0].Color)
			}
		}
		return img
	}

	for x := 0; x < w; x++ {
		for y := 0; y < h; y++ {
			d := generator(float64(x)+0.5, float64(y)+0.5)
			if d <= stops[0].Position {
				img.Set(x, y, stops[0].Color)
				continue
			}
			if d >= stops[len(stops)-1].Position {
				img.Set(x, y, stops[len(stops)-1].Color)
				continue
			}
			// Find the two stops that bracket d.
			for i := 1; i < len(stops); i++ {
				if d <= stops[i].Position {
					segLen := stops[i].Position - stops[i-1].Position
					if segLen <= 0 {
						img.Set(x, y, stops[i].Color)
					} else {
						t := (d - stops[i-1].Position) / segLen
						img.Set(x, y, calculatePixel(t, stops[i-1].Color, stops[i].Color))
					}
					break
				}
			}
		}
	}
	return img
}

func computeGradient(generator func(x, y float64) float64, w, h int, startColor, endColor color.Color) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))

	if startColor == nil && endColor == nil {
		return img
	} else if startColor == nil {
		startColor = color.Transparent
	} else if endColor == nil {
		endColor = color.Transparent
	}

	for x := 0; x < w; x++ {
		for y := 0; y < h; y++ {
			distance := generator(float64(x)+0.5, float64(y)+0.5)
			img.Set(x, y, calculatePixel(distance, startColor, endColor))
		}
	}
	return img
}

// NewHorizontalGradient creates a new horizontally travelling linear gradient.
// The start color will be at the left of the gradient and the end color will be at the right.
func NewHorizontalGradient(start, end color.Color) *LinearGradient {
	g := &LinearGradient{startColor: start, endColor: end}
	g.angle = 270
	return g
}

// NewLinearGradient creates a linear gradient at the specified angle.
// The angle parameter is the degree angle along which the gradient is calculated.
// A NewHorizontalGradient uses 270 degrees and NewVerticalGradient is 0 degrees.
func NewLinearGradient(start, end color.Color, angle float64) *LinearGradient {
	g := &LinearGradient{startColor: start, endColor: end}
	g.angle = angle
	return g
}

// NewRadialGradient creates a new radial gradient.
func NewRadialGradient(start, end color.Color) *RadialGradient {
	return &RadialGradient{startColor: start, endColor: end}
}

// NewVerticalGradient creates a new vertically travelling linear gradient.
// The start color will be at the top of the gradient and the end color will be at the bottom.
func NewVerticalGradient(start color.Color, end color.Color) *LinearGradient {
	return &LinearGradient{startColor: start, endColor: end}
}

// StartColor is the colour the gradient starts with.
//
// Since: 2.0
func (g *LinearGradient) StartColor() color.Color {
	own.Check()
	return g.startColor
}

// SetStartColor changes [LinearGradient.StartColor] and draws the shape again.
//
// Since: 2.0
func (g *LinearGradient) SetStartColor(startColor color.Color) {
	own.Check()
	was := g.startColor
	g.startColor = startColor
	if !sameColor(was, startColor) {
		changed(&g.node, g)
	}
}

// EndColor is the colour the gradient ends with.
//
// Since: 2.0
func (g *LinearGradient) EndColor() color.Color {
	own.Check()
	return g.endColor
}

// SetEndColor changes [LinearGradient.EndColor] and draws the shape again.
//
// Since: 2.0
func (g *LinearGradient) SetEndColor(endColor color.Color) {
	own.Check()
	was := g.endColor
	g.endColor = endColor
	if !sameColor(was, endColor) {
		changed(&g.node, g)
	}
}

// Angle is the direction of the gradient, in degrees. It is a multiple of 45: 0
// goes down, 270 to the right, and any other value is drawn as 0.
//
// Since: 2.0
func (g *LinearGradient) Angle() float64 {
	own.Check()
	return g.angle
}

// SetAngle changes [LinearGradient.Angle] and draws the shape again.
//
// Since: 2.0
func (g *LinearGradient) SetAngle(angle float64) {
	own.Check()
	if g.angle == angle {
		return
	}
	g.angle = angle
	changed(&g.node, g)
}

// Stops is the colours the gradient goes through, for more than two. It is a
// copy. They are used in place of [LinearGradient.StartColor] and
// [LinearGradient.EndColor] when there are any.
//
// Since: 2.0
func (g *LinearGradient) Stops() []GradientStop {
	own.Check()
	return slices.Clone(g.stops)
}

// SetStops changes [LinearGradient.Stops] and draws the shape again.
//
// Since: 2.0
func (g *LinearGradient) SetStops(stops []GradientStop) {
	own.Check()
	if slices.EqualFunc(g.stops, stops, sameStop) {
		return
	}
	g.stops = slices.Clone(stops)
	changed(&g.node, g)
}

// StartColor is the colour in the centre.
//
// Since: 2.0
func (g *RadialGradient) StartColor() color.Color {
	own.Check()
	return g.startColor
}

// SetStartColor changes [RadialGradient.StartColor] and draws the shape again.
//
// Since: 2.0
func (g *RadialGradient) SetStartColor(startColor color.Color) {
	own.Check()
	was := g.startColor
	g.startColor = startColor
	if !sameColor(was, startColor) {
		changed(&g.node, g)
	}
}

// EndColor is the colour at the edge.
//
// Since: 2.0
func (g *RadialGradient) EndColor() color.Color {
	own.Check()
	return g.endColor
}

// SetEndColor changes [RadialGradient.EndColor] and draws the shape again.
//
// Since: 2.0
func (g *RadialGradient) SetEndColor(endColor color.Color) {
	own.Check()
	was := g.endColor
	g.endColor = endColor
	if !sameColor(was, endColor) {
		changed(&g.node, g)
	}
}

// CenterOffsetX is how far the centre is moved to the right, as a part of the
// width. 0.5 moves it by half of the width.
//
// Since: 2.0
func (g *RadialGradient) CenterOffsetX() float64 {
	own.Check()
	return g.centerOffsetX
}

// SetCenterOffsetX changes [RadialGradient.CenterOffsetX] and draws the shape
// again.
//
// Since: 2.0
func (g *RadialGradient) SetCenterOffsetX(offset float64) {
	own.Check()
	if g.centerOffsetX == offset {
		return
	}
	g.centerOffsetX = offset
	changed(&g.node, g)
}

// CenterOffsetY is how far the centre is moved down, as a part of the height. 0.5
// moves it by half of the height.
//
// Since: 2.0
func (g *RadialGradient) CenterOffsetY() float64 {
	own.Check()
	return g.centerOffsetY
}

// SetCenterOffsetY changes [RadialGradient.CenterOffsetY] and draws the shape
// again.
//
// Since: 2.0
func (g *RadialGradient) SetCenterOffsetY(offset float64) {
	own.Check()
	if g.centerOffsetY == offset {
		return
	}
	g.centerOffsetY = offset
	changed(&g.node, g)
}

// Stops is the colours the gradient goes through, for more than two. It is a
// copy. They are used in place of [RadialGradient.StartColor] and
// [RadialGradient.EndColor] when there are any.
//
// Since: 2.0
func (g *RadialGradient) Stops() []GradientStop {
	own.Check()
	return slices.Clone(g.stops)
}

// SetStops changes [RadialGradient.Stops] and draws the shape again.
//
// Since: 2.0
func (g *RadialGradient) SetStops(stops []GradientStop) {
	own.Check()
	if slices.EqualFunc(g.stops, stops, sameStop) {
		return
	}
	g.stops = slices.Clone(stops)
	changed(&g.node, g)
}

func sameStop(a, b GradientStop) bool {
	return a.Position == b.Position && sameColor(a.Color, b.Color)
}
