package common

import (
	"image/color"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/geo"
)

// panBench is a two-finger pan over a Pinchable with a stepped clock,
// recording the scroll steps and their ends.
type panBench struct {
	h      *TouchHandler
	now    time.Time
	scroll []geo.Delta
	origin []geo.Position
	ends   []geo.Delta // each ScrollEndCallback's momentum seed
}

func newPanBench() *panBench {
	b := &panBench{now: time.Unix(1000, 0)}
	b.h = newPinchHandler(&pinchRect{Rectangle: canvas.NewRectangle(color.Black)})
	b.h.SetClock(func() time.Time { return b.now })
	b.h.ScrollCallback = func(o geo.Position, d geo.Delta) {
		b.scroll = append(b.scroll, d)
		b.origin = append(b.origin, o)
	}
	b.h.ScrollEndCallback = func(_ geo.Position, seed geo.Delta) { b.ends = append(b.ends, seed) }
	return b
}

// pan lands fingers 1 and 2 at y 100 and moves both up the screen to y 150
// in 10pt steps, 10ms apart.
func (b *panBench) pan() {
	b.h.TapDown(geo.NewPos(100, 100), 1)
	b.h.TapDown(geo.NewPos(200, 100), 2)
	for y := float32(110); y <= 150; y += 10 {
		b.now = b.now.Add(10 * time.Millisecond)
		b.h.TapMove(geo.NewPos(100, y), 1, nil)
		b.h.TapMove(geo.NewPos(200, y), 2, nil)
	}
}

func (b *panBench) total() (dy float32) {
	for _, d := range b.scroll {
		dy += d.DY
	}
	return dy
}

// One finger of a two-finger pan lifts while the other carries on (#418, owner
// decision): the other finger goes on scrolling the page by itself, and
// momentum starts only when it lifts, at the scroll's one ScrollEndCallback.
// Before, momentum started at the first lift, and the page coasted away from
// under the finger that was still on it, whose moves were ignored.
func TestTouchHandler_PanSurvivorScrolls(t *testing.T) {
	b := newPanBench()
	b.pan()
	require.InDelta(t, 50, b.total(), 1e-3, "precondition: the pan followed the midpoint")

	pinchTapUp(b.h, geo.NewPos(100, 150), 1)
	assert.Empty(t, b.ends, "no momentum while a finger is still on the page")

	// Finger 2 holds still for a while, then moves on by itself.
	b.now = b.now.Add(200 * time.Millisecond)
	for y := float32(160); y <= 200; y += 10 {
		b.now = b.now.Add(10 * time.Millisecond)
		b.h.TapMove(geo.NewPos(200, y), 2, nil)
	}
	assert.InDelta(t, 100, b.total(), 1e-3, "the page follows the finger left on it, 10pt a move")
	assert.Equal(t, geo.NewPos(150, 100), b.origin[len(b.origin)-1], "from the pan's origin, so the same scrollables")
	session := b.h.ScrollSession()
	assert.Empty(t, b.ends)

	assert.Equal(t, session, b.h.ScrollSession(), "the same scroll gesture")
	pinchTapUp(b.h, geo.NewPos(200, 200), 2)
	require.Len(t, b.ends, 1, "one ScrollEndCallback, at the last finger's release")
	assert.InDelta(t, 16, b.ends[0].DY, 0.5, "seeded from its own last moves: 10pt per 10ms is 16pt a step")
}

// Two fingers flung together lift a few milliseconds apart. The second lift
// still flings, at the pan's speed: the finger left on the page inherits the
// pan's recent moves.
func TestTouchHandler_PanFlungWithBothFingersFlings(t *testing.T) {
	b := newPanBench()
	b.pan()
	pinchTapUp(b.h, geo.NewPos(100, 150), 1)
	b.now = b.now.Add(5 * time.Millisecond)
	pinchTapUp(b.h, geo.NewPos(200, 150), 2)
	require.Len(t, b.ends, 1)
	// The pan moved 50pt in the 55ms up to the second lift: 50/55 of 16pt a
	// step, what one finger lifting 5ms after its last move seeds too.
	assert.InDelta(t, 16*50.0/55, b.ends[0].DY, 0.1, "the pan's speed")
	assert.InDelta(t, 0, b.ends[0].DX, 1e-3, "not the distance from the midpoint to the finger")
}
