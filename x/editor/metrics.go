package editor

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/theme"
)

// editorTextSize returns the current theme text size.
func editorTextSize() float32 {
	return theme.TextSize()
}

// editorCharHeight returns the height of a single character in the monospace
// font of w at the current theme text size. Used as a fallback before the Entry's
// RowMetrics are available.
func editorCharHeight(w core.CanvasObject) float32 {
	return theme.MeasureTextForWidget("M", editorTextSize(), bellui.TextStyle{Monospace: true}, w).Height
}
