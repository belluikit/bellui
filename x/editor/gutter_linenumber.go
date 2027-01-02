package editor

import (
	"fmt"
	"strings"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/theme"
)

// LineNumberGutter renders line numbers in the gutter area.
// It implements [GutterProvider].
type LineNumberGutter struct {
	gutterOwner
	minDigits int // 0 = the default, 3
}

// NewLineNumberGutter creates a line number gutter with default settings.
func NewLineNumberGutter() *LineNumberGutter {
	return &LineNumberGutter{}
}

// MinDigits returns the least number of digits there is room for. 0 is the
// default, 3.
func (g *LineNumberGutter) MinDigits() int { return g.minDigits }

// SetMinDigits sets the least number of digits there is room for. 0 is the
// default, 3.
func (g *LineNumberGutter) SetMinDigits(digits int) {
	if g.minDigits == digits {
		return
	}
	g.minDigits = digits
	g.redraw()
}

// GutterColumn implements [GutterColumnProvider]: line numbers sit between the
// markers and the fold control.
func (g *LineNumberGutter) GutterColumn() GutterColumn { return GutterColumnLineNumber }

// Width implements [GutterProvider].
func (g *LineNumberGutter) Width(totalRows int, textSize float32) float32 {
	least := g.minDigits
	if least <= 0 {
		least = 3
	}
	digits := max(least, len(fmt.Sprint(totalRows)))
	// Measure digit string plus trailing space for padding.
	var in core.CanvasObject
	if g.editor != nil {
		in = g.editor
	}
	measured := theme.MeasureTextForWidget(
		strings.Repeat("0", digits)+" ",
		textSize,
		bellui.TextStyle{Monospace: true},
		in,
	)
	return measured.Width
}

// Render implements [GutterProvider]. line is 1-based.
func (g *LineNumberGutter) Render(line int, size geo.Size, textSize float32) []core.CanvasObject {
	num := canvas.NewText(fmt.Sprintf("%d", line), themeColor(ColorNameGutterText))
	num.SetTextSize(textSize)
	num.SetTextStyle(bellui.TextStyle{Monospace: true})
	num.SetAlignment(bellui.TextAlignTrailing)
	num.Resize(size)
	return []core.CanvasObject{num}
}
