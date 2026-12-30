package widget

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/uidir"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/test"
)

// refreshIn refreshes rt with s ambient, as BaseWidget.Refresh does in the
// directions rt sits in, and returns the x of the text it draws.
func refreshIn(t *testing.T, rt *RichText, s uidir.Scope) float32 {
	t.Helper()
	uidir.PushScope(s)
	defer uidir.PopScope(s)
	rt.Refresh()
	r := cache.Renderer(rt)
	for _, o := range r.Objects() {
		if txt, ok := o.(*canvas.Text); ok && txt.Text() != "" {
			return txt.Position().X
		}
	}
	require.Fail(t, "the RichText draws no text")
	return 0
}

// A RichText's rows record each paragraph's direction. Text whose own
// direction is automatic takes the one in effect where it is refreshed, so
// the rows are built again when that changes, as they are for a new width:
// a dialog title laid out before the dialog was given
// TextDirectionFirstStrong, and refreshed at the same width, kept its
// left-to-right alignment (#1744).
func TestRichText_RowsFollowTheTextDirectionInEffect(t *testing.T) {
	test.NewTempApp(t)
	lang.SetLocaleForTests(t, "en-US")
	rt := NewRichTextWithText("مرحبا")
	rt.Resize(geo.NewSize(200, 40))

	ltr := uidir.Scope{Dir: bellui.DirectionLTR}
	firstStrong := uidir.Scope{Dir: bellui.DirectionLTR, Text: bellui.TextDirectionFirstStrong}
	before := refreshIn(t, rt, ltr)
	assert.Less(t, before, float32(50), "left to right, the text starts at the left")

	after := refreshIn(t, rt, firstStrong)
	assert.Greater(t, after, float32(100), "first-strong, Arabic text starts at the right, at the same width")

	assert.InDelta(t, before, refreshIn(t, rt, ltr), 0.5, "and back")
}
