package common

import (
	"math"
	"sync"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/mobile"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/driver"
)

// Tap handling constants shared by mobile and embedded drivers.
const (
	TapMoveDecay        = 0.92 // scroll continue decay per frame
	TapMoveEndThreshold = 2.0  // offset threshold to stop decay
	TapMoveThreshold    = 4.0  // movement before a touch is no longer a tap or a hold
	// TapDecideDistance is how far, on either axis, a finger moves from
	// where it landed before the drag or scroll it starts is chosen, from
	// the whole movement (#1589). A fingertip's first few points often drift
	// up as it settles: read from the first TapMoveThreshold, a sideways
	// swipe on an iPad went to the scroll under it in 9 of 31 recorded
	// swipes, and 1 of 31 at this distance.
	TapDecideDistance = 10.0
	TapSecondaryDelay = 300 * time.Millisecond // long-press for secondary tap
	TapDoubleDelay    = 500 * time.Millisecond // max gap between double-tap
)

// ObjectFinder locates objects at a position on a canvas. This abstracts
// the difference between mobile (uses overlay stack) and embedded
// (uses FindObjectAtPositionMatching directly).
type ObjectFinder interface {
	FindObjectAtPositionMatching(pos geo.Position, test func(core.CanvasObject) bool) (core.CanvasObject, geo.Position, int)
	// FindEnabledObjectAtPositionMatching is FindObjectAtPositionMatching
	// that also reports whether the object found lies inside a disabled
	// widget (driver.InertUnder, #1378).
	FindEnabledObjectAtPositionMatching(pos geo.Position, test func(core.CanvasObject) bool) (core.CanvasObject, geo.Position, int, bool)
	CanvasForTouch() core.Canvas
}

// findPressable finds the object a press, tap or long press at pos goes to.
// One inside a disabled widget takes none: nil (#1378).
func (h *TouchHandler) findPressable(pos geo.Position, test func(core.CanvasObject) bool) (core.CanvasObject, geo.Position, int) {
	co, objPos, layer, inert := h.Finder.FindEnabledObjectAtPositionMatching(pos, test)
	if inert {
		return nil, geo.Position{}, layer
	}
	return co, objPos, layer
}

// findDraggable finds the object a drag at pos goes to. One inside a
// disabled widget takes none, unless it scrolls (driver.DropsInertDrag,
// #1378).
func (h *TouchHandler) findDraggable(pos geo.Position, test func(core.CanvasObject) bool) (core.CanvasObject, geo.Position) {
	co, objPos, _, inert := h.Finder.FindEnabledObjectAtPositionMatching(pos, test)
	if driver.DropsInertDrag(co, inert) {
		return nil, geo.Position{}
	}
	return co, objPos
}

// TouchHandler implements tap, drag, and double-tap event handling logic
// shared between mobile and embedded drivers. Embed this struct and provide
// an ObjectFinder.
type TouchHandler struct {
	Finder ObjectFinder

	LastTapDown    map[int]time.Time
	LastTapDownPos map[int]geo.Position
	LastTapDelta   map[int]geo.Delta

	DragOffset geo.Position
	DragStart  geo.Position
	Dragging   event.Draggable
	// draggingID is the contact that latched Dragging, so a cancel of some
	// other contact — a palm rejected while a finger drags (#266) — does not
	// end the drag that contact never owned.
	draggingID int

	Touched         map[int]mobile.Touchable
	TouchCancelLock sync.Mutex

	// waitingTap is the tap on a DoubleTappable that waits for a second one,
	// nil when none does. Guarded by TouchCancelLock. Its timer delivers it
	// only while it is still the one here, so clearing this abandons it.
	waitingTap *waitingTap

	// OnTapFocused, when set, is called for a tap on the widget that already
	// has the focus, before the tap is delivered. The mobile driver uses it to
	// bring back an on-screen keyboard the system hid while the widget kept
	// the focus: its Done key, Back, or the keyboard's own hide key (#822,
	// #806). A drag or scroll is not a tap and does not call it.
	OnTapFocused func(event.Focusable)

	// OnTapUp is an optional hook called at the start of TapUp, before
	// tap/drag processing. If it returns true, tap processing is skipped
	// (the hook handled the event). Used by mobile for menu dismissal.
	OnTapUp func(pos geo.Position) bool

	// ScrollCallback, when set by the driver, enables touch flick-scrolling of
	// scrollable content (#291): a move past the tap slop that latches no
	// Draggable but began over an event.Scrollable becomes a scroll gesture —
	// every move calls this with the gesture origin and the move's delta, and
	// the driver turns it into a touch-sourced ScrollEvent (which buys nested
	// propagation from its scroll dispatch). It also carries two-finger pans
	// (pinch.go, #398). Where the Scroll is itself Draggable (the mobile
	// driver, #402) a one-finger drag latches the Scroll first, so setting this
	// there only adds the two-finger pan. A driver that leaves it nil gets
	// neither, and two fingers over a Pinchable always pinch.
	ScrollCallback func(origin geo.Position, delta geo.Delta)
	// ScrollEndCallback is called when a scroll gesture's contact lifts, with
	// the momentum seed: the distance the finger was covering per momentum
	// step when it let go, from its recent moves (velocity.go), and nothing
	// when it was held still before lifting (#751). A system cancel ends the
	// gesture without it — momentum from a contact the system took over would
	// keep content moving after a palm rejection.
	ScrollEndCallback func(origin geo.Position, delta geo.Delta)

	// scrolling/scrollingID/scrollOrigin latch a scroll gesture the way
	// Dragging/draggingID latch a drag: one session at a time, owned by the
	// contact that started it.
	scrolling    bool
	scrollingID  int
	scrollOrigin geo.Position
	// scrollSession counts the scroll gestures begun: a one-finger scroll
	// latched or a two-finger pan started. A driver takes the scrollables a
	// gesture scrolls at its first step and keeps them while this stays the
	// same (ScrollSession, #416). Another finger landing does not start a new
	// one, since the gesture goes on (#1529).
	scrollSession int

	// LongPressCallback, when set by the driver, enables hold-fire long-press
	// (pre-rebrand tracker #758): a stationary touch dispatches LongPressed at TapSecondaryDelay
	// while the finger is still down — native mobile behavior — instead of on
	// release. The release of a hold-fired touch then dispatches
	// SecondaryTappable, so a widget implementing both gets "select on hold,
	// menu on lift". Targets that are not LongPressable keep the release-time
	// handling in TapUp unchanged.
	LongPressCallback func(event.LongPressable, *event.PointEvent)

	// longPressGen/longPressArmed/longPressFired/holdTimer are guarded by
	// TouchCancelLock: the hold timer fires off the event goroutine before
	// hopping back via DoFromGoroutine.
	longPressGen   int          // monotonic arm generation, never reused
	longPressArmed map[int]int  // generation of the pending fire per touch; dropping it cancels the fire
	longPressFired map[int]bool // hold-fire happened for this touch
	// holdTimer is the generation of the hold timer of each touch that is down
	// and whose timer has not been handled yet. Moving the finger does not
	// drop it, as it does longPressArmed. See heldLong.
	holdTimer map[int]int

	// contacts, pinch and pinchSpent recognise two-finger pinches (pinch.go,
	// #379): every contact that is down, the pinch in progress, and the
	// contacts used up by a pinch, whose release must not produce a tap.
	// focusedAtDown is what had the focus as each contact went down. An entry
	// takes the focus on the touch down, so its release alone can't tell
	// whether it had it before.
	focusedAtDown map[int]event.Focusable

	// caught holds the contacts that went down on moving content and stopped
	// it (CatchCoast): their release taps nothing (#792).
	caught map[int]bool
	// unfocusOnTap holds the contacts that went down away from the focused
	// widget. Such a touch takes the focus away, and with it the on-screen
	// keyboard, but only once it ends as a tap: a drag or scroll keeps it, so
	// the content the keyboard covers can be scrolled into view (#654).
	unfocusOnTap map[int]bool
	// undecided holds the contacts that moved past the tap slop but not yet
	// TapDecideDistance, so no drag or scroll has been chosen for them
	// (#1589). One that lifts like that is decided at its release.
	undecided map[int]bool

	// Busy, when set by the driver, is the total time its event loop has spent
	// handling input and drawing. A touch does not count it as holding: a
	// release that comes meanwhile waits, and a tap during a slow frame would
	// be handled as a long press (#2071). Read on the event goroutine only.
	Busy func() time.Duration
	// busyAtTapDown is what Busy gave when each touch went down.
	busyAtTapDown map[int]time.Duration
	// AfterQueuedInput, when set by the driver, runs a function on the event
	// goroutine once the input that is already waiting has been handled. The
	// long-press timer goes through it, so that a release the platform reported
	// while the app was busy is handled first and the touch stays a tap
	// (#2073). Without it the timer only hops to the event goroutine.
	//
	// A driver that has it but no platform times for its touches (glfw) gets
	// their length from that timer too: a touch released before the timer is
	// handled is a tap (#2077).
	AfterQueuedInput func(func())
	// DoOnEvents, when set by the driver, runs a function on its event
	// goroutine, called from any other. Without it the handler's timers go to
	// the current app's driver, which need not be the one whose touches these
	// are (#2214).
	DoOnEvents func(func())

	contacts   map[int]geo.Position
	pinch      *pinchState
	pinchSpent map[int]bool

	// velocity tracks each single contact's recent moves, which seed a
	// released drag's or scroll's momentum (#751).
	velocity map[int]*velocityTracker
	// now is the clock the velocity samples read; nil is time.Now. Tests
	// set it to drive release speeds deterministically.
	now func() time.Time
	// eventAt is when the platform saw the event being handled, while
	// WithEventTime runs it; zero otherwise (#752). See touchTime.
	eventAt time.Time
}

// ScrollSession identifies the scroll gesture in progress: it changes when a
// new one begins, and only then. A driver keys the scrollables it took at a
// gesture's first step on it, so that a finger landing mid-scroll, which keeps
// the scroll going, does not make it look them up again under the origin,
// where content has since scrolled in (#416, #1529).
func (h *TouchHandler) ScrollSession() int { return h.scrollSession }

// SetClock sets the clock the velocity samples are stamped with; nil is
// time.Now. A driver's tests step it, so whether a release coasts does not
// depend on how fast the test machine hands the driver its events (#786).
func (h *TouchHandler) SetClock(now func() time.Time) { h.now = now }

// clock reads the time the velocity samples and drag events are stamped
// with: the platform's time for the event being handled when the driver gave
// one, else the handler's clock.
func (h *TouchHandler) clock() time.Time {
	if !h.eventAt.IsZero() {
		return h.eventAt
	}
	if h.now != nil {
		return h.now()
	}
	return time.Now()
}

// touchTime is when the touch event being handled happened, for how long a
// touch is held: the platform's time for it, or now when the driver gave none.
// An event the app was too busy to handle at once is not held longer for it
// (#2073).
func (h *TouchHandler) touchTime() time.Time {
	if !h.eventAt.IsZero() {
		return h.eventAt
	}
	return time.Now()
}

// trackVelocity records a single contact at pos; reset starts its movement
// afresh (a new touch).
func (h *TouchHandler) trackVelocity(tapID int, pos geo.Position, reset bool) {
	if h.velocity == nil {
		h.velocity = make(map[int]*velocityTracker)
	}
	v := h.velocity[tapID]
	if v == nil {
		v = &velocityTracker{}
		h.velocity[tapID] = v
		reset = true
	}
	if reset {
		v.reset(pos, h.clock())
		return
	}
	v.add(pos, h.clock())
}

// releaseSeed is the momentum seed for contact tapID lifting at pos.
func (h *TouchHandler) releaseSeed(tapID int, pos geo.Position) geo.Delta {
	v := h.velocity[tapID]
	if v == nil {
		return geo.Delta{}
	}
	return v.seed(pos, h.clock())
}

// InitTouchHandler initializes the maps. Call from the canvas constructor.
func (h *TouchHandler) InitTouchHandler(finder ObjectFinder) {
	h.Finder = finder
	h.LastTapDown = make(map[int]time.Time)
	h.LastTapDownPos = make(map[int]geo.Position)
	h.busyAtTapDown = make(map[int]time.Duration)
	h.LastTapDelta = make(map[int]geo.Delta)
	h.Touched = make(map[int]mobile.Touchable)
	h.longPressArmed = make(map[int]int)
	h.longPressFired = make(map[int]bool)
	h.holdTimer = make(map[int]int)
	h.contacts = make(map[int]geo.Position)
	h.pinchSpent = make(map[int]bool)
	h.caught = make(map[int]bool)
	h.unfocusOnTap = make(map[int]bool)
	h.undecided = make(map[int]bool)
	h.velocity = make(map[int]*velocityTracker)
}

// CatchCoast marks the contact about to go down (TapDown with tapID) as the
// one that stopped moving content: a drag's coast or a scroll's momentum. As
// on Android and iOS, a touch that catches a fling only stops it. It taps,
// double-taps and long-presses nothing, so stopping a list to read it does not
// select a row (#792). It can still drag or scroll from there. The driver calls
// it just before TapDown.
func (h *TouchHandler) CatchCoast(tapID int) {
	if h.caught == nil {
		h.caught = make(map[int]bool)
	}
	h.caught[tapID] = true
}

// WithEventTime runs f, which hands the handler one event (a TapDown,
// TapMove or TapUp, through whatever wraps them), as an event the platform
// saw at at. A driver whose platform stamps its touches (Android, iOS) passes
// that time, so a drag's speed and its DragEvent.Time (#752), and how long a
// touch was held (#2073), are measured on it rather than on when the app got
// round to the event. A zero at is the handler's clock, as without it. It
// wraps a call instead of adding timed variants of the three, so that a
// canvas's own TapDown still runs.
func (h *TouchHandler) WithEventTime(at time.Time, f func()) {
	h.eventAt = at
	defer func() { h.eventAt = time.Time{} }()
	f()
}

// TapDown handles a pointer-down event.
func (h *TouchHandler) TapDown(pos geo.Position, tapID int) {
	h.trackContact(tapID, pos)
	if h.startPinch(tapID) {
		return
	}
	h.tapDownSingle(pos, tapID)
}

// tapDownSingle is TapDown for a contact handled on its own, not as part of a
// two-finger gesture — also used when such a gesture dissolves (pinch.go).
func (h *TouchHandler) tapDownSingle(pos geo.Position, tapID int) {
	delete(h.unfocusOnTap, tapID)
	h.LastTapDown[tapID] = h.touchTime()
	if h.Busy != nil {
		h.busyAtTapDown[tapID] = h.Busy()
	}
	h.LastTapDownPos[tapID] = pos
	h.trackVelocity(tapID, pos, true)
	// A drag or scroll belongs to the finger that started it (#1529): another
	// finger landing leaves it going. One whose finger is no longer down is
	// ended, as is one this same id started, which shows its release was
	// lost. Both end as TapCancel ends them: the drag gets its DragEnd, so a
	// widget that commits on it is not left mid-drag (#417), and the scroll
	// stops where it stands, with no momentum.
	if h.Dragging != nil && !h.otherDown(h.draggingID, tapID) {
		h.Dragging.DragEnd()
		h.Dragging = nil
		h.draggingID = 0
	}
	if h.scrolling && !h.otherDown(h.scrollingID, tapID) {
		h.scrolling = false
		h.scrollingID = 0
	}

	// Tap-through overlays (pre-rebrand tracker #472/#569): when the top overlay opted in and the
	// press lands outside its content, dismiss it now so the hit tests below
	// (and the following TapUp) resolve this same press against the layer
	// beneath — the mobile mirror of the desktop driver's
	// dismissTapThroughOverlay. Matched structurally to avoid a widget import.
	if c := h.Finder.CanvasForTouch(); c != nil {
		if td, ok := c.Overlays().Top().(interface {
			TapThroughDismiss(geo.Position) bool
		}); ok {
			td.TapThroughDismiss(pos)
		}
	}

	// Long-press tooltip (pre-rebrand tracker #827): arm the ToolTipable under the finger. The
	// tooltip controller's own show-delay doubles as the press-and-hold
	// threshold — a quick tap's TapUp cancels it before it appears, while a hold
	// past the delay reveals the bubble (the touch mirror of the desktop hover
	// path, which shows a tooltip after the same delay). A nil target clears any
	// stale tooltip from a previous touch.
	if c := h.Finder.CanvasForTouch(); c != nil {
		tipObj, _, _ := h.Finder.FindObjectAtPositionMatching(pos, func(object core.CanvasObject) bool {
			tt, ok := object.(core.ToolTipable)
			return ok && tt.ToolTip() != ""
		})
		core.NotifyToolTip(tipObj, c)
	}

	co, objPos, layer := h.findPressable(pos, func(object core.CanvasObject) bool {
		switch object.(type) {
		case mobile.Touchable, event.Focusable:
			return true
		}
		return false
	})

	if c := h.Finder.CanvasForTouch(); c != nil {
		if h.focusedAtDown == nil {
			h.focusedAtDown = make(map[int]event.Focusable)
		}
		h.focusedAtDown[tapID] = c.Focused()
	}
	if wid, ok := co.(mobile.Touchable); ok {
		touchEv := &mobile.TouchEvent{}
		touchEv.Position = objPos
		touchEv.AbsolutePosition = pos
		wid.TouchDown(touchEv)
		h.Touched[tapID] = wid
	}

	if layer != 1 { // 0 - overlay, 1 - window head / menu, 2 - content
		canvas := h.Finder.CanvasForTouch()
		if wid, ok := co.(event.Focusable); !ok || wid != canvas.Focused() {
			// Objects that adjust the focused widget (selection handles) opt
			// out of the unfocus, so touching them doesn't yank the keyboard
			// away from the editor they serve. Matched structurally to avoid
			// a widget import (like TapThroughDismiss above).
			if rf, ok := co.(interface{ RetainsFocus() bool }); !ok || !rf.RetainsFocus() {
				h.markUnfocusOnTap(tapID)
			}
		}
	}

	if !h.caught[tapID] {
		h.armLongPress(pos, tapID)
	}
}

// otherDown reports whether owner, the contact a drag or scroll belongs to, is
// still down and is not tapID.
func (h *TouchHandler) otherDown(owner, tapID int) bool {
	_, down := h.contacts[owner]
	return down && owner != tapID
}

// spendContact makes tapID, a finger that moved while another finger drags,
// spent (#1529): only one drag runs at a time, and this one is the other
// finger's. Whatever the finger had started on its own ends, and like a
// pinch's fingers it starts nothing until it lifts, and its release taps and
// presses nothing.
func (h *TouchHandler) spendContact(tapID int, pos geo.Position) {
	h.hideToolTip()
	h.cancelLongPress(tapID)
	delete(h.unfocusOnTap, tapID)
	if wid := h.Touched[tapID]; wid != nil {
		touchEv := &mobile.TouchEvent{}
		touchEv.Position = pos
		touchEv.AbsolutePosition = pos
		wid.TouchCancel(touchEv)
		h.Touched[tapID] = nil
	}
	h.pinchSpent[tapID] = true
}

// cancelTouched sends TouchCancel to the Touchable contact tapID went down
// on, unless it is keep, when the contact latches a scroll, or a drag of
// another object. The content then moves with the finger, so the finger stays
// over a button it scrolls a list by, and the button kept showing a press it
// will never be tapped by (#1085). A drag of the Touchable itself, such as an
// entry's, is its own gesture and goes on.
func (h *TouchHandler) cancelTouched(tapID int, keep core.CanvasObject) {
	t := h.Touched[tapID]
	if t == nil {
		return
	}
	if obj, ok := t.(core.CanvasObject); ok && obj == keep {
		return
	}
	touchEv := &mobile.TouchEvent{}
	touchEv.AbsolutePosition = h.LastTapDownPos[tapID]
	t.TouchCancel(touchEv)
	h.Touched[tapID] = nil
}

// markUnfocusOnTap records that the contact went down away from the focused
// widget (see unfocusOnTap).
func (h *TouchHandler) markUnfocusOnTap(tapID int) {
	if h.unfocusOnTap == nil {
		h.unfocusOnTap = make(map[int]bool)
	}
	h.unfocusOnTap[tapID] = true
}

// armLongPress schedules a hold-fire long-press for the touch that just went
// down. The pending fire is cancelled by lifting the finger or moving it past
// the tap slop; see LongPressCallback.
func (h *TouchHandler) armLongPress(pos geo.Position, tapID int) {
	if h.LongPressCallback == nil {
		return
	}
	h.TouchCancelLock.Lock()
	h.longPressGen++
	seq := h.longPressGen
	h.longPressArmed[tapID] = seq
	h.holdTimer[tapID] = seq
	delete(h.longPressFired, tapID)
	h.TouchCancelLock.Unlock()
	h.fireLongPressAfter(TapSecondaryDelay, pos, tapID, seq)
}

func (h *TouchHandler) fireLongPressAfter(delay time.Duration, pos geo.Position, tapID, seq int) {
	fire := func() { h.fireLongPress(pos, tapID, seq) }
	time.AfterFunc(delay, func() { h.runOnEvents(fire, true) })
}

// runOnEvents runs f on the event goroutine, called from a timer's. With
// afterInput, the input already waiting is handled first, if the driver can
// tell (AfterQueuedInput).
func (h *TouchHandler) runOnEvents(f func(), afterInput bool) {
	if afterInput && h.AfterQueuedInput != nil {
		h.AfterQueuedInput(f)
		return
	}
	if h.DoOnEvents != nil {
		h.DoOnEvents(f)
		return
	}
	bellui.CurrentApp().Driver().DoFromGoroutine(f, true)
}

// heldLong reports whether the touch being released was down long enough for a
// long press.
func (h *TouchHandler) heldLong(tapID int) bool {
	if h.eventAt.IsZero() && h.AfterQueuedInput != nil && h.LongPressCallback != nil {
		// No platform time, so the clock would count the time the release
		// waited for a busy app. The hold timer does not: it lets waiting input
		// go first, so one still to be handled means a tap (#2077).
		h.TouchCancelLock.Lock()
		defer h.TouchCancelLock.Unlock()
		_, waiting := h.holdTimer[tapID]
		return !waiting
	}
	return h.heldFor(tapID) >= TapSecondaryDelay
}

// heldFor is how long the touch has been down, less the time the driver was
// busy meanwhile.
func (h *TouchHandler) heldFor(tapID int) time.Duration {
	held := h.touchTime().Sub(h.LastTapDown[tapID])
	if h.Busy != nil {
		held -= h.Busy() - h.busyAtTapDown[tapID]
	}
	return held
}

// fireLongPress runs on the event goroutine when the hold timer elapses. It
// dispatches LongPressed to the LongPressable under the still-stationary
// finger, if any; otherwise the touch keeps its release-time handling.
func (h *TouchHandler) fireLongPress(pos geo.Position, tapID, seq int) {
	h.TouchCancelLock.Lock()
	current, armed := h.longPressArmed[tapID]
	if armed && current == seq && h.Busy != nil {
		// The timer ran on while the driver was busy. Wait out the rest: the
		// release may be in the queue behind this (#2071).
		if left := TapSecondaryDelay - h.heldFor(tapID); left > 0 {
			h.TouchCancelLock.Unlock()
			h.fireLongPressAfter(left, pos, tapID, seq)
			return
		}
	}
	if h.holdTimer[tapID] == seq {
		delete(h.holdTimer, tapID)
	}
	if armed && current == seq {
		delete(h.longPressArmed, tapID) // this timer has resolved, whatever it decides below
	}
	h.TouchCancelLock.Unlock()
	if !armed || current != seq || h.Dragging != nil {
		return // lifted, moved, or re-pressed since armed
	}

	co, objPos, _ := h.findPressable(pos, func(object core.CanvasObject) bool {
		_, ok := object.(event.LongPressable)
		return ok
	})
	wid, ok := co.(event.LongPressable)
	if !ok {
		return
	}

	h.TouchCancelLock.Lock()
	h.longPressFired[tapID] = true
	h.TouchCancelLock.Unlock()
	ev := &event.PointEvent{
		Position:         objPos,
		AbsolutePosition: pos,
	}
	h.LongPressCallback(wid, ev)
}

// cancelLongPress invalidates any pending hold-fire for the touch. The armed
// generation is dropped rather than bumped, so the entry does not outlive the
// contact — and since generations are never reused, a timer armed before this
// call can never match a later arming of the same id.
func (h *TouchHandler) cancelLongPress(tapID int) {
	if h.longPressArmed == nil {
		return
	}
	h.TouchCancelLock.Lock()
	delete(h.longPressArmed, tapID)
	h.TouchCancelLock.Unlock()
}

// hideToolTip dismisses any pending or visible long-press tooltip (pre-rebrand tracker #827). Called
// when the touch ends or turns into a drag, so a tooltip never lingers past the
// gesture that summoned it.
func (h *TouchHandler) hideToolTip() {
	if c := h.Finder.CanvasForTouch(); c != nil {
		core.NotifyToolTip(nil, c)
	}
}

// TapMove handles a pointer-move event (potential drag).
func (h *TouchHandler) TapMove(pos geo.Position, tapID int,
	dragCallback func(event.Draggable, *event.DragEvent),
) {
	h.tapMove(pos, tapID, dragCallback, false)
}

// tapMove is TapMove. decideNow chooses the contact's drag or scroll from
// the movement so far, however short: its release does so for a contact that
// lifted before TapDecideDistance (#1589).
func (h *TouchHandler) tapMove(pos geo.Position, tapID int,
	dragCallback func(event.Draggable, *event.DragEvent), decideNow bool,
) {
	if h.pinchMove(pos, tapID) {
		return
	}
	previousPos := h.LastTapDownPos[tapID]
	deltaX := pos.X - previousPos.X
	deltaY := pos.Y - previousPos.Y

	scrollingThis := h.scrolling && h.scrollingID == tapID
	draggingThis := h.Dragging != nil && h.draggingID == tapID
	if !draggingThis && !scrollingThis && (math.Abs(float64(deltaX)) < TapMoveThreshold && math.Abs(float64(deltaY)) < TapMoveThreshold) {
		return
	}
	if h.Dragging != nil && !draggingThis {
		h.spendContact(tapID, pos) // another finger's drag: this one neither moves it nor starts one (#1529)
		return
	}
	if !draggingThis && !scrollingThis && !decideNow &&
		math.Abs(float64(deltaX)) < TapDecideDistance && math.Abs(float64(deltaY)) < TapDecideDistance {
		// Past the tap slop: no longer a hold or a tooltip, but which way it
		// goes waits for TapDecideDistance. LastTapDownPos stays where the
		// finger landed, so the first drag or scroll step carries the whole
		// movement and decides from it (#1589).
		h.hideToolTip()
		h.cancelLongPress(tapID)
		delete(h.unfocusOnTap, tapID)
		h.undecided[tapID] = true
		return
	}
	delete(h.undecided, tapID)

	// The finger moved past the tap slop — this is a drag/scroll, not a
	// press-and-hold, so cancel any pending tooltip and hold-fire long-press.
	// It keeps the focus, and the keyboard, too (#654).
	h.hideToolTip()
	h.cancelLongPress(tapID)
	delete(h.unfocusOnTap, tapID)
	h.LastTapDownPos[tapID] = pos
	offset := geo.Delta{DX: deltaX, DY: deltaY}
	h.LastTapDelta[tapID] = offset
	h.trackVelocity(tapID, pos, false)

	co, objPos := h.findDraggable(pos, func(object core.CanvasObject) bool {
		if _, ok := object.(event.Draggable); ok {
			return true
		} else if _, ok := object.(mobile.Touchable); ok {
			return true
		}
		return false
	})

	if h.Touched[tapID] != nil {
		if touch, ok := co.(mobile.Touchable); !ok || h.Touched[tapID] != touch {
			touchEv := &mobile.TouchEvent{}
			touchEv.Position = objPos
			touchEv.AbsolutePosition = pos
			h.Touched[tapID].TouchCancel(touchEv)
			h.Touched[tapID] = nil
		}
	}

	if h.Dragging == nil {
		if scrollingThis {
			h.ScrollCallback(h.scrollOrigin, offset)
			return
		}
		// Latch the drag target at the gesture origin, not the current finger
		// position (matching the desktop driver): a fast first move can jump
		// clear across a small Draggable — a selection handle, a slider thumb —
		// and would otherwise start dragging whatever lies beyond it (pre-rebrand tracker #945
		// device finding). The target is the innermost Draggable there that
		// claims a drag this way (event.DragClaimer, #662): a carousel leaves
		// an upward drag to the scroll around it.
		claims := h.dragClaims(tapID, offset)
		dragCo, dragPos := co, objPos
		if originCo, originPos := h.findDraggable(previousPos, claims); originCo != nil {
			dragCo, dragPos = originCo, originPos
		} else if co != nil && !claims(co) {
			dragCo = nil
		}
		if drag, ok := dragCo.(event.Draggable); ok {
			h.Dragging = drag
			h.draggingID = tapID
			h.DragOffset = previousPos.Subtract(dragPos)
			h.DragStart = dragCo.Position()
			h.cancelTouched(tapID, dragCo)
		} else {
			h.tryLatchScroll(previousPos, offset, tapID)
			if h.scrolling && h.scrollingID == tapID {
				h.cancelTouched(tapID, nil)
			}
			return
		}
	}

	ev := &event.DragEvent{Time: h.clock()}
	draggedObjDelta := h.DragStart.Subtract(h.Dragging.(core.CanvasObject).Position())
	ev.Position = pos.Subtract(h.DragOffset).Add(draggedObjDelta)
	ev.AbsolutePosition = pos // the glfw driver sets it on mouse drags too
	ev.Dragged = offset

	dragCallback(h.Dragging, ev)
}

// DragUsed reports whether a drag by delta that contact tapID began at origin
// would drag something there, and changes nothing. A web page asks it before
// the browser scrolls the page with the finger (#2129).
func (h *TouchHandler) DragUsed(origin geo.Position, delta geo.Delta, tapID int) bool {
	co, _ := h.findDraggable(origin, h.dragClaims(tapID, delta))
	return co != nil
}

// dragClaims returns the hit test that picks the drag target for contact
// tapID, whose first move past the slop is delta: a Draggable that is not an
// event.DragClaimer, or one that claims delta. A drag after a hold-fired
// long-press is not offered (the held finger drags what it picked up), so any
// Draggable takes it.
func (h *TouchHandler) dragClaims(tapID int, delta geo.Delta) func(core.CanvasObject) bool {
	h.TouchCancelLock.Lock()
	held := h.longPressFired[tapID]
	h.TouchCancelLock.Unlock()
	return func(object core.CanvasObject) bool {
		if _, ok := object.(event.Draggable); !ok {
			return false
		}
		if c, ok := object.(event.DragClaimer); ok && !held {
			return c.ClaimsDrag(delta)
		}
		return true
	}
}

// tryLatchScroll begins a scroll gesture for a drag that latched no Draggable
// (#291): if the driver opted in and an event.Scrollable sits under the gesture
// origin, the contact becomes a scroll session and this first past-the-slop
// move is dispatched. The origin is latched like a drag target's — the finger
// may wander off the scroller mid-gesture and content keeps following it. Only
// the existence of a Scrollable is tested here; the driver's dispatch re-walks
// the scrollables under the origin per delta, propagating to outer scrollers
// when the inner one is at its boundary.
func (h *TouchHandler) tryLatchScroll(origin geo.Position, offset geo.Delta, tapID int) {
	if h.ScrollCallback == nil || h.scrolling {
		return
	}
	co, _, _ := h.Finder.FindObjectAtPositionMatching(origin, func(object core.CanvasObject) bool {
		_, ok := object.(event.Scrollable)
		return ok
	})
	if co == nil {
		return
	}
	h.scrolling = true
	h.scrollingID = tapID
	h.scrollOrigin = origin
	h.scrollSession++
	h.ScrollCallback(origin, offset)
}

// decideAtRelease chooses the drag or scroll of a contact that lifts before
// TapDecideDistance, from the movement it made, as the tap slop alone used to
// choose it, so the rest of TapUp ends what that started (#1589). A contact
// already decided, or one that never left the tap slop, is left alone.
func (h *TouchHandler) decideAtRelease(pos geo.Position, tapID int) {
	if h.undecided[tapID] {
		h.tapMove(pos, tapID, func(wid event.Draggable, ev *event.DragEvent) { wid.Dragged(ev) }, true)
	}
}

// TapUp handles a pointer-up event (tap, secondary tap, long-press, or drag end).
func (h *TouchHandler) TapUp(pos geo.Position, tapID int,
	tapCallback func(event.Tappable, *event.PointEvent),
	tapAltCallback func(event.SecondaryTappable, *event.PointEvent),
	longPressCallback func(event.LongPressable, *event.PointEvent),
	doubleTapCallback func(event.DoubleTappable, *event.PointEvent),
	dragCallback func(event.Draggable, *event.DragEvent),
) {
	if h.pinchRelease(tapID, true) {
		return
	}
	h.decideAtRelease(pos, tapID)
	// The gesture is over: dismiss any long-press tooltip it summoned (pre-rebrand tracker #827)
	// and cancel any pending hold-fire, whatever kind of tap/drag it turns
	// out to be.
	h.hideToolTip()
	h.cancelLongPress(tapID)
	h.TouchCancelLock.Lock()
	longPressed := h.longPressFired[tapID]
	delete(h.longPressFired, tapID)
	h.TouchCancelLock.Unlock()
	defer h.forgetTouch(tapID) // the contact is gone whichever branch dispatches it

	// A touch that never moved past the tap slop is a tap: one away from the
	// focused widget takes its focus now, before anything it tapped can take
	// the focus itself.
	if h.unfocusOnTap[tapID] {
		if c := h.Finder.CanvasForTouch(); c != nil {
			c.Unfocus()
		}
	}

	// Pre-hook for platform-specific handling (e.g., mobile menu dismissal).
	if h.OnTapUp != nil && h.OnTapUp(pos) {
		return
	}

	if h.scrolling && h.scrollingID == tapID {
		h.scrolling = false
		h.scrollingID = 0
		if h.ScrollEndCallback != nil {
			h.ScrollEndCallback(h.scrollOrigin, h.releaseSeed(tapID, pos))
		}
		return // a scroll gesture's release is not a tap
	}

	if h.Dragging != nil && h.draggingID == tapID {
		// The release's Dragged is not a move — the last move was dispatched
		// already — but the momentum seed for a driver that coasts the drag
		// (DragCoast): the finger's speed at release, not its last move (#751).
		ev := &event.DragEvent{Dragged: h.releaseSeed(tapID, pos), Time: h.clock()}
		draggedObjDelta := h.DragStart.Subtract(h.Dragging.(core.CanvasObject).Position())
		ev.Position = pos.Subtract(h.DragOffset).Add(draggedObjDelta)
		ev.AbsolutePosition = pos
		dragCallback(h.Dragging, ev)

		h.Dragging = nil
		h.draggingID = 0
		return
	}

	long := h.heldLong(tapID)

	co, objPos, _ := h.findPressable(pos, func(object core.CanvasObject) bool {
		if _, ok := object.(event.Tappable); ok {
			return true
		} else if _, ok := object.(event.SecondaryTappable); ok {
			return true
		} else if _, ok := object.(event.LongPressable); ok {
			return true
		} else if _, ok := object.(mobile.Touchable); ok {
			return true
		} else if _, ok := object.(event.DoubleTappable); ok {
			return true
		}
		return false
	})

	if wid, ok := co.(mobile.Touchable); ok {
		touchEv := &mobile.TouchEvent{}
		touchEv.Position = objPos
		touchEv.AbsolutePosition = pos
		wid.TouchUp(touchEv)
		h.Touched[tapID] = nil
	}
	if h.caught[tapID] {
		return // it stopped moving content: no tap (#792)
	}
	if f, ok := co.(event.Focusable); ok && h.OnTapFocused != nil {
		if c := h.Finder.CanvasForTouch(); c != nil && c.Focused() == f && h.focusedAtDown[tapID] == f {
			h.OnTapFocused(f)
		}
	}

	ev := &event.PointEvent{
		Position:         objPos,
		AbsolutePosition: pos,
	}

	if longPressed {
		// The hold already dispatched LongPressed; releasing in place now
		// offers the secondary-tap surface (e.g. the Entry context menu),
		// matching the native pattern of the toolbar appearing on lift.
		if wid, ok := co.(event.SecondaryTappable); ok {
			tapAltCallback(wid, ev)
		}
		return
	}

	if !long {
		if _, ok := co.(event.DoubleTappable); ok {
			h.tapDoubleTappable(&waitingTap{co: co, ev: ev, at: h.eventAt, tapped: tapCallback}, doubleTapCallback)
		} else {
			if wid, ok := co.(event.Tappable); ok {
				tapCallback(wid, ev)
			}
		}
	} else {
		if wid, ok := co.(event.LongPressable); ok {
			longPressCallback(wid, ev)
		} else if wid, ok := co.(event.SecondaryTappable); ok {
			tapAltCallback(wid, ev)
		}
	}
}

// TapCancel handles a system-cancelled touch sequence (the desktop driver's
// glfw TouchCancel, #266): the system took the contact over — e.g. a palm
// rejection or an edge gesture — so the gesture must end without dispatching
// any tap. A pending hold-fire and tooltip are cancelled, a Touchable gets
// TouchCancel, and a drag this contact latched gets DragEnd (the drag's effect
// so far stands; there is no undo protocol for Draggable) — a drag some other
// contact owns is left alone, which is the point of a palm rejection arriving
// mid-drag. pos is the last known contact position — it may be zero where the
// platform does not report one, so it is used for the cancel event only, never
// for hit testing.
func (h *TouchHandler) TapCancel(pos geo.Position, tapID int) {
	if h.pinchRelease(tapID, false) {
		return
	}
	h.hideToolTip()
	h.cancelLongPress(tapID)
	h.TouchCancelLock.Lock()
	delete(h.longPressFired, tapID)
	h.TouchCancelLock.Unlock()

	if wid := h.Touched[tapID]; wid != nil {
		touchEv := &mobile.TouchEvent{}
		touchEv.Position = pos
		touchEv.AbsolutePosition = pos
		wid.TouchCancel(touchEv)
	}
	if h.Dragging != nil && h.draggingID == tapID {
		h.Dragging.DragEnd()
		h.Dragging = nil
		h.draggingID = 0
	}
	if h.scrolling && h.scrollingID == tapID {
		// The scroll this contact latched ends where it stands — no momentum
		// seeded from a contact the system took over.
		h.scrolling = false
		h.scrollingID = 0
	}
	h.forgetTouch(tapID)
}

// forgetTouch drops the per-contact state of a finished sequence. Touch ids are
// not recycled everywhere the handler runs — Windows reports a fresh WM_POINTER
// id per contact (#266) — so entries left behind would grow these maps for the
// life of the process.
func (h *TouchHandler) forgetTouch(tapID int) {
	delete(h.caught, tapID)
	delete(h.focusedAtDown, tapID)
	delete(h.unfocusOnTap, tapID)
	delete(h.undecided, tapID)
	delete(h.LastTapDown, tapID)
	delete(h.busyAtTapDown, tapID)
	delete(h.LastTapDownPos, tapID)
	delete(h.LastTapDelta, tapID)
	delete(h.Touched, tapID)
	delete(h.velocity, tapID)
	h.TouchCancelLock.Lock()
	delete(h.holdTimer, tapID)
	h.TouchCancelLock.Unlock()
}

// CancelPendingTap abandons a tap that still waits for a second one. Call it
// when the canvas those taps were dispatched against goes away — a window
// closing, a driver shutting down (#310).
func (h *TouchHandler) CancelPendingTap() {
	h.TouchCancelLock.Lock()
	h.waitingTap = nil
	h.TouchCancelLock.Unlock()
}

// tapTargetLive reports whether co is still on the canvas the taps came from.
//
// A pending double-tap outlives its own gesture by TapDoubleDelay, and in that
// window the object can be dismissed — a dialog closed, an overlay popped —
// leaving a widget whose renderer the cache has destroyed. Calling Tapped on it
// then dereferences freed state (#310). Nothing cancels on that path, because
// the canvas itself is still alive, so the check has to be here.
func (h *TouchHandler) tapTargetLive(co core.CanvasObject) bool {
	if h.Finder == nil {
		return true // no finder to ask — behave as before
	}
	c := h.Finder.CanvasForTouch()
	if c == nil {
		return false
	}

	found := false
	seek := func(o core.CanvasObject, _, _ geo.Position, _ geo.Size) bool {
		if o == co {
			found = true
		}
		return found
	}

	driver.WalkVisibleObjectTree(c.Content(), seek, nil)
	if found {
		return true
	}
	for _, o := range c.Overlays().List() {
		driver.WalkVisibleObjectTree(o, seek, nil)
		if found {
			return true
		}
	}
	return false
}

// waitingTap is a tap on a DoubleTappable, delivered as a tap only once no
// second one can make it a double tap.
type waitingTap struct {
	co     core.CanvasObject
	ev     *event.PointEvent
	at     time.Time // when the platform saw the release; zero if it gave no time
	tapped func(event.Tappable, *event.PointEvent)
}

// doubles reports whether second makes a double tap with t. Their platform
// times decide when both have one: the app may be handling them long after
// they happened, and closer together (#2078). Without them, second came before
// t's timer was handled, which is all there is to go by.
func (t *waitingTap) doubles(second *waitingTap) bool {
	if t.co != second.co {
		return false
	}
	return t.at.IsZero() || second.at.IsZero() || second.at.Sub(t.at) < TapDoubleDelay
}

// tapDoubleTappable handles a tap on a DoubleTappable: the second of a double
// tap, or one that now waits for its second. The wait is recorded here and not
// by its timer, since the second tap may be handled right after this (#2078).
func (h *TouchHandler) tapDoubleTappable(tap *waitingTap, doubleTapped func(event.DoubleTappable, *event.PointEvent)) {
	h.TouchCancelLock.Lock()
	first := h.waitingTap
	double := first != nil && first.doubles(tap)
	if double {
		h.waitingTap = nil
	} else {
		h.waitingTap = tap
	}
	h.TouchCancelLock.Unlock()

	if double {
		doubleTapped(first.co.(event.DoubleTappable), first.ev)
		return
	}
	// With platform times the timer lets a second tap that is waiting go first,
	// and its time decides. Without them it does not: two slow taps, both
	// waiting, would count as a double tap.
	time.AfterFunc(TapDoubleDelay, func() {
		h.runOnEvents(func() { h.endTapWait(tap) }, !tap.at.IsZero())
	})
	if first != nil {
		h.deliverTap(first) // this tap is not its second, so nothing else will be
	}
}

// endTapWait delivers tap as a tap, unless it was the first of a double tap,
// already delivered, or abandoned (CancelPendingTap).
func (h *TouchHandler) endTapWait(tap *waitingTap) {
	h.TouchCancelLock.Lock()
	waiting := h.waitingTap == tap
	if waiting {
		h.waitingTap = nil
	}
	h.TouchCancelLock.Unlock()
	if waiting {
		h.deliverTap(tap)
	}
}

// deliverTap taps the object tap was on, if it has not left the tree since
// (#310).
func (h *TouchHandler) deliverTap(tap *waitingTap) {
	if wid, ok := tap.co.(event.Tappable); ok && h.tapTargetLive(tap.co) {
		tap.tapped(wid, tap.ev)
	}
}

// DragDecay implements momentum-based scroll decay after a drag ends.
// Call this from a ticker/animation callback, passing the last drag delta.
// Returns the decayed delta, or zero if below threshold.
func DragDecay(delta geo.Delta) geo.Delta {
	dx := delta.DX * TapMoveDecay
	dy := delta.DY * TapMoveDecay
	if math.Abs(float64(dx)) < TapMoveEndThreshold && math.Abs(float64(dy)) < TapMoveEndThreshold {
		return geo.Delta{}
	}
	return geo.Delta{DX: dx, DY: dy}
}
