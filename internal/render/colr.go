package render

import (
	"image"
	"image/color"
	"image/draw"
	"math"

	"github.com/belluikit/typesetting/font"
	"github.com/belluikit/typesetting/font/opentype"
	"github.com/belluikit/typesetting/font/opentype/tables"
	"github.com/belluikit/typesetting/shaping"
	"golang.org/x/image/vector"
)

// COLR colour glyphs (#1803): version 0 (layers of solid colours) and
// version 1 (a paint graph of gradients, transforms and composites: Noto
// Color Emoji's COLRv1 build, Windows 11's Segoe UI Emoji). typesetting gives
// both as paint tables; this file draws them.
//
// Variable fonts are drawn at their default instance: the deltas of the Var
// paints are not applied.

// colrMaxDepth bounds the nesting of paints, so a font whose PaintColrGlyph
// tables reference each other draws nothing rather than recursing forever.
const colrMaxDepth = 64

// colrMaxPaints bounds the paints visited for one glyph. The depth bound
// alone does not bound the work: a graph that reaches one paint twice at
// each level, through a composite or a layer list, is visited 2^depth times.
// The paint stops drawing there, the glyph left part drawn. The most any
// glyph of Noto Color Emoji's COLRv1 build needs is 3383, and of Windows 11's
// Segoe UI Emoji 1566 (measured 2026-12-07).
const colrMaxPaints = 1 << 14

// affine maps (x, y) to (xx*x + xy*y + dx, yx*x + yy*y + dy), the layout of
// the COLR Affine2x3 table.
type affine struct{ xx, yx, xy, yy, dx, dy float64 }

var identity = affine{xx: 1, yy: 1}

// then returns the transform applying t first, then m.
func (m affine) then(t affine) affine {
	return affine{
		xx: m.xx*t.xx + m.xy*t.yx,
		yx: m.yx*t.xx + m.yy*t.yx,
		xy: m.xx*t.xy + m.xy*t.yy,
		yy: m.yx*t.xy + m.yy*t.yy,
		dx: m.xx*t.dx + m.xy*t.dy + m.dx,
		dy: m.yx*t.dx + m.yy*t.dy + m.dy,
	}
}

func (m affine) apply(x, y float64) (float64, float64) {
	return m.xx*x + m.xy*y + m.dx, m.yx*x + m.yy*y + m.dy
}

// invert returns the inverse of m, and false if m is singular.
func (m affine) invert() (affine, bool) {
	det := m.xx*m.yy - m.xy*m.yx
	if det == 0 || math.IsNaN(det) || math.IsInf(det, 0) {
		return affine{}, false
	}
	return affine{
		xx: m.yy / det,
		yx: -m.yx / det,
		xy: -m.xy / det,
		yy: m.xx / det,
		dx: (m.xy*m.dy - m.yy*m.dx) / det,
		dy: (m.yx*m.dx - m.xx*m.dy) / det,
	}, true
}

func translation(dx, dy float64) affine { return affine{xx: 1, yy: 1, dx: dx, dy: dy} }

func scaling(sx, sy float64) affine { return affine{xx: sx, yy: sy} }

// aroundCenter returns t applied around (cx, cy) rather than the origin.
func aroundCenter(t affine, cx, cy float64) affine {
	return translation(cx, cy).then(t).then(translation(-cx, -cy))
}

// rotation returns a counter-clockwise rotation by angle, in half turns: the
// unit of the COLR tables (1.0 is 180°).
func rotation(angle float64) affine {
	s, c := math.Sincos(angle * math.Pi)
	return affine{xx: c, yx: s, xy: -s, yy: c}
}

// skewing returns the skew of the COLR PaintSkew table, angles in half turns.
func skewing(xAngle, yAngle float64) affine {
	return affine{xx: 1, yx: math.Tan(yAngle * math.Pi), xy: -math.Tan(xAngle * math.Pi), yy: 1}
}

func f214(v tables.Fixed214) float64 { return float64(v) / (1 << 14) }

// transformOf returns the transform a transform paint applies to its child,
// and the child, or false if paint is not a transform.
func transformOf(paint tables.PaintTable) (affine, tables.PaintTable, bool) {
	switch p := paint.(type) {
	case tables.PaintTransform:
		t := p.Transform
		return affine{float64(t.Xx), float64(t.Yx), float64(t.Xy), float64(t.Yy), float64(t.Dx), float64(t.Dy)}, p.Paint, true
	case tables.PaintVarTransform:
		t := p.Transform
		return affine{float64(t.Xx), float64(t.Yx), float64(t.Xy), float64(t.Yy), float64(t.Dx), float64(t.Dy)}, p.Paint, true
	case tables.PaintTranslate:
		return translation(float64(p.Dx), float64(p.Dy)), p.Paint, true
	case tables.PaintVarTranslate:
		return translation(float64(p.Dx), float64(p.Dy)), p.Paint, true
	case tables.PaintScale:
		return scaling(f214(p.ScaleX), f214(p.ScaleY)), p.Paint, true
	case tables.PaintVarScale:
		return scaling(f214(p.ScaleX), f214(p.ScaleY)), p.Paint, true
	case tables.PaintScaleAroundCenter:
		return aroundCenter(scaling(f214(p.ScaleX), f214(p.ScaleY)), float64(p.CenterX), float64(p.CenterY)), p.Paint, true
	case tables.PaintVarScaleAroundCenter:
		return aroundCenter(scaling(f214(p.ScaleX), f214(p.ScaleY)), float64(p.CenterX), float64(p.CenterY)), p.Paint, true
	case tables.PaintScaleUniform:
		return scaling(f214(p.Scale), f214(p.Scale)), p.Paint, true
	case tables.PaintVarScaleUniform:
		return scaling(f214(p.Scale), f214(p.Scale)), p.Paint, true
	case tables.PaintScaleUniformAroundCenter:
		return aroundCenter(scaling(f214(p.Scale), f214(p.Scale)), float64(p.CenterX), float64(p.CenterY)), p.Paint, true
	case tables.PaintVarScaleUniformAroundCenter:
		return aroundCenter(scaling(f214(p.Scale), f214(p.Scale)), float64(p.CenterX), float64(p.CenterY)), p.Paint, true
	case tables.PaintRotate:
		return rotation(f214(p.Angle)), p.Paint, true
	case tables.PaintVarRotate:
		return rotation(f214(p.Angle)), p.Paint, true
	case tables.PaintRotateAroundCenter:
		return aroundCenter(rotation(f214(p.Angle)), float64(p.CenterX), float64(p.CenterY)), p.Paint, true
	case tables.PaintVarRotateAroundCenter:
		return aroundCenter(rotation(f214(p.Angle)), float64(p.CenterX), float64(p.CenterY)), p.Paint, true
	case tables.PaintSkew:
		return skewing(f214(p.XSkewAngle), f214(p.YSkewAngle)), p.Paint, true
	case tables.PaintVarSkew:
		return skewing(f214(p.XSkewAngle), f214(p.YSkewAngle)), p.Paint, true
	case tables.PaintSkewAroundCenter:
		return aroundCenter(skewing(f214(p.XSkewAngle), f214(p.YSkewAngle)), float64(p.CenterX), float64(p.CenterY)), p.Paint, true
	case tables.PaintVarSkewAroundCenter:
		return aroundCenter(skewing(f214(p.XSkewAngle), f214(p.YSkewAngle)), float64(p.CenterX), float64(p.CenterY)), p.Paint, true
	}
	return affine{}, nil, false
}

// colrPainter draws one colour glyph into layers covering bounds, the
// glyph's pixel rectangle.
type colrPainter struct {
	face       *font.Face
	foreground color.Color // the text colour, palette index 0xFFFF
	bounds     image.Rectangle
	depth      int
	paints     int                     // paints visited, up to colrMaxPaints
	visiting   map[tables.GlyphID]bool // PaintColrGlyph bases on the current path
}

// drawColor draws the COLR glyph g, whose base paint is glyph.Paint, with
// its origin at (x, y) in img. Coordinates in the paint graph are font units
// with y up; [unitsToPixels] scales them to pixels.
func (r *Renderer) drawColor(face *font.Face, g shaping.Glyph, glyph font.GlyphColor, img draw.Image, x, y, unitsToPixels float32) {
	s := float64(unitsToPixels)
	toPixels := affine{xx: s, yy: -s, dx: float64(x), dy: float64(y)}

	box, ok := colrBounds(face, g.GlyphID, glyph.Paint, toPixels)
	if !ok {
		return
	}
	box = box.Intersect(img.Bounds())
	if box.Empty() {
		return
	}

	p := colrPainter{
		face:       face,
		foreground: r.Color,
		bounds:     box,
		visiting:   map[tables.GlyphID]bool{tables.GlyphID(g.GlyphID): true},
	}
	layer := image.NewRGBA(box)
	p.paint(glyph.Paint, toPixels, layer)
	draw.Draw(img, box, layer, box.Min, draw.Over)
}

// colrBounds returns the pixel rectangle the glyph is drawn in: its clip box
// if the font gives one, otherwise the bounds of the outlines its paint graph
// fills, under toPixels.
func colrBounds(face *font.Face, gid font.GID, paint tables.PaintTable, toPixels affine) (image.Rectangle, bool) {
	if face.COLR != nil {
		if box, ok := face.COLR.ClipList.Search(tables.GlyphID(gid)); ok {
			return pixelRect(clipBoxPoints(box), toPixels), true
		}
	}
	var pts [][2]float64
	paints := 0
	collectOutlineBounds(face, paint, identity, &pts, 0, &paints)
	if len(pts) == 0 {
		return image.Rectangle{}, false
	}
	return pixelRect(pts, toPixels), true
}

func clipBoxPoints(box tables.ClipBox) [][2]float64 {
	var x0, y0, x1, y1 int16
	switch b := box.(type) {
	case tables.ClipBoxFormat1:
		x0, y0, x1, y1 = b.XMin, b.YMin, b.XMax, b.YMax
	case tables.ClipBoxFormat2:
		x0, y0, x1, y1 = b.XMin, b.YMin, b.XMax, b.YMax
	}
	return [][2]float64{{float64(x0), float64(y0)}, {float64(x1), float64(y0)}, {float64(x1), float64(y1)}, {float64(x0), float64(y1)}}
}

// pixelRect returns the smallest pixel rectangle holding pts under m.
func pixelRect(pts [][2]float64, m affine) image.Rectangle {
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for _, pt := range pts {
		x, y := m.apply(pt[0], pt[1])
		minX, maxX = math.Min(minX, x), math.Max(maxX, x)
		minY, maxY = math.Min(minY, y), math.Max(maxY, y)
	}
	return image.Rect(int(math.Floor(minX)), int(math.Floor(minY)), int(math.Ceil(maxX)), int(math.Ceil(maxY)))
}

// collectOutlineBounds appends the corners of the bounding box of every
// outline the paint graph fills, under m, in font units.
func collectOutlineBounds(face *font.Face, paint tables.PaintTable, m affine, pts *[][2]float64, depth int, paints *int) {
	*paints++
	if depth > colrMaxDepth || *paints > colrMaxPaints {
		return
	}
	switch p := paint.(type) {
	case tables.PaintColrLayersResolved: // COLRv0
		for _, l := range p {
			collectOutlineBounds(face, v0Layer(l), m, pts, depth+1, paints)
		}
	case tables.PaintColrLayers:
		layers, err := face.COLR.LayerList.Resolve(p)
		if err != nil {
			return
		}
		for _, l := range layers {
			collectOutlineBounds(face, l, m, pts, depth+1, paints)
		}
	case tables.PaintGlyph:
		outline, ok := face.GlyphDataOutline(font.GID(p.GlyphID))
		if !ok || len(outline.Segments) == 0 {
			return
		}
		minX, minY := math.Inf(1), math.Inf(1)
		maxX, maxY := math.Inf(-1), math.Inf(-1)
		for _, s := range outline.Segments {
			for _, a := range s.ArgsSlice() {
				minX, maxX = math.Min(minX, float64(a.X)), math.Max(maxX, float64(a.X))
				minY, maxY = math.Min(minY, float64(a.Y)), math.Max(maxY, float64(a.Y))
			}
		}
		for _, c := range [][2]float64{{minX, minY}, {maxX, minY}, {maxX, maxY}, {minX, maxY}} {
			x, y := m.apply(c[0], c[1])
			*pts = append(*pts, [2]float64{x, y})
		}
	case tables.PaintColrGlyph:
		if base, ok := face.COLR.Search(tables.GlyphID(p.GlyphID)); ok {
			collectOutlineBounds(face, base, m, pts, depth+1, paints)
		}
	case tables.PaintComposite:
		collectOutlineBounds(face, p.SourcePaint, m, pts, depth+1, paints)
		collectOutlineBounds(face, p.BackdropPaint, m, pts, depth+1, paints)
	default:
		if t, child, ok := transformOf(paint); ok {
			collectOutlineBounds(face, child, m.then(t), pts, depth+1, paints)
		}
	}
}

// v0Layer returns a COLRv0 layer as the paint it stands for: its glyph's
// outline filled with an opaque palette colour.
func v0Layer(l tables.Layer) tables.PaintTable {
	return tables.PaintGlyph{
		GlyphID: uint16(l.GlyphID),
		Paint:   tables.PaintSolid{PaletteIndex: l.PaletteIndex, Alpha: 1 << 14},
	}
}

// paint draws paint, whose coordinates m maps to pixels, over dst.
func (p *colrPainter) paint(paint tables.PaintTable, m affine, dst *image.RGBA) {
	p.paints++
	if p.depth > colrMaxDepth || p.paints > colrMaxPaints {
		return
	}
	p.depth++
	defer func() { p.depth-- }()

	switch pt := paint.(type) {
	case tables.PaintColrLayersResolved: // COLRv0
		for _, l := range pt {
			p.paint(v0Layer(l), m, dst)
		}
	case tables.PaintColrLayers:
		layers, err := p.face.COLR.LayerList.Resolve(pt)
		if err != nil {
			return
		}
		for _, l := range layers {
			p.paint(l, m, dst)
		}
	case tables.PaintGlyph:
		mask := p.outlineMask(font.GID(pt.GlyphID), m)
		if mask == nil {
			return
		}
		p.paintMasked(pt.Paint, m, dst, mask)
	case tables.PaintColrGlyph:
		gid := tables.GlyphID(pt.GlyphID)
		base, ok := p.face.COLR.Search(gid)
		if !ok || p.visiting[gid] {
			return
		}
		p.visiting[gid] = true
		defer delete(p.visiting, gid)
		if box, ok := p.face.COLR.ClipList.Search(gid); ok {
			p.paintMasked(base, m, dst, p.polygonMask(clipBoxPoints(box), m))
			return
		}
		p.paint(base, m, dst)
	case tables.PaintComposite:
		p.composite(pt, m, dst)
	default:
		if t, child, ok := transformOf(paint); ok {
			p.paint(child, m.then(t), dst)
			return
		}
		if src := p.fill(paint, m); src != nil {
			draw.Draw(dst, p.bounds, src, p.bounds.Min, draw.Over)
		}
	}
}

// paintMasked draws paint over dst through mask.
func (p *colrPainter) paintMasked(paint tables.PaintTable, m affine, dst *image.RGBA, mask *image.Alpha) {
	// A fill under any transforms is drawn straight through the mask.
	fm, inner := m, paint
	for {
		t, child, ok := transformOf(inner)
		if !ok {
			break
		}
		fm, inner = fm.then(t), child
	}
	if src := p.fill(inner, fm); src != nil {
		draw.DrawMask(dst, p.bounds, src, p.bounds.Min, mask, p.bounds.Min, draw.Over)
		return
	}
	layer := image.NewRGBA(p.bounds)
	p.paint(paint, m, layer)
	draw.DrawMask(dst, p.bounds, layer, p.bounds.Min, mask, p.bounds.Min, draw.Over)
}

// outlineMask rasterises the outline of gid under m, or returns nil if it
// has none.
func (p *colrPainter) outlineMask(gid font.GID, m affine) *image.Alpha {
	outline, ok := p.face.GlyphDataOutline(gid)
	if !ok || len(outline.Segments) == 0 {
		return nil
	}
	r := vector.NewRasterizer(p.bounds.Dx(), p.bounds.Dy())
	ox, oy := float64(p.bounds.Min.X), float64(p.bounds.Min.Y)
	pt := func(a font.SegmentPoint) (float32, float32) {
		x, y := m.apply(float64(a.X), float64(a.Y))
		return float32(x - ox), float32(y - oy)
	}
	open := false
	for _, s := range outline.Segments {
		switch s.Op {
		case opentype.SegmentOpMoveTo:
			if open {
				r.ClosePath()
			}
			r.MoveTo(pt(s.Args[0]))
			open = true
		case opentype.SegmentOpLineTo:
			r.LineTo(pt(s.Args[0]))
		case opentype.SegmentOpQuadTo:
			x1, y1 := pt(s.Args[0])
			x2, y2 := pt(s.Args[1])
			r.QuadTo(x1, y1, x2, y2)
		case opentype.SegmentOpCubeTo:
			x1, y1 := pt(s.Args[0])
			x2, y2 := pt(s.Args[1])
			x3, y3 := pt(s.Args[2])
			r.CubeTo(x1, y1, x2, y2, x3, y3)
		}
	}
	if open {
		r.ClosePath()
	}
	return p.rasterize(r)
}

// polygonMask rasterises the polygon pts under m.
func (p *colrPainter) polygonMask(pts [][2]float64, m affine) *image.Alpha {
	r := vector.NewRasterizer(p.bounds.Dx(), p.bounds.Dy())
	ox, oy := float64(p.bounds.Min.X), float64(p.bounds.Min.Y)
	for i, c := range pts {
		x, y := m.apply(c[0], c[1])
		if i == 0 {
			r.MoveTo(float32(x-ox), float32(y-oy))
		} else {
			r.LineTo(float32(x-ox), float32(y-oy))
		}
	}
	r.ClosePath()
	return p.rasterize(r)
}

func (p *colrPainter) rasterize(r *vector.Rasterizer) *image.Alpha {
	mask := image.NewAlpha(image.Rect(0, 0, p.bounds.Dx(), p.bounds.Dy()))
	r.Draw(mask, mask.Bounds(), image.Opaque, image.Point{})
	mask.Rect = p.bounds // same pixels, at the layer's position
	return mask
}

// fill returns the image a solid or gradient paint fills its area with, or
// nil for any other paint.
func (p *colrPainter) fill(paint tables.PaintTable, m affine) image.Image {
	switch pt := paint.(type) {
	case tables.PaintSolid:
		return image.NewUniform(p.color(pt.PaletteIndex, f214(pt.Alpha)))
	case tables.PaintVarSolid:
		return image.NewUniform(p.color(pt.PaletteIndex, f214(pt.Alpha)))
	case tables.PaintLinearGradient:
		return p.gradient(m, p.colorLine(pt.ColorLine), linearGradient(
			float64(pt.X0), float64(pt.Y0), float64(pt.X1), float64(pt.Y1), float64(pt.X2), float64(pt.Y2)))
	case tables.PaintVarLinearGradient:
		return p.gradient(m, p.varColorLine(pt.ColorLine), linearGradient(
			float64(pt.X0), float64(pt.Y0), float64(pt.X1), float64(pt.Y1), float64(pt.X2), float64(pt.Y2)))
	case tables.PaintRadialGradient:
		return p.gradient(m, p.colorLine(pt.ColorLine), radialGradient(
			float64(pt.X0), float64(pt.Y0), float64(pt.Radius0), float64(pt.X1), float64(pt.Y1), float64(pt.Radius1)))
	case tables.PaintVarRadialGradient:
		return p.gradient(m, p.varColorLine(pt.ColorLine), radialGradient(
			float64(pt.X0), float64(pt.Y0), float64(pt.Radius0), float64(pt.X1), float64(pt.Y1), float64(pt.Radius1)))
	case tables.PaintSweepGradient:
		return p.gradient(m, p.colorLine(pt.ColorLine), sweepGradient(
			float64(pt.CenterX), float64(pt.CenterY), f214(pt.StartAngle), f214(pt.EndAngle)))
	case tables.PaintVarSweepGradient:
		return p.gradient(m, p.varColorLine(pt.ColorLine), sweepGradient(
			float64(pt.CenterX), float64(pt.CenterY), f214(pt.StartAngle), f214(pt.EndAngle)))
	}
	return nil
}

// color returns palette entry index of the default palette, or the
// foreground colour for index 0xFFFF, with its alpha multiplied by alpha.
func (p *colrPainter) color(index uint16, alpha float64) color.NRGBA64 {
	var c color.NRGBA64
	if index == 0xFFFF {
		c = color.NRGBA64Model.Convert(p.foreground).(color.NRGBA64)
	} else if len(p.face.CPAL) > 0 && int(index) < len(p.face.CPAL[0]) {
		rec := p.face.CPAL[0][index]
		c = color.NRGBA64{
			R: uint16(rec.Red) * 0x101, G: uint16(rec.Green) * 0x101,
			B: uint16(rec.Blue) * 0x101, A: uint16(rec.Alpha) * 0x101,
		}
	}
	c.A = uint16(math.Round(float64(c.A) * math.Max(0, math.Min(1, alpha))))
	return c
}
