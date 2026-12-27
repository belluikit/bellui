package app

import (
	"time"

	"github.com/belluikit/bellui/v2/internal/driver/mobile/event/scroll"
	"github.com/belluikit/bellui/v2/internal/driver/mobile/event/touch"
)

// Android motion events that are not fingers on the screen (#1510). They used
// to all become touch moves: hovering a mouse dragged whatever had last been
// touched, a wheel notch was a move that went nowhere, and a touchpad's
// two-finger scroll dragged the widget under the pointer as a finger would.
//
// The values are mirrored here so the conversion builds, and is tested, off
// Android. android.go checks the NDK's against them at compile time, except
// for the Android 14 touchpad values, which NDK r26's headers do not have:
// those come from the Java MotionEvent constants of API 34.
const (
	motionActionMask          = 0xff // AMOTION_EVENT_ACTION_MASK
	motionActionDown          = 0    // AMOTION_EVENT_ACTION_DOWN
	motionActionUp            = 1    // AMOTION_EVENT_ACTION_UP
	motionActionMove          = 2    // AMOTION_EVENT_ACTION_MOVE
	motionActionCancel        = 3    // AMOTION_EVENT_ACTION_CANCEL
	motionActionPointerDown   = 5    // AMOTION_EVENT_ACTION_POINTER_DOWN
	motionActionPointerUp     = 6    // AMOTION_EVENT_ACTION_POINTER_UP
	motionActionHoverMove     = 7    // AMOTION_EVENT_ACTION_HOVER_MOVE
	motionActionScroll        = 8    // AMOTION_EVENT_ACTION_SCROLL
	motionActionHoverEnter    = 9    // AMOTION_EVENT_ACTION_HOVER_ENTER
	motionActionHoverExit     = 10   // AMOTION_EVENT_ACTION_HOVER_EXIT
	motionActionButtonPress   = 11   // AMOTION_EVENT_ACTION_BUTTON_PRESS
	motionActionButtonRelease = 12   // AMOTION_EVENT_ACTION_BUTTON_RELEASE

	motionActionPointerIndexMask  = 0xff00 // AMOTION_EVENT_ACTION_POINTER_INDEX_MASK
	motionActionPointerIndexShift = 8      // AMOTION_EVENT_ACTION_POINTER_INDEX_SHIFT

	// MotionEvent.FLAG_CANCELED (API 33, 32 in android-33.jar and later),
	// which NDK r26's and r30's headers do not have for motion events (only
	// AKEY_EVENT_FLAG_CANCELED, the same bit for keys). Its Javadoc: "only
	// set for events with ACTION_POINTER_UP and ACTION_CANCEL. It indicates
	// that the pointer going up was an unintentional user touch", such as a
	// grip or a palm on the screen. Older versions never set it.
	motionFlagCanceled = 0x20

	inputSourceMouse = 0x00002002 // AINPUT_SOURCE_MOUSE
	motionToolFinger = 1          // AMOTION_EVENT_TOOL_TYPE_FINGER
	motionToolStylus = 2          // AMOTION_EVENT_TOOL_TYPE_STYLUS
	motionToolMouse  = 3          // AMOTION_EVENT_TOOL_TYPE_MOUSE
	motionToolEraser = 4          // AMOTION_EVENT_TOOL_TYPE_ERASER

	// MotionEvent.CLASSIFICATION_TWO_FINGER_SWIPE (API 34): a touchpad
	// two-finger scroll, sent as one fake finger moving from the pointer.
	motionClassTwoFingerSwipe = 3
)

// motionKind is what processEvent makes of an Android motion event.
type motionKind int

const (
	motionTouch    motionKind = iota // fingers on the screen: touch events
	motionIgnore                     // a pointer hovering, or a button changing
	motionWheel                      // a mouse wheel or a pre-14 touchpad scroll
	motionTouchpad                   // a step of a touchpad two-finger swipe
)

// classifyMotion sorts a motion event by its action (masked or not) and its
// classification.
//
// A hover is a mouse or stylus moving with nothing pressed, which a finger
// cannot do, and a button press or release is reported again by the DOWN or
// UP it comes with. Under TalkBack's explore-by-touch, a finger's explore
// hovers arrive the same way; they were already dropped as moves that never
// began.
func classifyMotion(action, classification int32) motionKind {
	switch action & motionActionMask {
	case motionActionHoverMove, motionActionHoverEnter, motionActionHoverExit,
		motionActionButtonPress, motionActionButtonRelease:
		return motionIgnore
	case motionActionScroll:
		return motionWheel
	}
	if classification == motionClassTwoFingerSwipe {
		return motionTouchpad
	}
	return motionTouch
}

// touchpadSwipes is the input devices that are in the middle of a touchpad
// two-finger swipe (#1556). A swipe's last event is not always classified as
// one: the Android 14 emulator ends it with a classified UP, but a moto g on
// Android 15 with an unclassified CANCEL, which classifyMotion alone takes for
// a finger, so the swipe never ended. A device's swipe ends at its next UP or
// CANCEL instead. Keying on the device leaves a finger lifting off the
// screen, another device, a finger.
type touchpadSwipes struct {
	active map[int32]bool
}

// classify is classifyMotion for an event from device.
func (s *touchpadSwipes) classify(action, classification, device int32) motionKind {
	k := classifyMotion(action, classification)
	switch action & motionActionMask {
	case motionActionUp, motionActionCancel:
		if s.active[device] {
			delete(s.active, device)
			return motionTouchpad
		}
		return k
	}
	if k == motionTouchpad {
		if s.active == nil {
			s.active = map[int32]bool{}
		}
		s.active[device] = true
	}
	return k
}

// motionTouchType is the touch type of pointer index of a finger motion
// event with action and flags. One event carries every pointer that is down;
// at most one of them, the one the action's pointer index names, went down or
// up, and the others moved.
//
// An ACTION_CANCEL cancels every pointer of the gesture (#392), which is
// also how the system rejects a palm that is the only touch. A POINTER_UP
// with FLAG_CANCELED cancels its own pointer only (#425): the system rejected
// it as a palm or an accidental touch while other fingers stay down, so its
// release must not tap what is under it. Android documents the flag only on
// POINTER_UP and CANCEL; an UP carrying it would mean the same and is
// cancelled too.
func motionTouchType(action, flags int32, index int) touch.Type {
	if action&motionActionMask == motionActionCancel {
		return touch.TypeCancel
	}
	if index != int((action&motionActionPointerIndexMask)>>motionActionPointerIndexShift) {
		return touch.TypeMove
	}
	switch action & motionActionMask {
	case motionActionDown, motionActionPointerDown:
		return touch.TypeBegin
	case motionActionUp, motionActionPointerUp:
		if flags&motionFlagCanceled != 0 {
			return touch.TypeCancel
		}
		return touch.TypeEnd
	}
	return touch.TypeMove
}

// pointerPrecise reports whether a pointer of a motion event from source,
// using tool, is at an exact position (#1532): a mouse, or a stylus or eraser
// tip. A mouse click is a DOWN and UP as a finger's is, and so is a touchpad's
// tap or click, which comes from the mouse source with a finger as its tool.
// Only a finger on the screen is not exact.
func pointerPrecise(source, tool int32) bool {
	if source&inputSourceMouse == inputSourceMouse {
		return true
	}
	switch tool {
	case motionToolStylus, motionToolMouse, motionToolEraser:
		return true
	}
	return false
}

// wheelScroll converts an ACTION_SCROLL event's axes into a scroll event.
// Android's AXIS_VSCROLL is positive for a wheel turned away from the user, as
// bellui's DY is, and its AXIS_HSCROLL is positive toward the right, the
// opposite of bellui's DX. A notch is 1 on each axis, and stepV and stepH are
// the pixels one notch scrolls.
func wheelScroll(x, y, vscroll, hscroll, stepV, stepH float32) scroll.Event {
	return scroll.Event{X: x, Y: y, DX: -hscroll * stepH, DY: vscroll * stepV}
}

// touchpadScroll converts one event of a touchpad two-finger swipe. Its
// distances are the fingers' movement in pixels, read from the swipe's
// AXIS_GESTURE_SCROLL_*_DISTANCE (android.go), negative for fingers moving
// down or right, and the content follows the fingers. The DOWN that starts
// the swipe has not moved yet, and its UP or CANCEL ends it.
func touchpadScroll(action int32, x, y, distX, distY float32) scroll.Event {
	e := scroll.Event{X: x, Y: y, Touchpad: true}
	switch action & motionActionMask {
	case motionActionDown:
		e.Phase = scroll.PhaseBegan
	case motionActionUp, motionActionCancel:
		e.Phase = scroll.PhaseEnded
	default:
		e.Phase = scroll.PhaseChanged
		e.DX, e.DY = -distX, -distY
	}
	return e
}

// maxEventAge is the oldest a touch's platform timestamp is believed. A
// stall longer than this is far past any gesture's speed window anyway, and
// an age outside [0, maxEventAge] means the two clocks were not the ones
// assumed, so the event is stamped with its handling time, as before #752.
const maxEventAge = time.Second

// eventTime is when a touch the platform reports as having happened age ago,
// read at now, happened (#752). The platforms stamp a touch on their own
// monotonic clocks (Android's System.nanoTime, iOS's system uptime); its age
// against that clock carries over to Go's, so a stall between the platform
// and the app does not shift the touch's time.
func eventTime(now time.Time, age time.Duration) time.Time {
	if age < 0 || age > maxEventAge {
		return now
	}
	return now.Add(-age)
}
