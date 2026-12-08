package render

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/typesetting/font/opentype/tables"
)

// The transforms of COLRv1 paints, against fontTools' Paint.getTransform for
// the same tables (fontTools 4.69.1): each maps (3, 7) where fontTools does.
// Angles are in half turns, 1<<14 per half turn.
func TestCOLRTransformsMatchFontTools(t *testing.T) {
	quarter := tables.Fixed214(1 << 12) // 45°
	for _, tc := range []struct {
		name   string
		paint  tables.PaintTable
		wx, wy float64
	}{
		{"rotate 45°", tables.PaintRotate{Angle: quarter}, -2.828427, 7.071068},
		{"rotate 90° around (100, 50)", tables.PaintRotateAroundCenter{Angle: 1 << 13, CenterX: 100, CenterY: 50}, 143, -47},
		{"skew x 45°", tables.PaintSkew{XSkewAngle: quarter}, -4, 7},
		{"skew y 45°", tables.PaintSkew{YSkewAngle: quarter}, 3, 10},
		{"skew 22.5°, -22.5° around (10, 20)", tables.PaintSkewAroundCenter{XSkewAngle: 1 << 11, YSkewAngle: -(1 << 11), CenterX: 10, CenterY: 20}, 8.384776, 9.899495},
		{"scale 1.5, 0.5 around (10, 20)", tables.PaintScaleAroundCenter{ScaleX: 3 << 13, ScaleY: 1 << 13, CenterX: 10, CenterY: 20}, -0.5, 13.5},
	} {
		m, _, ok := transformOf(tc.paint)
		require.True(t, ok, tc.name)
		x, y := m.apply(3, 7)
		assert.InDelta(t, tc.wx, x, 1e-4, "%s: x", tc.name)
		assert.InDelta(t, tc.wy, y, 1e-4, "%s: y", tc.name)
	}
}

// A paint nested in a transform is drawn in the transform's space: m.then(t)
// applies t first, then m.
func TestAffineThenAppliesTheChildFirst(t *testing.T) {
	m := translation(10, 0).then(scaling(2, 2))
	x, y := m.apply(1, 1)
	assert.Equal(t, [2]float64{12, 2}, [2]float64{x, y}, "scale, then translate")

	inv, ok := m.invert()
	require.True(t, ok)
	x, y = inv.apply(12, 2)
	assert.InDelta(t, 1, x, 1e-12)
	assert.InDelta(t, 1, y, 1e-12)

	_, ok = scaling(0, 1).invert()
	assert.False(t, ok, "a flat transform has no inverse")
}

func TestColorLineExtends(t *testing.T) {
	black, white := premul{0, 0, 0, 1}, premul{1, 1, 1, 1}
	line := func(e tables.Extend) colorLine {
		return colorLine{extend: e, stops: []colorStop{{0, black}, {1, white}}}
	}
	assert.Equal(t, 0.5, line(tables.ExtendPad).at(0.5)[0])
	assert.Equal(t, black, line(tables.ExtendPad).at(-3))
	assert.Equal(t, white, line(tables.ExtendPad).at(3))
	assert.InDelta(t, 0.25, line(tables.ExtendRepeat).at(1.25)[0], 1e-12)
	assert.InDelta(t, 0.25, line(tables.ExtendRepeat).at(-0.75)[0], 1e-12)
	assert.InDelta(t, 0.75, line(tables.ExtendReflect).at(1.25)[0], 1e-12)
	assert.InDelta(t, 0.25, line(tables.ExtendReflect).at(-0.25)[0], 1e-12)
}

func TestGradientShapes(t *testing.T) {
	// Linear: p0 (0,0) to p1 (10,0), lines perpendicular to p0p2 = (0,10).
	lin := linearGradient(0, 0, 10, 0, 0, 10)
	tv, _ := lin(5, 123)
	assert.InDelta(t, 0.5, tv, 1e-12)
	// A rotated p2 tilts the colour lines: p1 projects on p2's normal.
	lin = linearGradient(0, 0, 10, 0, 10, 10)
	tv, _ = lin(5, -5)
	assert.InDelta(t, 1, tv, 1e-12, "p3 = (5, -5), the projection of p1 on the normal of p0p2")
	assert.Nil(t, linearGradient(0, 0, 0, 0, 0, 10), "p0 = p1")

	// Radial between concentric circles r0 = 0, r1 = 10: t is the radius / 10.
	rad := radialGradient(0, 0, 0, 0, 0, 10)
	tv, ok := rad(6, 8)
	require.True(t, ok)
	assert.InDelta(t, 1, tv, 1e-12)
	tv, _ = rad(3, 0)
	assert.InDelta(t, 0.3, tv, 1e-12)
	// A focal gradient (start circle outside the end one) leaves a cone
	// outside it unpainted.
	cone := radialGradient(-20, 0, 0, 0, 0, 5)
	_, ok = cone(-30, 0)
	assert.False(t, ok, "behind the focus")
	_, ok = cone(0, 0)
	assert.True(t, ok)
	// Inside the cone two circles pass through (2, 0): centre -20+20t,
	// radius 5t, at t = 22/25 and t = 22/15. The larger one is drawn last,
	// so it is the one seen.
	tv, ok = cone(2, 0)
	require.True(t, ok)
	assert.InDelta(t, 22.0/15, tv, 1e-12)

	// Sweep from 0° (table value -1) to 360° (table 1), counter-clockwise
	// in font space, where y points up.
	sw := sweepGradient(0, 0, -1, 1)
	tv, _ = sw(0, 1)
	assert.InDelta(t, 0.25, tv, 1e-12)
	tv, _ = sw(-1, 0)
	assert.InDelta(t, 0.5, tv, 1e-12)
}

// Composites against W3C Compositing and Blending Level 1 by hand.
func TestCompositePixel(t *testing.T) {
	red := premul{1, 0, 0, 1}
	halfBlue := premul{0, 0, 0.5, 0.5}
	assert.Equal(t, premul{0.5, 0, 0, 0.5}, compositePixel(tables.CompositeSrcIn, red, halfBlue), "SRC_IN: source × backdrop alpha")
	assert.Equal(t, premul{0.5, 0, 0.5, 1}, compositePixel(tables.CompositeDestOver, red, halfBlue), "DEST_OVER")
	assert.Equal(t, premul{}, compositePixel(tables.CompositeXor, red, premul{0, 1, 0, 1}), "XOR of two opaque pixels")

	// Multiply of opaque colours is the product.
	got := compositePixel(tables.CompositeMultiply, premul{0.5, 1, 0.2, 1}, premul{0.5, 0.4, 1, 1})
	for k, want := range []float64{0.25, 0.4, 0.2, 1} {
		assert.InDelta(t, want, got[k], 1e-12, "multiply channel %d", k)
	}
	// Soft light with a light source over mid grey: cb + (2cs-1)(sqrt(cb)-cb).
	got = compositePixel(tables.CompositeSoftLight, premul{1, 1, 1, 1}, premul{0.5, 0.5, 0.5, 1})
	assert.InDelta(t, math.Sqrt(0.5), got[0], 1e-12)
	// Over a transparent backdrop a blend is the source alone.
	got = compositePixel(tables.CompositeDifference, premul{0.3, 0.2, 0.1, 0.5}, premul{})
	assert.InDelta(t, 0.3, got[0], 1e-12)
	assert.InDelta(t, 0.5, got[3], 1e-12)
	// Luminosity keeps the backdrop's hue: grey source on red takes the
	// source's luminosity.
	got = compositePixel(tables.CompositeHslLuminosity, premul{0.5, 0.5, 0.5, 1}, premul{1, 0, 0, 1})
	assert.InDelta(t, 0.5, lum([3]float64{got[0], got[1], got[2]}), 1e-9)
	assert.Greater(t, got[0], got[1], "still red")
}

// A paint graph that reaches one paint twice at each level is visited
// 2^depth times, under the depth bound. The paint budget stops it: a font
// can't hang the thread drawing one glyph.
func TestCOLRPaintBudgetBoundsSharedSubgraphs(t *testing.T) {
	var paint tables.PaintTable = tables.PaintSolid{PaletteIndex: 0xFFFF, Alpha: 1 << 14}
	for range 40 { // 2^40 leaves
		paint = tables.PaintComposite{SourcePaint: paint, BackdropPaint: paint, CompositeMode: tables.CompositeSrcOver}
	}
	var pts [][2]float64
	walked := 0
	collectOutlineBounds(nil, paint, identity, &pts, 0, &walked)
	// Past the budget, each call still pending on the stack counts once as it
	// returns: at most one per level.
	assert.Greater(t, walked, colrMaxPaints)
	assert.LessOrEqual(t, walked, colrMaxPaints+2*colrMaxDepth, "the bounds walk stops at the budget")

	p := colrPainter{foreground: color.Black, bounds: image.Rect(0, 0, 2, 2), visiting: map[tables.GlyphID]bool{}}
	p.paint(paint, identity, image.NewRGBA(p.bounds))
	assert.Greater(t, p.paints, colrMaxPaints)
	assert.LessOrEqual(t, p.paints, colrMaxPaints+2*colrMaxDepth, "the paint stops at the budget")
}
