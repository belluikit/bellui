//go:build !gl

package webgpu

import (
	"image"
	"image/color"
	"math"
	"os"

	"github.com/belluikit/typesetting/font"
	"github.com/belluikit/typesetting/shaping"
	"golang.org/x/image/math/fixed"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	paint "github.com/belluikit/bellui/v2/internal/painter"
	"github.com/belluikit/bellui/v2/internal/render"
	"github.com/belluikit/bellui/v2/internal/uidir"
	"github.com/belluikit/bellui/v2/theme"
)

// Batched drawing (#475). Rectangles, rounded rectangles, circles and
// single-line text are drawn as instances of one quad pipeline
// (shaders/quad.wgsl), which the Device draws in batches: one draw for each
// run of instances that share a pipeline key, uniform and texture. Text comes
// from a glyph atlas instead of a texture per text object, and its shaped
// layout is kept by content, as text textures were. Everything else, and
// anything under a scale, rotation or skew, takes the per-object path, as do
// colour glyphs, underlined or struck-through text, and text that does not fit
// a full atlas.
//
// BELLUI_BATCH=0 turns it off, to compare against or to rule it out.

var batchEnabled = os.Getenv("BELLUI_BATCH") != "0"

const atlasSize = 2048

// atlasKey names one rendered glyph: a face's glyph at a pixel size, at one
// of four sub-pixel horizontal offsets.
type atlasKey struct {
	face *font.Face
	gid  font.GID
	size float32 // font size × pixel scale
	sub  uint8   // horizontal offset in quarter pixels
}

// atlasEntry is where a glyph's bitmap sits in the atlas, and the bitmap's
// offset from the glyph's pen position.
type atlasEntry struct {
	x, y, w, h   int
	left, top    int
	empty, color bool // nothing to draw; not an outline (falls back)
	// tooBig: wider or taller than the whole atlas, so it can never be
	// placed; it falls back like a colour glyph (#1831).
	tooBig bool
}

// glyphAtlas packs glyph bitmaps into one texture in shelves.
type glyphAtlas struct {
	tex            *Texture
	entries        map[atlasKey]*atlasEntry
	shelfX, shelfY int
	shelfH         int
	full           bool
	// scratch is the bitmap buffer glyphs are rendered into, reused so a
	// new glyph does not allocate two (#1831).
	scratch []byte
}

// maxKeptScratch is the largest scratch buffer the atlas keeps between
// glyphs; a larger one, for a rare huge glyph, is allocated for that glyph.
const maxKeptScratch = 256 << 10

// placedGlyph is one glyph of a laid-out text, relative to the text's origin.
type placedGlyph struct {
	x, y float32 // pen position, pixels
	key  atlasKey
}

// layoutKey is everything that decides a text's shaped glyphs. Layouts are
// shared by content, as text textures are: equal texts shape once.
//
// The fonts are named by what paint.CachedFontFace chooses them from (the
// style, the font source and the theme scope) plus the font cache generation,
// so a cache hit needs no font lookup (#483).
type layoutKey struct {
	text   string
	size   float32
	scale  float32
	style  bellui.TextStyle
	source bellui.Resource
	scope  string
	// gen is the font cache generation, shifted left a byte, with the
	// direction scopes in effect in the low byte (uidir.Scope.Key): they
	// decide the direction of text whose own is automatic (#1733). One
	// field, as a wider key cost every lookup its hash.
	gen uint64
}

// textLayout is a text's shaped glyphs.
type textLayout struct {
	glyphs []placedGlyph
	used   uint64
}

type batchState struct {
	atlas   glyphAtlas
	layouts map[layoutKey]*textLayout
	entries []*atlasEntry // scratch for batchText
	xs      []float32

	uni        []byte // the quad uniform for uniW×uniH
	uniW, uniH float32
}

func (p *painter) batchUniform(frame geo.Size) []byte {
	fw, fh := p.scaleFrameSize(frame)
	if fw != p.batch.uniW || fh != p.batch.uniH || p.batch.uni == nil {
		u := [4]float32{fw, fh}
		p.batch.uni = append(p.batch.uni[:0], uniformBytes(&u)...)
		p.batch.uniW, p.batch.uniH = fw, fh
	}
	return p.batch.uni
}

func (p *painter) quadKey() PipelineKey {
	return PipelineKey{Shader: "quad", Fragment: FragmentEntry, Blend: BlendOver, Stencil: p.stencilMode, Format: p.dev.Format()}
}

// ensureAtlas creates the atlas texture on first use.
func (p *painter) ensureAtlas() bool {
	a := &p.batch.atlas
	if a.tex != nil {
		return true
	}
	tex, err := p.dev.CreateAtlasTexture(atlasSize, atlasSize)
	if err != nil {
		return false
	}
	a.tex = tex
	a.entries = map[atlasKey]*atlasEntry{}
	return true
}

// batchOblong draws a rectangle or rounded rectangle as one instance. It
// reports false when the shape needs the usual path.
func (p *painter) batchOblong(obj interface{ Size() geo.Size }, fill, stroke color.Color, strokeWidth, trR, tlR, brR, blR, aspect float32, pos geo.Position, frame geo.Size, bounds [4]float32) bool {
	if !batchEnabled || p.hasTransform() || !p.ensureAtlas() {
		return false
	}
	x1, x2, y1, y2 := p.scaleRectCoords(bounds[0], bounds[2], bounds[1], bounds[3])
	strokeWidthScaled := roundToPixel(strokeWidth*p.pixScale, 1.0)
	size := geo.NewSize(bounds[2]-bounds[0], bounds[3]-bounds[1])
	if trR == 0 && tlR == 0 && brR == 0 && blR == 0 {
		// Hard-edged, as the rectangle shader draws it, the stroke inside.
		p.appendInstance(frame, x1, y1, x2, y2, [4]float32{}, strokeWidthScaled, kindRect, p.fragColor(fill), p.fragColor(orTransparent(stroke)))
		return true
	}
	radius := [4]float32{
		roundToPixel(paint.GetMaximumCornerRadius(trR, tlR, brR, size)*p.pixScale, 1.0),
		roundToPixel(paint.GetMaximumCornerRadius(brR, blR, trR, size)*p.pixScale, 1.0),
		roundToPixel(paint.GetMaximumCornerRadius(tlR, trR, blR, size)*p.pixScale, 1.0),
		roundToPixel(paint.GetMaximumCornerRadius(blR, brR, tlR, size)*p.pixScale, 1.0),
	}
	p.appendInstance(frame, x1, y1, x2, y2, radius, strokeWidthScaled*0.5, kindRounded, p.fragColor(fill), p.fragColor(orTransparent(stroke)))
	return true
}

// batchCircle draws a circle as one instance: a rounded rectangle whose
// corners are half its size.
func (p *painter) batchCircle(circle *canvas.Circle, pos geo.Position, frame geo.Size) bool {
	if !batchEnabled || p.hasTransform() || !p.ensureAtlas() {
		return false
	}
	bounds, _ := p.vecSquareCoords(pos, circle, frame)
	x1, x2, y1, y2 := p.scaleRectCoords(bounds[0], bounds[2], bounds[1], bounds[3])
	r := roundToPixel(paint.GetMaximumRadius(circle.Size())*p.pixScale, 1.0)
	p.appendInstance(frame, x1, y1, x2, y2, [4]float32{r, r, r, r}, roundToPixel(circle.StrokeWidth()*p.pixScale, 1.0)*0.5,
		kindRounded, p.fragColor(circle.FillColor()), p.fragColor(orTransparent(circle.StrokeColor())))
	return true
}

// Instance kinds, the quad shader's params.z.
const (
	kindRounded = 0 // distance-field rounded rectangle; stroke is the half width
	kindGlyph   = 1
	kindRect    = 2 // hard-edged rectangle; stroke is the full width
)

// appendInstance adds one shape instance (pixels, top-left origin).
func (p *painter) appendInstance(frame geo.Size, x1, y1, x2, y2 float32, radius [4]float32, stroke float32, kind float32, fill, strokeC [4]float32) {
	softness := roundToPixel(edgeSoftness*p.pixScale, 1.0)
	inst := [QuadInstanceFloats]float32{
		x1, y1, x2, y2,
		radius[0], radius[1], radius[2], radius[3],
		fill[0], fill[1], fill[2], fill[3],
		strokeC[0], strokeC[1], strokeC[2], strokeC[3],
		stroke, softness, kind, 0,
	}
	grow := softness + 1
	p.dev.AppendInstance(p.quadKey(), p.batchUniform(frame), p.batch.atlas.tex.View(), inst[:],
		int(x1-grow), int(y1-grow), int(x2-x1+2*grow)+1, int(y2-y1+2*grow)+1)
}

// batchText draws a single-line text from the glyph atlas. It reports false
// when the text needs the usual path.
func (p *painter) batchText(text *canvas.Text, pos geo.Position, frame geo.Size) bool {
	if !batchEnabled || p.hasTransform() || text.TextStyle().Underline || text.TextStyle().Strikethrough || !p.ensureAtlas() {
		return false
	}
	l := p.layoutText(text)
	if l == nil {
		return false
	}
	clr := text.Color()
	if clr == nil {
		clr = theme.Color(theme.ColorNameForeground)
	}
	fillC := p.fragColor(clr)
	ox, oy := pos.X*p.pixScale, pos.Y*p.pixScale
	key, uni, view := p.quadKey(), p.batchUniform(frame), p.batch.atlas.tex.View()
	// Resolve every glyph first: a text the atlas cannot hold, or with a
	// glyph that is not an outline (colour emoji), takes the usual path whole.
	entries := p.batch.entries[:0]
	xs := p.batch.xs[:0]
	for _, g := range l.glyphs {
		gx := ox + g.x
		ix := float32(math.Floor(float64(gx)))
		sub := uint8(math.Round(float64(gx-ix) * 4))
		if sub == 4 {
			ix, sub = ix+1, 0
		}
		k := g.key
		k.sub = sub
		e := p.glyphEntry(k)
		if e == nil || e.color || e.tooBig {
			return false
		}
		entries = append(entries, e)
		xs = append(xs, ix)
	}
	p.batch.entries, p.batch.xs = entries, xs
	for i, g := range l.glyphs {
		e, ix := entries[i], xs[i]
		if e.empty {
			continue
		}
		iy := float32(math.Round(float64(oy + g.y)))
		x0, y0 := ix+float32(e.left), iy+float32(e.top)
		inst := [QuadInstanceFloats]float32{
			x0, y0, x0 + float32(e.w), y0 + float32(e.h),
			0, 0, 0, 0,
			fillC[0], fillC[1], fillC[2], fillC[3],
			0, 0, 0, 0,
			0, 0, kindGlyph, 0,
			float32(e.x) / atlasSize, float32(e.y) / atlasSize,
			float32(e.x+e.w) / atlasSize, float32(e.y+e.h) / atlasSize,
		}
		p.dev.AppendInstance(key, uni, view, inst[:], int(x0), int(y0), e.w, e.h)
	}
	return true
}

// layoutText returns the text's shaped glyphs, shaping a text only the first
// time its content, size, style, scale or fonts are seen, inside the same
// direction scopes, which decide the direction of text whose own is
// automatic (#1733).
func (p *painter) layoutText(text *canvas.Text) *textLayout {
	if p.batch.layouts == nil {
		p.batch.layouts = map[layoutKey]*textLayout{}
	}
	ambient, _ := uidir.Ambient()
	k := layoutKey{
		text: text.Text(), size: text.TextSize(), scale: p.pixScale, style: text.TextStyle(),
		source: text.FontSource(), scope: cache.WidgetScopeID(text),
		gen: paint.FontCacheGeneration()<<8 | uint64(ambient.Key()),
	}
	if l := p.batch.layouts[k]; l != nil {
		l.used = p.frame
		return l
	}
	face := paint.CachedFontFace(text.TextStyle(), text.FontSource(), text)
	l := &textLayout{used: p.frame}
	pixSize := text.TextSize() * p.pixScale
	baseline := paint.ShapeString(face.Fonts, text.Text(), text.TextSize(), p.pixScale, text.TextStyle(), func(run shaping.Output, x float32) {
		pen := float32(int(x)) // DrawShapedRunAt starts a run at a whole pixel
		for _, g := range run.Glyphs {
			l.glyphs = append(l.glyphs, placedGlyph{
				x:   pen + fixedToFloat(g.XOffset)*p.pixScale,
				y:   -fixedToFloat(g.YOffset) * p.pixScale,
				key: atlasKey{face: run.Face, gid: g.GlyphID, size: pixSize},
			})
			pen += fixedToFloat(g.Advance) * p.pixScale
		}
	})
	for i := range l.glyphs {
		l.glyphs[i].y += float32(baseline)
	}
	p.batch.layouts[k] = l
	return l
}

// drawsWithoutExtents reports whether a glyph with empty extents still
// draws: a COLR colour glyph, whose base glyph has no outline of its own in
// COLRv1 fonts (Noto Color Emoji's), so no extents (#1803).
func drawsWithoutExtents(face *font.Face, gid font.GID) bool {
	_, colr := face.GlyphData(gid).(font.GlyphColor)
	return colr
}

// glyphEntry returns the glyph's place in the atlas, rendering it there the
// first time. It returns nil when the atlas is full.
func (p *painter) glyphEntry(k atlasKey) *atlasEntry {
	a := &p.batch.atlas
	if e, ok := a.entries[k]; ok {
		return e
	}
	sub := float32(k.sub) / 4
	ps := p.pixScale
	ext, ok := k.face.GlyphExtents(k.gid)
	if !ok || ext.Width == 0 || ext.Height == 0 {
		e := &atlasEntry{empty: !drawsWithoutExtents(k.face, k.gid)}
		e.color = !e.empty
		a.entries[k] = e
		return e
	}
	// Font units, y up, to pixels at the key's size.
	unit := k.size / float32(k.face.Upem())
	left := int(math.Floor(float64(ext.XBearing*unit+sub))) - 1
	right := int(math.Ceil(float64((ext.XBearing+ext.Width)*unit+sub))) + 1
	top := int(math.Floor(float64(-ext.YBearing*unit))) - 1
	bottom := int(math.Ceil(float64(-(ext.YBearing+ext.Height)*unit))) + 1
	w, h := right-left, bottom-top
	if w <= 0 || h <= 0 {
		e := &atlasEntry{empty: true}
		a.entries[k] = e
		return e
	}
	if _, ok := k.face.GlyphData(k.gid).(font.GlyphOutline); !ok {
		e := &atlasEntry{color: true}
		a.entries[k] = e
		return e
	}
	if w > atlasSize || h > atlasSize {
		// It would never fit. Setting full for it wiped the atlas at every
		// frame, and a wide one was written past the texture's edge.
		e := &atlasEntry{tooBig: true}
		a.entries[k] = e
		return e
	}
	if a.shelfX+w > atlasSize {
		a.shelfX, a.shelfY, a.shelfH = 0, a.shelfY+a.shelfH, 0
	}
	if a.shelfY+h > atlasSize {
		a.full = true
		return nil
	}
	pix := a.scratchFor(w * h * 4)
	img := &image.NRGBA{Pix: pix, Stride: w * 4, Rect: image.Rect(0, 0, w, h)}
	r := render.Renderer{FontSize: k.size / ps, PixScale: ps, Color: color.White}
	g := shaping.Glyph{GlyphID: k.gid, XOffset: floatToFixed(sub / ps)}
	r.DrawShapedRunAt(shaping.Output{Face: k.face, Glyphs: []shaping.Glyph{g}}, img, -left, -top)
	// The atlas holds the coverage alone, which is the bitmap's alpha, moved
	// together at the buffer's start. WriteTexture copies the data before it
	// returns, so the buffer can be reused for the next glyph.
	coverage := pix[:w*h]
	for i := range coverage {
		coverage[i] = pix[i*4+3]
	}
	p.dev.WriteAtlasRegion(a.tex, a.shelfX, a.shelfY, w, h, coverage)
	e := &atlasEntry{x: a.shelfX, y: a.shelfY, w: w, h: h, left: left, top: top}
	a.shelfX += w + 1
	a.shelfH = max(a.shelfH, h+1)
	a.entries[k] = e
	return e
}

// scratchFor returns a zeroed buffer of n bytes, reusing the atlas's own
// unless n is over maxKeptScratch.
func (a *glyphAtlas) scratchFor(n int) []byte {
	if n > maxKeptScratch {
		return make([]byte, n)
	}
	if cap(a.scratch) < n {
		a.scratch = make([]byte, n, min(max(n, 2*cap(a.scratch)), maxKeptScratch))
	}
	b := a.scratch[:n]
	clear(b)
	return b
}

// resetFullAtlas starts the atlas over at a frame's start once it has filled:
// glyphs still in use are rendered into it again as they are drawn. Doing it
// between frames keeps every batch of a frame pointing at the atlas it drew.
func (p *painter) resetFullAtlas() {
	a := &p.batch.atlas
	if !a.full {
		return
	}
	clear(a.entries)
	a.shelfX, a.shelfY, a.shelfH, a.full = 0, 0, 0, false
}

// evictLayouts forgets the layouts of texts not drawn for a while.
func (p *painter) evictLayouts() {
	if p.frame%120 != 0 {
		return
	}
	for t, l := range p.batch.layouts {
		if p.frame-l.used > 120 {
			delete(p.batch.layouts, t)
		}
	}
}

func fixedToFloat(v fixed.Int26_6) float32 { return float32(v) / 64 }
func floatToFixed(v float32) fixed.Int26_6 { return fixed.Int26_6(math.Round(float64(v) * 64)) }
