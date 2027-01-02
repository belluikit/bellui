package painter_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/internal/painter"
)

// This Khmer syllable crashed the text shaper before typesetting v0.5.1, with
// the Khmer font macOS has. Other systems use other fonts, which did not.
func TestRenderedTextSize_KhmerDoesNotPanic(t *testing.T) {
	size, _ := painter.RenderedTextSize("\u1780\u17c4\u17c7", 14, bellui.TextStyle{}, nil)
	assert.Positive(t, size.Height)
}
