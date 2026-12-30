//go:build ci || android || ios || mobile

package widget

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
)

// An inert Scroll, the one inside a disabled List or tree (#1215), refuses
// the user's scrolling: the wheel, a touch drag of the content, and a tap or
// drag on its bar. It swallows a wheel scroll and claims a touch drag, so the
// scroll around it does not move either (#1251). A scroll from code still
// moves it.
func TestScroll_Inert(t *testing.T) {
	content := canvas.NewRectangle(nil)
	content.SetMinSize(geo.NewSize(100, 1000))
	s := NewVScroll(content)
	inert := true
	s.inert = func() bool { return inert }
	s.Resize(geo.NewSize(100, 100))
	r := cache.Renderer(s).(*scrollContainerRenderer)
	r.Layout(s.Size())
	moved := 0
	s.onScrolled = func(geo.Position) { moved++ }
	bar := r.vertArea

	s.Scrolled(&event.ScrollEvent{Scrolled: geo.Delta{DY: -50}})
	assert.True(t, s.TryScrolled(&event.ScrollEvent{Scrolled: geo.Delta{DY: -50}}), "an inert scroll left a scroll to the scroll around it")
	s.Dragged(&event.DragEvent{Dragged: geo.Delta{DY: -50}})
	assert.True(t, s.ClaimsDrag(geo.Delta{DY: -50}), "an inert scroll left a touch drag to the scroll around it")
	assert.False(t, s.DragMomentum())
	bar.Tapped(&event.PointEvent{Position: geo.NewPos(5, 90)})
	bar.Dragged(&event.DragEvent{PointEvent: event.PointEvent{Position: geo.NewPos(5, 90)}})
	bar.bar.Dragged(&event.DragEvent{Dragged: geo.Delta{DY: 50}})
	bar.HoverIn(nil)
	assert.False(t, bar.isMouseIn, "an inert scroll's bar took a hover")
	assert.Zero(t, s.offset.Y, "an inert scroll moved")
	assert.Zero(t, moved, "OnScrolled fired")

	s.ScrollToOffset(geo.NewPos(0, 50))
	assert.Equal(t, float32(50), s.offset.Y, "a scroll from code did not move an inert scroll")

	inert = false
	s.Scrolled(&event.ScrollEvent{Scrolled: geo.Delta{DY: -50}})
	assert.Equal(t, float32(100), s.offset.Y, "a live scroll did not take the wheel")
	bar.Tapped(&event.PointEvent{Position: geo.NewPos(5, 95)})
	assert.Greater(t, s.offset.Y, float32(100), "a live scroll's bar did not take a tap")
}
