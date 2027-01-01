package canvas

import (
	"image/color"
	"slices"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/same"
	"github.com/belluikit/bellui/v2/theme"
)

// Declare conformity with CanvasObject interface
var _ core.CanvasObject = (*StyledText)(nil)

// TextRun defines a run of text with its own styling properties.
// Fields left at their zero value inherit from the parent StyledText.
//
// Since: 1.0
type TextRun struct {
	Text       string           // The string content of this run
	Color      color.Color      // Color for this run; nil means use StyledText.Color
	TextSize   float32          // Font size for this run; 0 means use StyledText.TextSize
	TextStyle  bellui.TextStyle // Style for this run
	FontSource bellui.Resource  // Custom font resource; nil means use theme font
}

// StyledText describes multi-styled inline text in a Bellui canvas.
// Each run can have independent color, size, style, and font.
// This is a single-line primitive; use widget.RichText for wrapping.
//
// Since: 1.0
type StyledText struct {
	baseObject
	alignment bellui.TextAlign

	color    color.Color
	textSize float32
	runs     []TextRun
}

// Hide will set this text to not be visible.
func (st *StyledText) Hide() {
	st.baseObject.Hide()
	repaint(st)
}

// MinSize returns the minimum size of this styled text based on font sizes and content.
func (st *StyledText) MinSize() geo.Size {
	if len(st.runs) == 0 {
		return geo.Size{}
	}

	totalWidth := float32(0)
	maxHeight := float32(0)
	for _, run := range st.runs {
		if run.Text == "" {
			continue
		}
		size := run.TextSize
		if size == 0 {
			size = st.textSize
		}
		s, _ := cache.MeasureText(st, run.Text, size, run.TextStyle, run.FontSource)
		totalWidth += s.Width
		if s.Height > maxHeight {
			maxHeight = s.Height
		}
	}
	return geo.NewSize(totalWidth, maxHeight)
}

// HeightForWidth is the height of MinSize, at every width.
//
// Since: 2.0
func (st *StyledText) HeightForWidth(float32) float32 { return st.MinSize().Height }

// Move the styled text to a new position, relative to its parent / canvas.
func (st *StyledText) Move(pos geo.Position) {
	if st.Position() == pos {
		return
	}
	st.baseObject.Move(pos)
	repaint(st)
}

// Resize updates the size of this object.
func (st *StyledText) Resize(s geo.Size) {
	if s == st.Size() {
		return
	}
	st.baseObject.Resize(s)
	redraw(st)
}

// SetMinSize has no effect as the smallest size is based on font sizes and content.
func (st *StyledText) SetMinSize(geo.Size) {
	// no-op
}

// Refresh causes this styled text to be redrawn with its configured state.
func (st *StyledText) Refresh() {
	Refresh(st)
}

// NewStyledText returns a new StyledText with the given runs and default color.
//
// Since: 1.0
func NewStyledText(runs []TextRun, defaultColor color.Color) *StyledText {
	return &StyledText{
		color:    defaultColor,
		textSize: theme.TextSize(),
		runs:     runs,
	}
}

// noteDrawn does not measure, as that costs more than what it may save.
func (st *StyledText) noteDrawn(core.CanvasObject) { st.node.Changed() }

// Runs is the pieces of the text, each with a style of its own. It is a copy.
//
// Since: 2.0
func (st *StyledText) Runs() []TextRun {
	own.Check()
	return slices.Clone(st.runs)
}

// SetRuns changes [StyledText.Runs] and draws the shape again.
//
// Since: 2.0
func (st *StyledText) SetRuns(runs []TextRun) {
	own.Check()
	if slices.EqualFunc(st.runs, runs, sameRun) {
		return
	}
	st.runs = slices.Clone(runs)
	changed(&st.node, st)
}

// Color is the colour of the runs that have none.
//
// Since: 2.0
func (st *StyledText) Color() color.Color {
	own.Check()
	return st.color
}

// SetColor changes [StyledText.Color] and draws the shape again.
//
// Since: 2.0
func (st *StyledText) SetColor(clr color.Color) {
	own.Check()
	was := st.color
	st.color = clr
	if !sameColor(was, clr) {
		changed(&st.node, st)
	}
}

// TextSize is the size of the runs that have none.
//
// Since: 2.0
func (st *StyledText) TextSize() float32 {
	own.Check()
	return st.textSize
}

// SetTextSize changes [StyledText.TextSize] and draws the shape again.
//
// Since: 2.0
func (st *StyledText) SetTextSize(size float32) {
	own.Check()
	if st.textSize == size {
		return
	}
	st.textSize = size
	changed(&st.node, st)
}

// Alignment is where the text is in a shape that is wider than it.
//
// Since: 2.0
func (st *StyledText) Alignment() bellui.TextAlign {
	own.Check()
	return st.alignment
}

// SetAlignment changes [StyledText.Alignment] and draws the shape again.
//
// Since: 2.0
func (st *StyledText) SetAlignment(align bellui.TextAlign) {
	own.Check()
	if st.alignment == align {
		return
	}
	st.alignment = align
	changed(&st.node, st)
}

func sameRun(a, b TextRun) bool {
	return a.Text == b.Text && a.TextSize == b.TextSize && a.TextStyle == b.TextStyle &&
		sameColor(a.Color, b.Color) && same.Value(a.FontSource, b.FontSource)
}
