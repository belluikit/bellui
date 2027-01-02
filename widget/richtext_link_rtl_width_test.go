package widget

import (
	"testing"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRichText_RTLRowWithLink_WidthIncludesBox(t *testing.T) {
	lang.SetLocaleForTests(t, "en-US")
	test.NewTempApp(t)

	rich := newRTLLinkRichText(t)
	textSize := rich.Theme().Size(theme.SizeNameText)
	boxW := linkBoxWidth(t, rich)
	require.Greater(t, boxW, float32(0))

	textW := bellui.MeasureText("مرحبا", textSize, bellui.TextStyle{}).Width
	assert.InDelta(t, textW+boxW, rich.rowWidth(0, textSize), 1.0,
		"row width must be the RTL text plus the link box")
}
