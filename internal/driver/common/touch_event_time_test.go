package common

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
)

// A driver that hands the handler each touch with the platform's time
// (WithEventTime, #752) gets drag events stamped with it, and a released
// drag's momentum seed measured on it. Here the app stalled: every event,
// the release included, is handled at the same instant, while the platform
// saw the moves 10ms apart. Measured on that instant the finger never moved
// in time, so the seed was zero.
func TestTouchHandler_EventTimeStampsDragsAndSeed(t *testing.T) {
	for _, stamped := range []bool{true, false} {
		pad := newHoldPad()
		h := &TouchHandler{}
		h.InitTouchHandler(&placedFinder{objects: []core.CanvasObject{pad}})
		h.ScrollCallback = func(geo.Position, geo.Delta) {}
		handled := time.Unix(1000, 0).Add(time.Second)
		h.SetClock(func() time.Time { return handled })
		platform := time.Unix(1000, 0)
		at := func(ms int) time.Time {
			if !stamped {
				return time.Time{}
			}
			return platform.Add(time.Duration(ms) * time.Millisecond)
		}

		var moves []*event.DragEvent
		var released *event.DragEvent
		onMove := func(_ event.Draggable, ev *event.DragEvent) { moves = append(moves, ev) }
		h.WithEventTime(at(0), func() { h.TapDown(geo.NewPos(50, 50), 0) })
		for i := 1; i <= 3; i++ {
			h.WithEventTime(at(10*i), func() { h.TapMove(geo.NewPos(50+float32(20*i), 50), 0, onMove) })
		}
		h.WithEventTime(at(40), func() {
			h.TapUp(geo.NewPos(110, 50), 0, func(event.Tappable, *event.PointEvent) {},
				func(event.SecondaryTappable, *event.PointEvent) {}, func(event.LongPressable, *event.PointEvent) {},
				func(event.DoubleTappable, *event.PointEvent) {},
				func(_ event.Draggable, ev *event.DragEvent) { released = ev })
		})

		require.Len(t, moves, 3)
		require.NotNil(t, released)
		if stamped {
			for i, ev := range moves {
				assert.Equal(t, platform.Add(time.Duration(10*(i+1))*time.Millisecond), ev.Time, "move %d", i+1)
			}
			assert.Equal(t, platform.Add(40*time.Millisecond), released.Time)
			assert.Positive(t, released.Dragged.DX, "the release seeds momentum from the moves' platform times")
		} else {
			assert.Equal(t, handled, moves[0].Time, "unstamped, a drag is stamped when it is handled")
			assert.Zero(t, released.Dragged.DX, "unstamped, the stalled moves look like no movement")
		}
		assert.True(t, h.eventAt.IsZero(), "the time does not outlive its event")
	}
}
