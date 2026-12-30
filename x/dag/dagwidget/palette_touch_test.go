//go:build (ci || android || ios || mobile) && !wasm

// The palette's Scroll is Draggable only where bellui's scroller_mobile.go is
// built, and these tests are about which Draggable a touch drag reaches.

package dagwidget

import (
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/test/touch"

	"github.com/belluikit/bellui/x/dag/v2/dag"
)

// paletteBeside lays out a palette of twenty entries, 300 high so it scrolls,
// to the left of an empty canvas, and returns a touchscreen over both.
func paletteBeside(t *testing.T) (*DAGCanvas, *Palette, *container.Scroll, *touch.Screen) {
	t.Helper()
	test.NewTempApp(t)
	reg := dag.NewRegistry()
	for i := range 20 {
		reg.MustRegister(&dag.Component{
			ID: "step" + strconv.Itoa(i), Name: "Step " + strconv.Itoa(i), Category: "Steps",
			Outputs: []dag.PortDef{{Name: "out", Direction: dag.PortOutput}},
		})
	}
	c := NewDAGCanvas(dag.NewGraph("test", "Test"))
	c.capabilities = AllCapabilities()
	p := NewPalette(reg, c)
	page := container.NewBorder(nil, nil, p, nil, c)
	w := test.NewTempWindow(t, page)
	w.SetPadded(false)
	w.Resize(geo.NewSize(800, 300))

	scroll, ok := test.TempWidgetRenderer(t, p).Objects()[0].(*container.Scroll)
	require.True(t, ok, "the palette's renderer holds its scroll")
	require.Greater(t, p.content.MinSize().Height, p.Size().Height+100, "the palette scrolls")

	return c, p, scroll, touch.NewScreen(w.Canvas())
}

// A swipe that starts on a palette entry scrolls the palette and adds no node
// (bellui#1296). Before, the entry took every touch drag, so a finger on an
// entry could not scroll the palette.
func TestPalette_SwipeOnEntryScrollsThePalette(t *testing.T) {
	c, _, scroll, screen := paletteBeside(t)
	on := geo.NewPos(100, 150)

	screen.Swipe(1, on, on.SubtractXY(0, 60))
	assert.Equal(t, float32(60), scroll.Offset().Y, "the palette scrolled under a swipe that started on an entry")
	assert.Empty(t, c.graph.Nodes, "the swipe added no node")
}

// A long-press then a drag on an entry drags it out: released over the
// canvas, it adds the node there, and the palette does not scroll.
func TestPalette_LongPressThenDragDragsTheEntryOut(t *testing.T) {
	c, p, scroll, screen := paletteBeside(t)
	on := geo.NewPos(100, 150)

	screen.Down(1, on)
	require.Eventually(t, func() (held bool) {
		bellui.DoAndWait(func() {
			for _, o := range p.content.Objects() {
				if item, ok := o.(*paletteItem); ok && item.held {
					held = true
				}
			}
		})
		return held
	}, 5*time.Second, 5*time.Millisecond, "no long-press fired on the entry: it is not LongPressable")
	to := geo.NewPos(500, 150)
	for i := 1; i <= 10; i++ {
		f := float32(i) / 10
		screen.Move(1, geo.NewPos(on.X+(to.X-on.X)*f, on.Y+(to.Y-on.Y)*f))
	}
	screen.Up(1, to)
	assert.Zero(t, scroll.Offset().Y, "the drag after the long-press did not scroll the palette")
	assert.Len(t, c.graph.Nodes, 1, "the entry dropped on the canvas added its node")
}
