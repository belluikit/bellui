//go:build (ci || android || ios || mobile) && (!windows || !ci) && !wasm

// The Scroll is draggable only where internal/widget/scroller_mobile.go is
// built; on a plain desktop build dragging content does not scroll it, so this
// test carries that file's constraint (#537).

package mobile

import (
	"testing"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/widget"

	"github.com/stretchr/testify/assert"
)

func Test_canvas_Dragged(t *testing.T) {
	dragged := false
	var draggedObj event.Draggable
	scroll := container.NewScroll(widget.NewLabel("Hi\nHi\nHi"))
	c := newCanvas(bellui.CurrentDevice()).(*canvas)
	c.SetContent(scroll)
	c.Resize(geo.NewSize(40, 24))
	assert.Equal(t, float32(0), scroll.Offset().Y)

	// Drag over the content column, not the right edge: on touch the scrollbar
	// renders permanently at full width (~16px) and occupies the right of this
	// 40px-wide canvas, so a drag there would grab the bar instead of the
	// content we want to fling-scroll.
	// Upward first: a drag pushing against the top is left to whatever is
	// around the Scroll (event.DragClaimer, #662).
	// The first move goes TapDecideDistance, which is when a drag is
	// chosen (#1589).
	c.TapDown(geo.NewPos(10, 14), 0)
	c.TapMove(geo.NewPos(10, 3), 0, func(wid event.Draggable, ev *event.DragEvent) {
		wid.Dragged(ev)
		dragged = true
		draggedObj = wid
	})

	assert.True(t, dragged)
	assert.Equal(t, scroll, draggedObj)
	assert.Equal(t, geo.NewPos(0, 11), scroll.Offset())
	dragged = false
	c.TapMove(geo.NewPos(10, 9), 0, func(wid event.Draggable, ev *event.DragEvent) {
		wid.Dragged(ev)
		dragged = true
	})
	assert.True(t, dragged)
	assert.Equal(t, geo.NewPos(0, 5), scroll.Offset())
}
