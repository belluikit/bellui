package widget

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/geo"
)

// Wrapping a paragraph measures an amount of text that grows with the
// paragraph's length, not with its square (#2364).
func TestLineBounds_LongParagraphMeasuresInProportion(t *testing.T) {
	measured := 0
	tenWide := func(text []rune) geo.Size {
		measured += len(text)
		return geo.NewSize(float32(len(text))*10, 20)
	}
	wrapped := func(wrap bellui.TextWrap, words int) ([]rowBoundary, int) {
		measured = 0
		seg := &TextSegment{Text: strings.Repeat("word ", words)}
		rows, _ := lineBounds(seg, wrap, bellui.TextTruncateOff, 400, geo.NewSize(400, 1e9), tenWide)
		return rows, measured
	}

	for name, wrap := range map[string]bellui.TextWrap{"word": bellui.TextWrapWord, "break": bellui.TextWrapBreak} {
		t.Run(name, func(t *testing.T) {
			short, shortCost := wrapped(wrap, 1000)
			long, longCost := wrapped(wrap, 8000)
			assert.InDelta(t, 8*len(short), len(long), 8)
			assert.Less(t, longCost, 10*shortCost, "8 times the text")
			for _, row := range long {
				assert.LessOrEqual(t, row.end-row.begin, 40, "a row wider than the space")
			}
		})
	}
}

// A text that is only wider than the row where it is cut may still fit whole,
// so measureForRow goes on until it is clearly wider.
func TestMeasureForRow(t *testing.T) {
	text := []rune(strings.Repeat("x", 1000))
	width := func(perRune float32) func([]rune) geo.Size {
		return func(text []rune) geo.Size { return geo.NewSize(float32(len(text))*perRune, 20) }
	}

	end, size := measureForRow(text, 0, len(text), 100, 300, width(10))
	assert.Equal(t, 64, end)
	assert.Equal(t, float32(640), size.Width)

	end, _ = measureForRow(text, 0, len(text), 100, 600, width(10))
	assert.Equal(t, 128, end, "640 is not clearly wider than 600")

	end, size = measureForRow(text, 0, len(text), 100, 20000, width(10))
	assert.Equal(t, len(text), end, "all of it fits")
	assert.Equal(t, float32(10000), size.Width)
}
