package widget

import (
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/theme"
)

// rowMeasure is what the size of a text's rows depends on beside the text and
// its width.
type rowMeasure struct {
	generation uint64 // of the fonts and the app's theme
	// The sizes, and which override, for its fonts: one around the text can change
	// them with no change of the app's theme (#2173, #2174).
	scope                           string
	innerPad, lineSpacing, textSize float32
}

func (t *RichText) rowMeasure() rowMeasure {
	th := t.Theme()
	return rowMeasure{
		generation:  cache.AppThemeGeneration(),
		scope:       cache.WidgetScopeID(t),
		innerPad:    th.Size(theme.SizeNameInnerPadding),
		lineSpacing: th.Size(theme.SizeNameLineSpacing),
		textSize:    th.Size(theme.SizeNameText),
	}
}

// checkRowMeasure drops the rows, and all that was worked out from them, if they
// were measured for another theme (#2173). The content is the same then, so the
// incremental rebuild would find nothing to do and is told to forget too.
func (t *RichText) checkRowMeasure() {
	now := t.rowMeasure()
	if t.rowBoundsMeasure == now {
		return
	}
	t.rowBoundsMeasure = now
	t.rowBoundsVersion++
	t.denseIncr = nil
	t.bidiPlace = nil
}
