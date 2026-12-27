package widget

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
)

// stallMs is the main-loop stall measured mid-flick on the pixel143 emulator
// (#686, #752): nothing was handled for 173ms, then the moves behind it and
// the release came together.
const stallMs = 173

// stalledFlick sends three moves of step that the platform saw 10ms apart,
// starting at start, all handled after the stall: the clock is moved past
// them first. stamped gives the moves their platform time (DragEvent.Time);
// without it they carry none, as before #752.
func stalledFlick(d event.Draggable, clock *time.Duration, start time.Time, step geo.Delta, stamped bool) {
	*clock += (30 + stallMs) * time.Millisecond
	for i := 1; i <= 3; i++ {
		e := &event.DragEvent{Dragged: step}
		if stamped {
			e.Time = start.Add(time.Duration(i) * 10 * time.Millisecond)
		}
		d.Dragged(e)
	}
	d.DragEnd()
}

// SwipeArea and WheelPicker measure a release's speed with the same tracker
// as Carousel (TestCarousel_FlickPagesThroughAStall), and each feeds it the
// moves' platform time: a 1000pt/s flick through a stall is still a flick.
func TestSwipeArea_FlickThroughAStall(t *testing.T) {
	for _, stamped := range []bool{true, false} {
		b := newSwipeCardBench(t, canvas.NewRectangle(nil), true)
		stalledFlick(b.area, b.clock, swipeNow(), geo.NewDelta(10, 0), stamped)
		if stamped {
			assert.Equal(t, []SwipeDirection{SwipeRight}, b.swiped, "a stamped flick swipes")
		} else {
			assert.Empty(t, b.swiped, "unstamped, the finger looks stopped")
		}
	}
}

func TestWheelPicker_FlingThroughAStall(t *testing.T) {
	for _, stamped := range []bool{true, false} {
		wp, _, elapsed := newWheelBench(t, 20, Vertical, false)
		stalledFlick(wp, elapsed, wheelNow(), geo.NewDelta(0, -20), stamped)
		if stamped {
			assert.Equal(t, 19, wp.Selected, "a stamped flick coasts to the end")
		} else {
			assert.Equal(t, 1, wp.Selected, "unstamped, it settles where the finger left it")
		}
	}
}
