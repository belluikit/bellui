package app

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/internal/driver/mobile/event/scroll"
	"github.com/belluikit/bellui/v2/internal/driver/mobile/event/touch"
)

// A mouse or touchpad on Android is not a finger (#1510): its hovers and
// button changes are dropped, its wheel is a scroll, and a touchpad's
// two-finger swipe is a touchpad scroll. Only fingers on the screen stay
// touches.
func TestClassifyMotion(t *testing.T) {
	const pointer1 = 1 << 8 // a second pointer's index in the action
	for _, tc := range []struct {
		name          string
		action, class int32
		want          motionKind
	}{
		{"finger down", motionActionDown, 0, motionTouch},
		{"finger move", motionActionMove, 0, motionTouch},
		{"second finger down", 5 | pointer1, 0, motionTouch},
		{"finger cancel", motionActionCancel, 0, motionTouch},
		{"mouse hover move", motionActionHoverMove, 0, motionIgnore},
		{"mouse hover enter", motionActionHoverEnter, 0, motionIgnore},
		{"mouse hover exit", motionActionHoverExit, 0, motionIgnore},
		{"button press", motionActionButtonPress, 0, motionIgnore},
		{"button release", motionActionButtonRelease, 0, motionIgnore},
		{"wheel", motionActionScroll, 0, motionWheel},
		{"touchpad swipe down", motionActionDown, motionClassTwoFingerSwipe, motionTouchpad},
		{"touchpad swipe move", motionActionMove, motionClassTwoFingerSwipe, motionTouchpad},
		{"touchpad swipe up", motionActionUp, motionClassTwoFingerSwipe, motionTouchpad},
		// A touchpad pinch (classification 5) arrives as two fingers, and
		// bellui's touch pinch handles it (measured on pixel143).
		{"touchpad pinch", 5 | pointer1, 5, motionTouch},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, classifyMotion(tc.action, tc.class))
		})
	}
}

// A touchpad swipe ends at its device's next UP or CANCEL, classified or not
// (#1556): the Android 14 emulator ends one with a classified UP, a moto g on
// Android 15 with an unclassified CANCEL. A finger on another device, the
// screen, is still a finger meanwhile, and after the end the device's events
// are what they say they are again.
func TestTouchpadSwipeEnd(t *testing.T) {
	const pad, screen = 7, 2
	type step struct {
		action, class, device int32
		want                  motionKind
	}
	for _, tc := range []struct {
		name  string
		steps []step
	}{
		{"classified up (Android 14)", []step{
			{motionActionDown, motionClassTwoFingerSwipe, pad, motionTouchpad},
			{motionActionMove, motionClassTwoFingerSwipe, pad, motionTouchpad},
			{motionActionUp, motionClassTwoFingerSwipe, pad, motionTouchpad},
			{motionActionCancel, 0, pad, motionTouch},
		}},
		{"unclassified cancel (Android 15)", []step{
			{motionActionDown, motionClassTwoFingerSwipe, pad, motionTouchpad},
			{motionActionMove, motionClassTwoFingerSwipe, pad, motionTouchpad},
			{motionActionCancel, 0, pad, motionTouchpad},
			{motionActionCancel, 0, pad, motionTouch},
		}},
		{"unclassified up", []step{
			{motionActionDown, motionClassTwoFingerSwipe, pad, motionTouchpad},
			{motionActionUp, 0, pad, motionTouchpad},
			{motionActionUp, 0, pad, motionTouch},
		}},
		{"a finger on the screen meanwhile", []step{
			{motionActionDown, motionClassTwoFingerSwipe, pad, motionTouchpad},
			{motionActionDown, 0, screen, motionTouch},
			{motionActionUp, 0, screen, motionTouch},
			{motionActionMove, motionClassTwoFingerSwipe, pad, motionTouchpad},
			{motionActionCancel, 0, pad, motionTouchpad},
		}},
		{"a swipe seen from its first move", []step{
			{motionActionMove, motionClassTwoFingerSwipe, pad, motionTouchpad},
			{motionActionCancel, 0, pad, motionTouchpad},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var s touchpadSwipes
			for i, st := range tc.steps {
				assert.Equal(t, st.want, s.classify(st.action, st.class, st.device), "step %d", i)
			}
		})
	}
}

// A wheel notch toward the user (AXIS_VSCROLL -1) scrolls down, a negative DY
// as on the desktop, and a notch to the right (AXIS_HSCROLL +1) is a negative
// DX. Each notch scrolls the device's own step.
func TestWheelScroll(t *testing.T) {
	e := wheelScroll(10, 20, -1, 0, 168, 150)
	assert.Equal(t, scroll.Event{X: 10, Y: 20, DY: -168}, e)

	e = wheelScroll(10, 20, 0, 1, 168, 150)
	assert.Equal(t, float32(-150), e.DX)
	assert.Zero(t, e.DY)
	assert.False(t, e.Touchpad)
	assert.Equal(t, scroll.PhaseNone, e.Phase)
}

// A two-finger swipe begins at its DOWN, moves with the content following the
// fingers, and ends at its UP or CANCEL. Fingers moving down or right report
// negative distances, measured on the pixel143 emulator, and scroll toward
// the top or the left, a positive delta.
func TestTouchpadScroll(t *testing.T) {
	began := touchpadScroll(motionActionDown, 5, 6, 0, 0)
	assert.Equal(t, scroll.Event{X: 5, Y: 6, Touchpad: true, Phase: scroll.PhaseBegan}, began)

	moved := touchpadScroll(motionActionMove, 5, 6, -4, -10)
	assert.Equal(t, scroll.PhaseChanged, moved.Phase)
	assert.Equal(t, float32(4), moved.DX)
	assert.Equal(t, float32(10), moved.DY)

	for _, a := range []int32{motionActionUp, motionActionCancel} {
		ended := touchpadScroll(a, 5, 6, -3, -3)
		assert.Equal(t, scroll.PhaseEnded, ended.Phase)
		assert.Zero(t, ended.DX, "an end carries no movement")
		assert.Zero(t, ended.DY)
	}
}

// Only a finger on the screen is not exact (#1532). A mouse is, and so is a
// touchpad's tap or click, which Android reports from the mouse source with a
// finger as its tool, and so is a stylus or its eraser, wherever it comes from.
func TestPointerPrecise(t *testing.T) {
	const (
		touchscreen       = 0x00001002 // AINPUT_SOURCE_TOUCHSCREEN
		stylusTouchscreen = 0x00005002 // AINPUT_SOURCE_TOUCHSCREEN | AINPUT_SOURCE_STYLUS
		stylus            = 0x00004002 // AINPUT_SOURCE_STYLUS
	)
	for _, tc := range []struct {
		name         string
		source, tool int32
		want         bool
	}{
		{"finger", touchscreen, motionToolFinger, false},
		{"finger, unknown tool", touchscreen, 0, false},
		{"finger on a stylus screen", stylusTouchscreen, motionToolFinger, false},
		{"mouse", inputSourceMouse, motionToolMouse, true},
		{"touchpad tap", inputSourceMouse, motionToolFinger, true},
		{"stylus on its screen", stylusTouchscreen, motionToolStylus, true},
		{"stylus", stylus, motionToolStylus, true},
		{"eraser", stylus, motionToolEraser, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, pointerPrecise(tc.source, tc.tool))
		})
	}
}

// Each pointer of a finger motion event gets its own touch type. Only the
// pointer the action names went down or up; an ACTION_CANCEL cancels them
// all; and a POINTER_UP flagged FLAG_CANCELED, the system rejecting a palm on
// Android 13+, cancels that pointer alone (#425). Android documents the flag
// only there, and an UP carrying it is read the same way.
func TestMotionTouchType(t *testing.T) {
	const pointer1 = 1 << motionActionPointerIndexShift
	for _, tc := range []struct {
		name   string
		action int32
		flags  int32
		want   [2]touch.Type // pointers 0 and 1
	}{
		{"move", motionActionMove, 0, [2]touch.Type{touch.TypeMove, touch.TypeMove}},
		{"first down", motionActionDown, 0, [2]touch.Type{touch.TypeBegin, touch.TypeMove}},
		{"second down", motionActionPointerDown | pointer1, 0, [2]touch.Type{touch.TypeMove, touch.TypeBegin}},
		{"second up", motionActionPointerUp | pointer1, 0, [2]touch.Type{touch.TypeMove, touch.TypeEnd}},
		{"second rejected", motionActionPointerUp | pointer1, motionFlagCanceled, [2]touch.Type{touch.TypeMove, touch.TypeCancel}},
		{"first rejected", motionActionPointerUp, motionFlagCanceled, [2]touch.Type{touch.TypeCancel, touch.TypeMove}},
		{"last up", motionActionUp, 0, [2]touch.Type{touch.TypeEnd, touch.TypeMove}},
		{"last rejected", motionActionUp, motionFlagCanceled, [2]touch.Type{touch.TypeCancel, touch.TypeMove}},
		{"other flags", motionActionUp, 0x1 | 0x2, [2]touch.Type{touch.TypeEnd, touch.TypeMove}},
		{"gesture cancelled", motionActionCancel, 0, [2]touch.Type{touch.TypeCancel, touch.TypeCancel}},
	} {
		got := [2]touch.Type{motionTouchType(tc.action, tc.flags, 0), motionTouchType(tc.action, tc.flags, 1)}
		assert.Equal(t, tc.want, got, tc.name)
	}
}

// A touch's age on the platform's clock carries over to Go's (#752); an age
// that cannot be right (negative, or older than maxEventAge) is ignored, and
// the touch counts as happening when it was handled.
func TestEventTime(t *testing.T) {
	now := time.Unix(1000, 0)
	assert.Equal(t, now.Add(-15*time.Millisecond), eventTime(now, 15*time.Millisecond))
	assert.Equal(t, now, eventTime(now, 0))
	assert.Equal(t, now, eventTime(now, -time.Millisecond), "a touch from the future")
	assert.Equal(t, now.Add(-maxEventAge), eventTime(now, maxEventAge))
	assert.Equal(t, now, eventTime(now, maxEventAge+time.Millisecond), "older than any gesture window")
}
