package widget

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
)

// The two pop-ups measured one status bar off on a phone (#1555, pixel143):
// one placed from AbsolutePositionForPoint, one from an event's
// AbsolutePosition. The test canvas's interactive area starts at (2,3), as a
// phone's starts below its status bar, so each would be off by exactly that.

// A slider's value bubble sits just above its thumb, where the thumb is drawn
// on the canvas. It sat one status bar too high.
func TestSlider_ValueIndicatorSitsAboveTheThumbOnTheCanvas(t *testing.T) {
	test.NewTempApp(t)
	s := NewSlider(0, 100)
	s.ShowValueIndicator = true
	s.SetValue(50)
	w := test.NewTempWindow(t, &bellui.Container{Layout: layout.NewVBoxLayout(), Objects: []core.CanvasObject{NewLabel("above"), s}})
	w.Resize(geo.NewSize(300, 200))
	c := w.Canvas()
	inset, _ := c.InteractiveArea()
	require.NotZero(t, inset, "the test canvas has no inset, so this proves nothing")

	s.Dragged(&event.DragEvent{PointEvent: event.PointEvent{Position: s.CursorPosition()}})
	require.NotNil(t, s.valueIndicator, "the drag showed no bubble")

	// Where the thumb is on the canvas, from the drawn tree rather than the
	// API under test.
	at, _, _, ok := driver.GeometryForObject(c, s)
	require.True(t, ok)
	thumb := at.Add(s.CursorPosition())
	bubble := s.valueIndicatorContent
	bottom := bubble.Position().Y + bubble.Size().Height
	assert.InDelta(t, thumb.Y-s.Theme().Size(theme.SizeNamePadding)*2, bottom, 0.01,
		"the bubble's bottom is two paddings above the thumb")
}

// A selectable label's Copy menu opens where the press was, as the event
// reports it. It opened one status bar below.
func TestSelectable_CopyMenuOpensAtThePress(t *testing.T) {
	test.NewTempApp(t)
	l := NewLabel("press and hold")
	l.Selectable = true
	w := test.NewTempWindow(t, &bellui.Container{Layout: layout.NewVBoxLayout(), Objects: []core.CanvasObject{NewLabel("above"), l}})
	w.Resize(geo.NewSize(300, 200))
	c := w.Canvas()
	inset, _ := c.InteractiveArea()
	require.NotZero(t, inset, "the test canvas has no inset, so this proves nothing")

	at, _, _, ok := driver.GeometryForObject(c, l)
	require.True(t, ok)
	local := geo.NewPos(10, 5)
	l.selection.TappedSecondary(&event.PointEvent{Position: local, AbsolutePosition: at.Add(local)})

	overlay := c.Overlays().Top()
	require.NotNil(t, overlay, "no menu opened")
	var p *PopUpMenu
	for _, o := range test.LaidOutObjects(overlay) {
		if m, ok := o.(*PopUpMenu); ok {
			p = m
		}
	}
	require.NotNil(t, p, "the overlay holds no pop-up menu")
	assert.Equal(t, at.Add(local), overlay.Position().Add(p.Position()), "the menu's corner is where the press was")
}
