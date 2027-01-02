package dialog

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
)

type wideFontTheme struct{ bellui.Theme }

func (wideFontTheme) Font(bellui.TextStyle) bellui.Resource { return theme.DefaultTextMonospaceFont() }

// The number field has room for three digits in the font it is drawn in (#2319).
func TestColorChannelEntry_RoomInAnOverride(t *testing.T) {
	test.NewTempApp(t)
	e := newColorChannelEntry(newColorChannel("R", 0, 255, 0, func(int) {}))
	test.NewTempWindow(t, container.NewThemeOverride(e, wideFontTheme{test.Theme()}))
	digits := theme.MeasureTextForWidget("000", theme.TextSize(), bellui.TextStyle{}, e).Width
	require.Greater(t, digits, bellui.MeasureText("000", theme.TextSize(), bellui.TextStyle{}).Width)
	assert.InDelta(t, digits+theme.Padding()*6, e.MinSize().Width, 0.01)
}
