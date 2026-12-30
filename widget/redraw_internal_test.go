package widget

import (
	"image/color"
	"strings"
	"testing"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestRichText_HeadingsAfterAChange pins that a screen reader that asks for the
// headings right after a change gets the new ones: the question brings the text
// up to date, and does not wait for itself.
func TestRichText_HeadingsAfterAChange(t *testing.T) {
	test.NewTempApp(t)
	rt := NewRichText(&TextSegment{Text: "One", Style: RichTextStyleHeading})
	w := test.NewTempWindow(t, rt)
	w.Resize(geo.NewSize(300, 300))
	require.Len(t, rt.AccessibleVirtualNodes(), 1)

	rt.segments = append(rt.segments, &TextSegment{Text: "Two", Style: RichTextStyleHeading})
	rt.Refresh()
	nodes := rt.AccessibleVirtualNodes()
	require.Len(t, nodes, 2)
	assert.Equal(t, "Two", nodes[1].Label)
	assert.Equal(t, core.RoleHeading, nodes[1].Role)
	assert.Greater(t, nodes[1].Pos.Y, nodes[0].Pos.Y)
}

// TestEntry_FocusLeavesTheScroll pins that an entry that gets or loses the focus
// stays scrolled where the user put it, though its cursor is out of sight.
func TestEntry_FocusLeavesTheScroll(t *testing.T) {
	test.NewTempApp(t)
	e := NewMultiLineEntry()
	e.SetText(strings.Repeat("line\n", 60))
	w := test.NewTempWindow(t, e)
	w.Resize(geo.NewSize(200, 120))
	test.Frame(w.Canvas())

	for _, step := range []func(){func() { w.Canvas().Focus(e) }, w.Canvas().Unfocus} {
		e.scroller.ScrollToBottom()
		at := e.scroller.Offset()
		require.NotZero(t, at.Y)
		step()
		test.Frame(w.Canvas())
		assert.Equal(t, at, e.scroller.Offset())
	}
}

// asWide is a widget as wide as it is told to be.
type asWide struct {
	BaseWidget
	width float32
}

func (w *asWide) CreateRenderer() core.WidgetRenderer {
	return asWideRenderer{NewSimpleRenderer(canvas.NewRectangle(color.Black)), w}
}

type asWideRenderer struct {
	core.WidgetRenderer
	w *asWide
}

func (r asWideRenderer) MinSize() geo.Size { return geo.NewSize(r.w.width, 10) }

// TestRepaint_ReportsAChangedSize pins that a Repaint which changes a size is
// reported, as the widget would keep its old one, and that a Refresh is not.
func TestRepaint_ReportsAChangedSize(t *testing.T) {
	if !paintPanics {
		t.Skip("reported by a panic under the ci tag only")
	}
	test.NewTempApp(t)
	w := &asWide{width: 10}
	w.ExtendBaseWidget(w)
	c := test.NewTempWindow(t, w).Canvas()
	test.Frame(c)
	w.MinSize()

	w.Repaint()
	assert.NotPanics(t, func() { test.Frame(c) }, "the same size")

	w.width = 30
	w.Refresh()
	assert.NotPanics(t, func() { test.Frame(c) }, "a Refresh may change it")

	w.MinSize()
	w.width = 50
	w.Repaint()
	assert.PanicsWithValue(t, "bellui: Repaint of a *widget.asWide changed its smallest size from {30 10} to {50 10}: call Refresh for such a change",
		func() { test.Frame(c) })
}
