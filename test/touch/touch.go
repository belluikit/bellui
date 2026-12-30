// Package touch is a touchscreen for tests. What a finger does goes through the
// code the mobile and embedded drivers handle touches with, so a test sees which
// widget gets a drag, a tap or a hold on a real touchscreen.
//
// The functions of package test, such as [test.Drag], call the widget they find
// directly, and ask no [event.DragClaimer].
package touch

import (
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/driver/common"
)

// Screen is a touchscreen over a canvas. Each finger has a number of the test's
// choosing. Positions are on the canvas.
//
// A released drag ends where the finger left it: it doesn't coast on. Nor do
// two fingers scroll, or a finger scroll what is no [event.Draggable]. A Scroll
// is one only in builds for a phone or tablet, or with the ci tag.
//
// Since: 2.0
type Screen struct {
	h common.TouchHandler
}

// NewScreen returns a touchscreen over c.
//
// Since: 2.0
func NewScreen(c core.Canvas) *Screen {
	s := &Screen{}
	s.h.InitTouchHandler(finder{c})
	s.h.LongPressCallback = func(w event.LongPressable, e *event.PointEvent) { w.LongPressed(e) }
	return s
}

// Down puts a finger on the screen.
func (s *Screen) Down(finger int, pos geo.Position) { s.h.TapDown(pos, finger) }

// Move moves a finger that is down to pos, in one step.
func (s *Screen) Move(finger int, pos geo.Position) {
	s.h.TapMove(pos, finger, func(w event.Draggable, e *event.DragEvent) { w.Dragged(e) })
}

// Up lifts a finger at pos. If it didn't move, that is a tap, or the end of a
// hold.
func (s *Screen) Up(finger int, pos geo.Position) {
	s.h.TapUp(pos, finger,
		func(w event.Tappable, e *event.PointEvent) { w.Tapped(e) },
		func(w event.SecondaryTappable, e *event.PointEvent) { w.TappedSecondary(e) },
		func(w event.LongPressable, e *event.PointEvent) { w.LongPressed(e) },
		func(w event.DoubleTappable, e *event.PointEvent) { w.DoubleTapped(e) },
		func(w event.Draggable, _ *event.DragEvent) { w.DragEnd() })
}

// Swipe drags a finger from one point to another in ten steps, and lifts it.
func (s *Screen) Swipe(finger int, from, to geo.Position) {
	const steps = 10
	s.Down(finger, from)
	for i := 1; i <= steps; i++ {
		f := float32(i) / steps
		s.Move(finger, geo.NewPos(from.X+(to.X-from.X)*f, from.Y+(to.Y-from.Y)*f))
	}
	s.Up(finger, to)
}

// finder finds objects on a canvas as the drivers do.
type finder struct{ c core.Canvas }

func (f finder) FindObjectAtPositionMatching(pos geo.Position, matches func(core.CanvasObject) bool) (core.CanvasObject, geo.Position, int) {
	return driver.FindObjectAtPositionMatching(pos, matches, f.c.Overlays().List(), nil, f.c.Content())
}

func (f finder) FindEnabledObjectAtPositionMatching(pos geo.Position, matches func(core.CanvasObject) bool) (core.CanvasObject, geo.Position, int, bool) {
	return driver.FindEnabledObjectAtPositionMatching(pos, matches, f.c.Overlays().List(), nil, f.c.Content())
}

func (f finder) CanvasForTouch() core.Canvas { return f.c }
