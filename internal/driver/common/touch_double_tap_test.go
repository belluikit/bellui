package common_test

import (
	"testing"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/driver/common"

	"github.com/stretchr/testify/assert"
)

// settleTaps waits until no tap can still be waiting for a second one.
func settleTaps() {
	time.Sleep(common.TapDoubleDelay + 250*time.Millisecond)
	bellui.DoAndWait(func() {})
}

// Taps handled one right after the other are a double tap: the first must not
// need anything to run in between before the second can find it (#2078).
func TestDoubleTap_HandledBackToBack(t *testing.T) {
	h, _, target := newTapHarness(t)

	tapOnce(h, geo.NewPos(50, 50))
	tapOnce(h, geo.NewPos(50, 50))
	assert.Equal(t, int32(1), target.doubleTaps.Load(), "dispatched with the second release")

	settleTaps()
	assert.Equal(t, int32(1), target.doubleTaps.Load())
	assert.Zero(t, target.taps.Load())
}

// The platform's times decide when it gives them, not when the taps were
// handled (#2078).
func TestDoubleTap_PlatformTimes(t *testing.T) {
	for name, tt := range map[string]struct {
		apart         time.Duration
		taps, doubles int32
	}{
		"just inside": {apart: common.TapDoubleDelay - time.Millisecond, doubles: 1},
		"too far":     {apart: common.TapDoubleDelay, taps: 2},
	} {
		t.Run(name, func(t *testing.T) {
			h, _, target := newTapHarness(t)
			start := time.Now()
			h.WithEventTime(start, func() { tapOnce(h, geo.NewPos(50, 50)) })
			h.WithEventTime(start.Add(tt.apart), func() { tapOnce(h, geo.NewPos(50, 50)) })
			settleTaps()
			assert.Equal(t, tt.taps, target.taps.Load(), "taps")
			assert.Equal(t, tt.doubles, target.doubleTaps.Load(), "double taps")
		})
	}
}

// Quick taps on two widgets are a tap on each. The second used to be lost.
func TestDoubleTap_QuickTapsOnTwoWidgets(t *testing.T) {
	h, finder, first := newTapHarness(t)
	second := &doubleTappableRect{}
	second.SetMinSize(geo.NewSquareSize(100))
	c := finder.canvas.(interface {
		SetContent(core.CanvasObject)
		Resize(geo.Size)
	})
	c.SetContent(container.NewGridWithColumns(2, first, second))
	c.Resize(geo.NewSize(300, 100))

	tapOnce(h, geo.NewPos(50, 50))
	tapOnce(h, geo.NewPos(250, 50))
	settleTaps()
	assert.Equal(t, int32(1), first.taps.Load(), "first widget")
	assert.Equal(t, int32(1), second.taps.Load(), "second widget")
	assert.Zero(t, first.doubleTaps.Load()+second.doubleTaps.Load())
}
