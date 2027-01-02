package container_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

type wideFontTheme struct{ bellui.Theme }

func (wideFontTheme) Font(bellui.TextStyle) bellui.Resource { return theme.DefaultTextMonospaceFont() }

// measuringWidget measures text with the public function, which knows no object.
type measuringWidget struct {
	widget.BaseWidget
	measure func()
}

func (m *measuringWidget) CreateRenderer() core.WidgetRenderer {
	return widget.NewRenderer().MinSizeFunc(func() geo.Size {
		m.measure()
		return geo.NewSize(10, 10)
	}).Build()
}

// The app's text has the app's font also when a widget in a ThemeOverride is the first to
// measure text in its style (#2376).
func TestThemeOverride_KeepsTheAppsFont(t *testing.T) {
	semibold := bellui.WeightSemiBold
	for name, style := range map[string]bellui.TextStyle{
		"plain": {}, "bold": {Bold: true}, "semibold": {Weight: &semibold}, "symbol": {Symbol: true},
	} {
		t.Run(name, func(t *testing.T) {
			const text = "iiiiii"
			test.NewTempApp(t)
			want := bellui.MeasureText(text, 20, style)

			test.NewTempApp(t) // without the fonts of the first
			test.ApplyTheme(t, test.NewTheme())
			test.ApplyTheme(t, test.Theme())
			plain := canvas.NewText(text, nil)
			plain.SetTextSize(20)
			plain.SetTextStyle(style)
			inside := &measuringWidget{}
			inside.ExtendBaseWidget(inside)
			ambient := false
			inside.measure = func() {
				_, over := theme.Current().(wideFontTheme)
				ambient = ambient || over
				bellui.MeasureText(text, 20, style)
			}
			w := test.NewTempWindow(t, container.NewVBox(container.NewThemeOverride(inside, wideFontTheme{test.Theme()}), plain))
			test.Frame(w.Canvas())
			assert.True(t, ambient, "the override was not the current theme, so this tests nothing")
			assert.Equal(t, want, plain.MinSize())
		})
	}
}
