package widget

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/driver/mobile"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/test"
)

// A touch position is entry-relative, so caret placement must translate it by
// the internal scroll offset — the touch mirror of MouseDown (pre-rebrand tracker #758).
func TestEntry_TouchDown_ScrolledCaretPlacement(t *testing.T) {
	test.NewTempApp(t)
	e := NewMultiLineEntry()
	w := test.NewTempWindow(t, e)
	w.Resize(geo.NewSize(120, 60))
	e.SetText("a\nb\nc\nd\ne\nf\ng\nh\ni\nj")
	require.NotNil(t, e.scroller, "a multi-line entry has an internal scroll")

	pos := geo.NewPos(10, 10)
	e.TouchDown(&mobile.TouchEvent{PointEvent: event.PointEvent{Position: pos}})
	unscrolledRow := e.cursorRow

	stride := e.CaretRect(1, 0).Pos.Y - e.CaretRect(0, 0).Pos.Y
	require.Positive(t, stride)
	widget.StoreScrollOffset(e.scroller, geo.NewPos(0, 3*stride))
	e.TouchDown(&mobile.TouchEvent{PointEvent: event.PointEvent{Position: pos}})

	assert.Equal(t, unscrolledRow+3, e.cursorRow, "touch in a scrolled entry maps through the scroll offset")
}
