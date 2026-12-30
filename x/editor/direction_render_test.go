package editor_test

import (
	"slices"
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/x/editor/v2"
	"github.com/belluikit/bellui/x/editor/v2/highlight/starlark"
)

type drawnText struct {
	txt *canvas.Text
	at  geo.Position
}

// drawnTexts collects the visible, non-transparent text objects under o,
// with their positions on the canvas.
func drawnTexts(t *testing.T, o core.CanvasObject, at geo.Position, out *[]drawnText) {
	if o == nil || !o.Visible() {
		return
	}
	at = at.Add(o.Position())
	switch v := o.(type) {
	case *canvas.Text:
		if _, _, _, a := v.Color().RGBA(); a > 0 && v.Text() != "" {
			*out = append(*out, drawnText{v, at})
		}
	case *bellui.Container:
		for _, k := range v.Objects() {
			drawnTexts(t, k, at, out)
		}
	case core.Widget:
		for _, k := range test.TempWidgetRenderer(t, v).Objects() {
			drawnTexts(t, k, at, out)
		}
	}
}

// drawnLine reads a one-line editor's text as it is drawn: its pieces left
// to right, a right-to-left piece's letters reversed.
func drawnLine(t *testing.T, w bellui.Window) string {
	t.Helper()
	var texts []drawnText
	drawnTexts(t, w.Canvas().Content(), geo.Position{}, &texts)
	require.NotEmpty(t, texts, "no text drawn")
	sort.SliceStable(texts, func(a, b int) bool { return texts[a].at.X < texts[b].at.X })
	got := ""
	for _, d := range texts {
		r := []rune(d.txt.Text())
		if d.txt.TextStyle().Direction == bellui.TextDirectionRTL {
			slices.Reverse(r)
		}
		got += string(r)
	}
	return got
}

// A Starlark string or comment written in Arabic reads right to left with
// its punctuation at its own end, and the code around it stays where it is
// (#1760): the highlighter makes each string, and each comment's text, a bidi
// isolate. A comment's marker stays where the code puts it. This reads the row
// as the editor draws it.
func TestEditor_ArabicStringsAndCommentsRead(t *testing.T) {
	test.NewTempApp(t).Settings().SetTheme(theme.DefaultTheme())
	for _, tc := range []struct{ line, want string }{
		{`f("مرحبا ", 2)`, `f(" ابحرم", 2)`},
		{`x = "مرحبا!" + y`, `x = "!ابحرم" + y`},
		// The marker stays on the left, as code; only the comment's text
		// is isolated.
		{`# تحية!`, `# !ةيحت`},
		{`name = "Ada"  # الاسم`, `name = "Ada"  # مسالا`},
	} {
		e := editor.NewEditor()
		e.SetGutter(nil)
		e.SetHighlighter(starlark.New())
		e.SetText(tc.line)
		w := test.NewTempWindow(t, e)
		w.Resize(geo.NewSize(420, 120))
		// The line number comes first, then the code.
		assert.Equal(t, "1"+tc.want, drawnLine(t, w), "%s, as drawn", tc.line)
	}
}
