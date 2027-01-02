package widget

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
)

// turn gives the wheel's canvas a direction.
func turn(wp *WheelPicker, dir bellui.Direction) {
	c := bellui.CurrentApp().Driver().CanvasForObject(wp)
	c.(interface {
		SetDirection(bellui.Direction)
	}).SetDirection(dir)
	test.Frame(c)
}

// The wheel in each orientation and direction: later is the way the later items lie
// from the centre, in points of the axis.
func eachWheel(t *testing.T, f func(t *testing.T, wp *WheelPicker, changes *[]int, elapsed *time.Duration, later float32)) {
	for _, tt := range []struct {
		name  string
		o     Orientation
		dir   bellui.Direction
		later float32
	}{
		{"horizontal right to left", Horizontal, bellui.DirectionRTL, -1},
		{"horizontal left to right", Horizontal, bellui.DirectionLTR, 1},
		{"vertical right to left", Vertical, bellui.DirectionRTL, 1},
		{"vertical left to right", Vertical, bellui.DirectionLTR, 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			wp, changes, elapsed := newWheelBench(t, 9, tt.o, false)
			turn(wp, tt.dir)
			wp.SetSelectedSilently(4)
			f(t, wp, changes, elapsed, tt.later)
		})
	}
}

// wheelAt is where item i is along the axis, from the middle of the wheel.
func wheelAt(wp *WheelPicker, i int) float32 {
	c := centre(wp.items[i])
	if wp.vertical() {
		return c.Y - wp.Size().Height/2
	}
	return c.X - wp.Size().Width/2
}

func TestWheelPicker_Direction_Picture(t *testing.T) {
	eachWheel(t, func(t *testing.T, wp *WheelPicker, _ *[]int, _ *time.Duration, later float32) {
		for i := 2; i <= 6; i++ {
			assert.InDelta(t, later*50*float32(i-4), wheelAt(wp, i), 0.5, "item %d", i)
			assert.True(t, wp.items[i].Visible())
		}
	})
}

// The items stay under the finger, and it settles on the one in the middle.
func TestWheelPicker_Direction_Drag(t *testing.T) {
	eachWheel(t, func(t *testing.T, wp *WheelPicker, changes *[]int, elapsed *time.Duration, later float32) {
		drag(wp, elapsed, 70, 7)
		assert.InDelta(t, 70, wheelAt(wp, 4), 0.5, "the item follows the finger")
		release(wp, elapsed)
		assert.Equal(t, []int{4 - int(later)}, *changes)
	})
}

// A wheel with two ends resists past the end that is drawn there.
func TestWheelPicker_Direction_Ends(t *testing.T) {
	eachWheel(t, func(t *testing.T, wp *WheelPicker, changes *[]int, elapsed *time.Duration, later float32) {
		wp.SetSelectedSilently(0)
		drag(wp, elapsed, later*90, 9)
		assert.InDelta(t, later*30, wheelAt(wp, 0), 0.5, "a third as far")
		release(wp, elapsed)
		assert.Empty(t, *changes)
	})
}

func TestWheelPicker_Direction_Fling(t *testing.T) {
	eachWheel(t, func(t *testing.T, wp *WheelPicker, changes *[]int, elapsed *time.Duration, later float32) {
		// 200 points a second coast 100 points, two items, past the 6 dragged.
		drag(wp, elapsed, 6, 3)
		wp.DragEnd()
		assert.Equal(t, []int{4 - 2*int(later)}, *changes)
	})
}

func TestWheelPicker_Direction_Tap(t *testing.T) {
	eachWheel(t, func(t *testing.T, wp *WheelPicker, changes *[]int, _ *time.Duration, later float32) {
		mid := geo.NewPos(wp.Size().Width/2, wp.Size().Height/2)
		at := mid.AddXY(100, 0)
		if wp.vertical() {
			at = mid.AddXY(0, 100)
		}
		wp.Tapped(&event.PointEvent{Position: at})
		assert.Equal(t, []int{4 + 2*int(later)}, *changes)
		wp.Tapped(&event.PointEvent{Position: mid})
		assert.Len(t, *changes, 1)
	})
}

// A direction that changes while a finger is on the wheel turns the picture, and the
// items follow the finger from where the wheel is.
func TestWheelPicker_Direction_ChangesDuringADrag(t *testing.T) {
	wp, changes, elapsed := newWheelBench(t, 9, Horizontal, false)
	wp.SetSelectedSilently(4)
	drag(wp, elapsed, -20, 2)
	assert.InDelta(t, -20, wheelAt(wp, 4), 0.5)
	turn(wp, bellui.DirectionRTL)
	assert.InDelta(t, 20, wheelAt(wp, 4), 0.5, "the picture turned")
	drag(wp, elapsed, 20, 2)
	assert.InDelta(t, 40, wheelAt(wp, 4), 0.5, "the item follows the finger")
	release(wp, elapsed)
	assert.Equal(t, []int{5}, *changes)
}
