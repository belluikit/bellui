package editor

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
)

// Code reads left to right in a right-to-left app (#1760): brackets are not
// mirrored, tokens keep their order and the gutter stays on the left. The
// editor draws exactly what it draws left to right. The find bar keeps the
// app's direction.
func TestEditor_CodeStaysLeftToRight(t *testing.T) {
	test.NewTempApp(t).Settings().SetTheme(theme.DefaultTheme())
	const src = "def greet(name):\n    # تحية!\n    return {\"n\": [1, 2]}\n"

	capture := func(dir bellui.Direction) (image.Image, *Editor) {
		e := NewEditor()
		e.SetGutter(NewLineNumberGutter())
		e.SetText(src)
		w := test.NewTempWindow(t, container.NewDirectionScope(e, dir))
		w.Resize(geo.NewSize(420, 160))
		return w.Canvas().Capture(), e
	}
	ltr, _ := capture(bellui.DirectionLTR)
	rtl, e := capture(bellui.DirectionRTL)
	assert.Equal(t, ltr.Bounds(), rtl.Bounds())
	diff := 0
	for y := ltr.Bounds().Min.Y; y < ltr.Bounds().Max.Y; y++ {
		for x := ltr.Bounds().Min.X; x < ltr.Bounds().Max.X; x++ {
			if ltr.At(x, y) != rtl.At(x, y) {
				diff++
			}
		}
	}
	assert.Zero(t, diff, "pixels that differ between the left-to-right and right-to-left editor")

	e.ShowFind()
	assert.Equal(t, bellui.DirectionRTL, container.DirectionOf(e.find.Content()), "the find bar follows the app")
	assert.Equal(t, bellui.DirectionLTR, container.DirectionOf(e.entry), "the code does not")
}

// dirHighlighter colours its line as one run with a direction.
type dirHighlighter struct{ dir bellui.TextDirection }

func (h dirHighlighter) Highlight(line string, state int) ([]StyleRun, int) {
	return []StyleRun{{Text: line, ColorName: ColorNameSyntaxString, Direction: h.dir}}, state
}

// The editor hands a run's Direction to the text widget, which makes the run a
// bidi isolate (#1760).
func TestEditor_PassesRunDirection(t *testing.T) {
	test.NewTempApp(t)
	e := NewEditor()
	e.SetHighlighter(dirHighlighter{bellui.TextDirectionFirstStrong})
	e.SetText(`"مرحبا"`)
	test.NewTempWindow(t, e) // the highlighter is wired when the editor first renders
	runs, _ := e.entry.LineHighlighter()(`"مرحبا"`, 0)
	if assert.Len(t, runs, 1) {
		assert.Equal(t, bellui.TextDirectionFirstStrong, runs[0].Direction)
	}
}
