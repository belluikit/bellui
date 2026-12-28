package canvas

import (
	"image/color"
	"math"
	"sync"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/paintgen"
	"github.com/belluikit/bellui/v2/theme"
)

// Declare conformity with CanvasObject interface
var _ core.CanvasObject = (*Text)(nil)

// Text describes a text primitive in a Bellui canvas.
// A text object can have a style set which will apply to the whole string.
// No formatting or text parsing will be performed
type Text struct {
	baseObject
	Alignment bellui.TextAlign // The alignment of the text content

	Color     color.Color      // The main text draw color
	Text      string           // The string content of this Text
	TextSize  float32          // Size of the text - if the Canvas scale is 1.0 this will be equivalent to point size
	TextStyle bellui.TextStyle // The style of the text content

	// SubPixel disables pixel-grid rounding of the text texture size during
	// GL rendering. Enable this for precise positioning in data-visualization
	// layouts where labels must sit at exact fractional coordinates.
	SubPixel bool

	// FontSource defines a resource that can be used instead of the theme for looking up the font.
	// When a font source is set the `TextStyle` may not be effective, as it will be limited to the styles
	// present in the data provided.
	//
	// Since: 1.0
	FontSource bellui.Resource

	rotation float32 // rotation in degrees, applied around text center

	// measureMemo holds the last driver measurement (see MinSizeWithBaseline),
	// valid once measured is set. Guarded by measureMu so concurrent MinSize
	// reads stay race-free (MinSize was a pure read before the memo and callers
	// may treat it as one). Held inline rather than behind a pointer: a fresh
	// memo per measurement was a quarter of a labels frame's garbage (#492).
	measureMu   sync.Mutex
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
	gen := cache.ThemeCacheGeneration()
	t.measureMu.Lock()
	if m := &t.measureMemo; t.measured && m.gen == gen &&
		m.text == t.Text && m.textSize == t.TextSize &&
		m.style == t.TextStyle && m.source == t.FontSource {
		size, base := m.size, m.baseline
		t.measureMu.Unlock()
		return size, base
	}
	t.measureMu.Unlock()

	size, base := bellui.MeasureTextFull(t.Text, t.TextSize, t.TextStyle, t.FontSource)
	t.measureMu.Lock()
	t.measureMemo = textMeasureMemo{
		text: t.Text, textSize: t.TextSize, style: t.TextStyle, source: t.FontSource,
		gen: gen, size: size, baseline: base, seq: t.measureMemo.seq + 1,
	}
	t.measured = true
	t.measureMu.Unlock()
	return size, base
}

// noteDrawn drops the heights that counted on t's size if t was measured since it
// was last drawn, or would now measure as another text. It measures nothing.
func (t *Text) noteDrawn(core.CanvasObject) {
	t.measureMu.Lock()
	m := &t.measureMemo
	same := !t.measured || m.text == t.Text && m.textSize == t.TextSize && m.style == t.TextStyle && m.source == t.FontSource
	changed := !same || m.seq != t.drawnSeq
	t.drawnSeq = m.seq
	if !same {
		t.drawnSeq++ // as it will be once measured
	}
	t.measureMu.Unlock()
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
	t.rotation = degrees
	Refresh(t)
}

// Rotation returns the rotation angle in degrees set by [SetRotation].
// If the transform was set directly via [SetTransform], this returns 0.
func (t *Text) Rotation() float32 {
	return t.rotation
}

// Transform returns the local affine transform. When a rotation has been set
// via [SetRotation], the transform is computed lazily from the current text
// size so the rotation center stays correct as text content changes.
func (t *Text) Transform() geo.Matrix {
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
	rotated := t.rotation != 0
	t.rotation = 0
	t.baseObject.SetTransform(m)
	if rotated {
		// The matrix kept may be the same, but the text drew rotated.
		paintgen.Changed()
		wantFrame(&t.node)
	}
}

// NewText returns a new Text implementation
func NewText(text string, color color.Color) *Text {
	return &Text{
		Color:    color,
		Text:     text,
		TextSize: theme.TextSize(),
	}
}
