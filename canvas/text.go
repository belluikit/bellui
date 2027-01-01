package canvas

import (
	"image/color"
	"math"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/paintgen"
	"github.com/belluikit/bellui/v2/internal/same"
	"github.com/belluikit/bellui/v2/theme"
)

// Declare conformity with CanvasObject interface
var _ core.CanvasObject = (*Text)(nil)

// Text describes a text primitive in a Bellui canvas.
// A text object can have a style set which will apply to the whole string.
// No formatting or text parsing will be performed
type Text struct {
	baseObject
	alignment bellui.TextAlign

	color     color.Color
	text      string
	textSize  float32
	textStyle bellui.TextStyle

	subPixel   bool
	fontSource bellui.Resource

	rotation float32 // rotation in degrees, applied around text center

	// measureMemo holds the last driver measurement (see MinSizeWithBaseline),
	// valid once measured is set. Held inline rather than behind a pointer: a fresh
	// memo per measurement was a quarter of a labels frame's garbage (#492).
	measured    bool
	drawnSeq    uint64 // measureMemo.seq at the last Refresh: see noteDrawn
	measureMemo textMeasureMemo
}

// textMeasureMemo is one memoised text measurement: the inputs it depends on,
// the theme/font cache generation it was taken under, and the result.
type textMeasureMemo struct {
	text     string
	textSize float32
	style    bellui.TextStyle
	source   bellui.Resource
	gen      uint64
	scope    string
	size     geo.Size
	baseline float32
	seq      uint64 // counts the measurements taken
}

// Hide will set this text to not be visible
func (t *Text) Hide() {
	t.baseObject.Hide()

	repaint(t)
}

// MinSize returns the minimum size of this text object based on its font size and content.
// This is normally determined by the render implementation.
//
// The measurement is memoised per object: while Text, TextSize, TextStyle and
// FontSource are unchanged (and the theme/font caches have not reset) the last
// result is returned without consulting the driver, so measure-heavy layouts do
// not re-hash unchanged strings through the global metrics cache (pre-rebrand tracker #923).
func (t *Text) MinSize() geo.Size {
	s, _ := t.MinSizeWithBaseline()
	return s
}

// HeightForWidth is the height of MinSize, at every width.
//
// Since: 2.0
func (t *Text) HeightForWidth(float32) float32 { return t.MinSize().Height }

// MinSizeWithBaseline returns [Text.MinSize] together with the distance from
// the top of the text to its baseline, both served from the same per-object
// measurement memo.
//
// Note that TextStyle is compared as a value: its pointer fields (Weight,
// LineHeightScale, LetterSpacing) are compared by pointer, so a caller mutating
// a pointee in place must assign a fresh pointer (or style) for the change to
// be measured.
//
// Since: 1.0
func (t *Text) MinSizeWithBaseline() (geo.Size, float32) {
	own.Check()
	gen, scope := cache.ThemeCacheGeneration(), cache.WidgetScopeID(t)
	if m := &t.measureMemo; t.measured && m.gen == gen && m.scope == scope &&
		m.text == t.text && m.textSize == t.textSize &&
		m.style == t.textStyle && m.source == t.fontSource {
		return m.size, m.baseline
	}

	size, base := cache.MeasureText(t, t.text, t.textSize, t.textStyle, t.fontSource)
	t.measureMemo = textMeasureMemo{
		text: t.text, textSize: t.textSize, style: t.textStyle, source: t.fontSource,
		gen: gen, scope: scope, size: size, baseline: base, seq: t.measureMemo.seq + 1,
	}
	t.measured = true
	return size, base
}

// noteDrawn drops the heights that counted on t's size if t was measured since it
// was last drawn, or would now measure as another text. It measures nothing.
func (t *Text) noteDrawn(core.CanvasObject) {
	m := &t.measureMemo
	same := !t.measured || m.text == t.text && m.textSize == t.textSize && m.style == t.textStyle && m.source == t.fontSource
	changed := !same || m.seq != t.drawnSeq
	t.drawnSeq = m.seq
	if !same {
		t.drawnSeq++ // as it will be once measured
	}
	if changed {
		t.node.Changed()
		return
	}
	t.node.Drawn(t)
}

// Move the text to a new position, relative to its parent / canvas
func (t *Text) Move(pos geo.Position) {
	if t.Position() == pos {
		return
	}

	t.baseObject.Move(pos)

	repaint(t)
}

// Resize on a text updates the new size of this object, which may not result in a visual change, depending on alignment.
func (t *Text) Resize(s geo.Size) {
	if s == t.Size() {
		return
	}

	t.baseObject.Resize(s)
	redraw(t)
}

// SetMinSize has no effect as the smallest size this canvas object can be is based on its font size and content.
func (t *Text) SetMinSize(geo.Size) {
	// no-op
}

// Refresh causes this text to be redrawn with its configured state.
func (t *Text) Refresh() {
	Refresh(t)
}

// SetRotation sets the rotation angle in degrees. The text is rotated around
// its visual center (half of the un-rotated MinSize). The rotation is
// recomputed automatically when the text content or size changes.
//
// SetRotation and [SetTransform] are mutually exclusive — calling one clears
// the effect of the other.
func (t *Text) SetRotation(degrees float32) {
	own.Check()
	if t.rotation == degrees {
		return
	}
	t.rotation = degrees
	changed(&t.node, t)
}

// Rotation returns the rotation angle in degrees set by [SetRotation].
// If the transform was set directly via [SetTransform], this returns 0.
func (t *Text) Rotation() float32 {
	own.Check()
	return t.rotation
}

// Transform returns the local affine transform. When a rotation has been set
// via [SetRotation], the transform is computed lazily from the current text
// size so the rotation center stays correct as text content changes.
func (t *Text) Transform() geo.Matrix {
	own.Check()
	if t.rotation == 0 {
		return t.baseObject.Transform()
	}
	s, _ := t.MinSizeWithBaseline()
	rad := float64(t.rotation) * math.Pi / 180
	return geo.NewRotationAround(float32(rad), s.Width/2, s.Height/2)
}

// SetTransform sets an arbitrary affine transform and clears any rotation
// previously set via [SetRotation].
func (t *Text) SetTransform(m geo.Matrix) {
	own.Check()
	rotated := t.rotation != 0
	t.rotation = 0
	t.baseObject.SetTransform(m)
	if rotated {
		// The matrix kept may be the same, but the text drew rotated.
		paintgen.Changed()
		t.node.WantFrame()
	}
}

// NewText returns a new Text implementation
func NewText(text string, color color.Color) *Text {
	return &Text{
		color:    color,
		text:     text,
		textSize: theme.TextSize(),
	}
}

// Text is the string that is drawn.
//
// Since: 2.0
func (t *Text) Text() string {
	own.Check()
	return t.text
}

// SetText changes [Text.Text] and draws the shape again.
//
// Since: 2.0
func (t *Text) SetText(text string) {
	own.Check()
	if t.text == text {
		return
	}
	t.text = text
	changed(&t.node, t)
}

// Color is the colour of the text.
//
// Since: 2.0
func (t *Text) Color() color.Color {
	own.Check()
	return t.color
}

// SetColor changes [Text.Color] and draws the shape again.
//
// Since: 2.0
func (t *Text) SetColor(clr color.Color) {
	own.Check()
	was := t.color
	t.color = clr
	if !sameColor(was, clr) {
		changed(&t.node, t)
	}
}

// TextSize is the size of the text. At a canvas scale of 1.0 it is the same as
// the point size.
//
// Since: 2.0
func (t *Text) TextSize() float32 {
	own.Check()
	return t.textSize
}

// SetTextSize changes [Text.TextSize] and draws the shape again.
//
// Since: 2.0
func (t *Text) SetTextSize(size float32) {
	own.Check()
	if t.textSize == size {
		return
	}
	t.textSize = size
	changed(&t.node, t)
}

// TextStyle is the style of the whole text. Its Weight, LineHeightScale and
// LetterSpacing are pointers and are compared as such, so give a new pointer to
// change one.
//
// Since: 2.0
func (t *Text) TextStyle() bellui.TextStyle {
	own.Check()
	return t.textStyle
}

// SetTextStyle changes [Text.TextStyle] and draws the shape again.
//
// Since: 2.0
func (t *Text) SetTextStyle(style bellui.TextStyle) {
	own.Check()
	if t.textStyle == style {
		return
	}
	t.textStyle = style
	changed(&t.node, t)
}

// Alignment is where the text is in a shape that is wider than it.
//
// Since: 2.0
func (t *Text) Alignment() bellui.TextAlign {
	own.Check()
	return t.alignment
}

// SetAlignment changes [Text.Alignment] and draws the shape again.
//
// Since: 2.0
func (t *Text) SetAlignment(align bellui.TextAlign) {
	own.Check()
	if t.alignment == align {
		return
	}
	t.alignment = align
	changed(&t.node, t)
}

// SubPixel is whether the text is placed between pixels. By default its texture
// is rounded to whole ones. This is for labels that must sit at exact fractions,
// as in a chart.
//
// Since: 2.0
func (t *Text) SubPixel() bool {
	own.Check()
	return t.subPixel
}

// SetSubPixel changes [Text.SubPixel] and draws the shape again.
//
// Since: 2.0
func (t *Text) SetSubPixel(subPixel bool) {
	own.Check()
	if t.subPixel == subPixel {
		return
	}
	t.subPixel = subPixel
	changed(&t.node, t)
}

// FontSource is the font used in place of that of the theme, or nil. The text
// style may have no effect with it, because only the styles in this font are
// there.
//
// Since: 2.0
func (t *Text) FontSource() bellui.Resource {
	own.Check()
	return t.fontSource
}

// SetFontSource changes [Text.FontSource] and draws the shape again.
//
// Since: 2.0
func (t *Text) SetFontSource(source bellui.Resource) {
	own.Check()
	if same.Value(t.fontSource, source) {
		return
	}
	t.fontSource = source
	changed(&t.node, t)
}
