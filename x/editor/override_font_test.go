package editor

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
)

// wideFontTheme draws all text in a font that is wider than the app's.
type wideFontTheme struct{ bellui.Theme }

func (wideFontTheme) Font(bellui.TextStyle) bellui.Resource { return theme.DefaultTextBoldFont() }

// inWideFont shows o in a ThemeOverride with a wider font, and returns the texts that are
// drawn. test.LaidOutObjects makes new renderers, which are outside the override.
func inWideFont(t *testing.T, o core.CanvasObject) map[string]*canvas.Text {
	w := test.NewTempWindow(t, container.NewThemeOverride(o, wideFontTheme{test.Theme()}))
	w.Resize(geo.NewSize(500, 400))
	test.Frame(w.Canvas())
	texts := map[string]*canvas.Text{}
	var walk func(core.CanvasObject)
	walk = func(o core.CanvasObject) {
		if !o.Visible() {
			return
		}
		var in []core.CanvasObject
		switch o := o.(type) {
		case *canvas.Text:
			texts[o.Text()] = o
		case core.Widget:
			in = test.WidgetRenderer(o).Objects()
		case *bellui.Container:
			in = o.Objects()
		}
		for _, c := range in {
			walk(c)
		}
	}
	walk(w.Content())
	return texts
}

// The line numbers have room in a ThemeOverride with a wider monospace font (bellui#2319).
func TestThemeOverride_RoomForLineNumbers(t *testing.T) {
	test.NewTempApp(t)
	e := NewEditor()
	numbers := NewLineNumberGutter()
	e.SetGutter(numbers)
	e.SetText("one")
	size := theme.TextSize()
	narrow := numbers.Width(1, size)
	texts := inWideFont(t, e)
	require.NotNil(t, texts["1"])
	want := theme.MeasureTextForWidget("000 ", size, bellui.TextStyle{Monospace: true}, texts["1"]).Width
	assert.Equal(t, want, numbers.Width(1, size))
	assert.NotEqual(t, narrow, numbers.Width(1, size), "the font is no different, so this tests nothing")
}

// Until the text has been laid out, a line is as high as a letter in the font of the
// override.
func TestThemeOverride_LineHeightBeforeLayout(t *testing.T) {
	test.NewTempApp(t)
	g := newGutterWidget(NewLineNumberGutter())
	inWideFont(t, g)
	style := bellui.TextStyle{Monospace: true}
	want := theme.MeasureTextForWidget("M", theme.TextSize(), style, g).Height
	require.NotEqual(t, want, bellui.MeasureText("M", theme.TextSize(), style).Height, "the font is no different, so this tests nothing")
	assert.Equal(t, want, editorCharHeight(g))
}
