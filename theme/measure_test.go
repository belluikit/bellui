package theme_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
)

type wideFontTheme struct{ bellui.Theme }

func (wideFontTheme) Font(s bellui.TextStyle) bellui.Resource {
	if s.Bold {
		return theme.DefaultTextBoldFont()
	}
	return theme.DefaultTextMonospaceFont()
}

// MeasureTextForWidget gives the size a text is drawn in, in an override and outside one,
// also for a weight the theme has no font for and for letters its font lacks (#2319).
func TestMeasureTextForWidget(t *testing.T) {
	test.NewTempApp(t)
	semibold := bellui.WeightSemiBold
	wider := 0
	for _, text := range []string{"iiiiii", "Привет ✓", "漢字 😀"} {
		for _, style := range []bellui.TextStyle{{}, {Bold: true}, {Italic: true}, {Weight: &semibold}} {
			in, out := canvas.NewText(text, nil), canvas.NewText(text, nil)
			for _, x := range []*canvas.Text{in, out} {
				x.SetTextSize(20)
				x.SetTextStyle(style)
			}
			w := test.NewTempWindow(t, container.NewVBox(container.NewThemeOverride(in, wideFontTheme{test.Theme()}), out))
			test.Frame(w.Canvas())
			if in.MinSize().Width > out.MinSize().Width {
				wider++
			}
			assert.Equal(t, in.MinSize(), theme.MeasureTextForWidget(text, 20, style, in), "%q in the override", text)
			assert.Equal(t, out.MinSize(), theme.MeasureTextForWidget(text, 20, style, out), "%q outside it", text)
			assert.Equal(t, out.MinSize(), theme.MeasureTextForWidget(text, 20, style, nil), "%q with no widget", text)
		}
	}
	assert.Positive(t, wider, "the override changed nothing")
}
