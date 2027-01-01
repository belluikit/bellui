//go:build !no_glfw && !ci && !mobile && !wasm

package glfw

import (
	"image/color"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/driver/common"
	"github.com/belluikit/bellui/v2/widget"

	"github.com/belluikit/glfw"
)

// touchLongPressableObject records the full gesture vocabulary a touchscreen can
// reach, so the tests can tell hold-fire long-press, tap and secondary tap
// apart (#266/#758).
//
// The hold-fire arrives through bellui.CurrentApp().Driver().DoFromGoroutine,
// which in this test binary is the *test* driver (bellui/test's init makes it
// the current app, while the windows here are real glfw ones) — it runs the
// dispatch inline on the hold timer's goroutine instead of hopping onto the
// glfw main thread as the real driver does. So the long-press count is written
// off-main and must be guarded, or the assertions race it.
type touchLongPressableObject struct {
	*canvas.Rectangle
	tappable
	longPressLock   sync.Mutex
	longPressEvents []any
}

var _ event.LongPressable = (*touchLongPressableObject)(nil)

func (l *touchLongPressableObject) LongPressed(e *event.PointEvent) {
	l.longPressLock.Lock()
	defer l.longPressLock.Unlock()
	l.longPressEvents = append(l.longPressEvents, e)
}

// longPresses is the guarded read of the events LongPressed records.
func (l *touchLongPressableObject) longPresses() []any {
	l.longPressLock.Lock()
	defer l.longPressLock.Unlock()
	return append([]any(nil), l.longPressEvents...)
}

func TestWindow_TouchTap(t *testing.T) {
	if onLoop(t, TestWindow_TouchTap) {
		return
	}
	w := createWindow("Test")
	prop := canvas.NewRectangle(color.White)
	prop.SetMinSize(geo.NewSize(100, 100))
	o := &tappableObject{Rectangle: canvas.NewRectangle(color.White)}
	w.SetContent(container.NewStack(prop, o))
	repaintWindow(w)

	inLoop(func() {
		w.touchEvent(w.viewport, 1, glfw.TouchBegin, 50, 60)
		w.touchEvent(w.viewport, 1, glfw.TouchEnd, 50, 60)

		assert.Nil(t, o.popSecondaryTapEvent(), "no secondary tap from a quick touch")
		if e, _ := o.popTapEvent().(*event.PointEvent); assert.NotNil(t, e, "touch tap dispatched") {
			assert.Equal(t, geo.NewPos(50, 60), e.AbsolutePosition)
			assert.Equal(t, geo.NewPos(46, 56), e.Position)
		}
	})
}

func TestWindow_TouchLongPress_HoldFire(t *testing.T) {
	if onLoop(t, TestWindow_TouchLongPress_HoldFire) {
		return
	}
	w := createWindow("Test")
	prop := canvas.NewRectangle(color.White)
	prop.SetMinSize(geo.NewSize(100, 100))
	o := &touchLongPressableObject{Rectangle: canvas.NewRectangle(color.White)}
	w.SetContent(container.NewStack(prop, o))
	repaintWindow(w)

	inLoop(func() {
		w.touchEvent(w.viewport, 1, glfw.TouchBegin, 50, 60)
	})

	// The hold timer fires at TapSecondaryDelay off the event goroutine and
	// hops back via DoFromGoroutine; sleep outside runOnMain so the loop can
	// service it.
	pause(common.TapSecondaryDelay + 150*time.Millisecond)

	inLoop(func() {
		assert.Len(t, o.longPresses(), 1, "LongPressed hold-fired while the finger is still down")

		w.touchEvent(w.viewport, 1, glfw.TouchEnd, 50, 60)
		assert.Nil(t, o.popTapEvent(), "the release of a hold-fired touch never delivers Tapped")
		assert.NotNil(t, o.popSecondaryTapEvent(), "release in place offers the secondary-tap surface")
	})
}

func TestWindow_TouchLongPress_SlopCancel(t *testing.T) {
	if onLoop(t, TestWindow_TouchLongPress_SlopCancel) {
		return
	}
	w := createWindow("Test")
	prop := canvas.NewRectangle(color.White)
	prop.SetMinSize(geo.NewSize(100, 100))
	o := &touchLongPressableObject{Rectangle: canvas.NewRectangle(color.White)}
	w.SetContent(container.NewStack(prop, o))
	repaintWindow(w)

	inLoop(func() {
		w.touchEvent(w.viewport, 1, glfw.TouchBegin, 50, 60)
		w.touchEvent(w.viewport, 1, glfw.TouchMove, 70, 80) // past the tap slop
	})

	pause(common.TapSecondaryDelay + 150*time.Millisecond)

	inLoop(func() {
		assert.Empty(t, o.longPresses(), "movement past the slop cancels the pending hold-fire")
		w.touchEvent(w.viewport, 1, glfw.TouchEnd, 70, 80)
	})
}

func TestWindow_TouchDrag_EndAndCancel(t *testing.T) {
	if onLoop(t, TestWindow_TouchDrag_EndAndCancel) {
		return
	}
	w := createWindow("Test")
	prop := canvas.NewRectangle(color.White)
	prop.SetMinSize(geo.NewSize(100, 100))
	o := &draggableTappableObject{Rectangle: canvas.NewRectangle(color.White)}
	w.SetContent(container.NewStack(prop, o))
	repaintWindow(w)

	inLoop(func() {
		// Drag ended by a normal release: Dragged then DragEnd, and the
		// release is not a tap.
		w.touchEvent(w.viewport, 1, glfw.TouchBegin, 50, 60)
		w.touchEvent(w.viewport, 1, glfw.TouchMove, 60, 70)
		assert.Len(t, o.events, 1, "drag dispatched once past the slop")
		w.touchEvent(w.viewport, 1, glfw.TouchEnd, 60, 70)
		assert.Len(t, o.endEvents, 1, "DragEnd on release")
		assert.Nil(t, o.popTapEvent(), "a drag's release is not a tap")

		// Drag ended by a system cancel: DragEnd still delivered, no tap.
		w.touchEvent(w.viewport, 2, glfw.TouchBegin, 50, 60)
		w.touchEvent(w.viewport, 2, glfw.TouchMove, 60, 70)
		w.touchEvent(w.viewport, 2, glfw.TouchCancel, 60, 70)
		assert.Len(t, o.endEvents, 2, "DragEnd on system cancel")
		assert.Nil(t, o.popTapEvent(), "a cancelled touch is not a tap")
	})
}

// touchVocabularyObject offers the desktop-mouse surfaces alongside the tap
// one, so a touch can be checked against the vocabulary it is documented to
// dispatch: the mobile one, never hover or desktop.Mouseable (#266).
type touchVocabularyObject struct {
	*canvas.Rectangle
	tappable
	hoverable
	mouseable
}

func TestWindow_TouchDispatchesMobileVocabularyOnly(t *testing.T) {
	if onLoop(t, TestWindow_TouchDispatchesMobileVocabularyOnly) {
		return
	}
	w := createWindow("Test")
	prop := canvas.NewRectangle(color.White)
	prop.SetMinSize(geo.NewSize(100, 100))
	o := &touchVocabularyObject{Rectangle: canvas.NewRectangle(color.White)}
	w.SetContent(container.NewStack(prop, o))
	repaintWindow(w)

	inLoop(func() {
		w.touchEvent(w.viewport, 1, glfw.TouchBegin, 50, 60)
		w.touchEvent(w.viewport, 1, glfw.TouchMove, 51, 61) // inside the tap slop
		w.touchEvent(w.viewport, 1, glfw.TouchEnd, 51, 61)

		assert.NotNil(t, o.popTapEvent(), "touch taps the object")
		assert.Nil(t, o.popMouseInEvent(), "touch never hovers in")
		assert.Nil(t, o.popMouseMovedEvent(), "touch never hovers moved")
		assert.Nil(t, o.popMouseOutEvent(), "touch never hovers out")
		assert.Nil(t, o.popMouseEvent(), "touch never dispatches desktop.Mouseable")
	})
}

func TestWindow_TouchUnknownIDIgnored(t *testing.T) {
	if onLoop(t, TestWindow_TouchUnknownIDIgnored) {
		return
	}
	w := createWindow("Test")
	prop := canvas.NewRectangle(color.White)
	prop.SetMinSize(geo.NewSize(100, 100))
	o := &tappableObject{Rectangle: canvas.NewRectangle(color.White)}
	w.SetContent(container.NewStack(prop, o))
	repaintWindow(w)

	inLoop(func() {
		// A callback set mid-sequence delivers moves and ends for ids that
		// never began (see glfw.SetTouchCallback); they must be ignored.
		w.touchEvent(w.viewport, 7, glfw.TouchMove, 50, 60)
		w.touchEvent(w.viewport, 7, glfw.TouchEnd, 50, 60)
		w.touchEvent(w.viewport, 8, glfw.TouchCancel, 0, 0)

		assert.Nil(t, o.popTapEvent(), "an end without a begin is not a tap")
	})
}

func TestWindow_TouchScrollContent(t *testing.T) {
	if onLoop(t, TestWindow_TouchScrollContent) {
		return
	}
	w := createWindow("Test")
	prop := canvas.NewRectangle(color.White)
	prop.SetMinSize(geo.NewSize(100, 100))
	big := canvas.NewRectangle(color.White)
	big.SetMinSize(geo.NewSize(400, 400))
	tapObj := &tappableObject{Rectangle: canvas.NewRectangle(color.White)}
	scroll := container.NewScroll(container.NewStack(big, tapObj))
	w.SetContent(container.NewStack(prop, scroll))
	repaintWindow(w)

	inLoop(func() {
		// Desktop Scroll is not Draggable (#291): the drag latches no target,
		// becomes a scroll gesture, and the content follows the finger.
		w.touchEvent(w.viewport, 1, glfw.TouchBegin, 50, 60)
		w.touchEvent(w.viewport, 1, glfw.TouchMove, 50, 40)
		assert.Equal(t, float32(20), scroll.Offset().Y, "content follows the finger")
		assert.Equal(t, float32(0), scroll.Offset().X)

		// Once latched, moves below the tap slop still scroll — a slow finger
		// must not stutter.
		w.touchEvent(w.viewport, 1, glfw.TouchMove, 50, 39)
		assert.Equal(t, float32(21), scroll.Offset().Y, "small moves keep scrolling once latched")

		// The settling release (last delta under the momentum threshold) ends
		// the gesture in place, and is not a tap on the content.
		w.touchEvent(w.viewport, 1, glfw.TouchEnd, 50, 39)
		assert.Equal(t, float32(21), scroll.Offset().Y)
		assert.Nil(t, tapObj.popTapEvent(), "a scroll gesture's release is not a tap")
	})
}

func TestWindow_TouchScrollDraggablePriority(t *testing.T) {
	if onLoop(t, TestWindow_TouchScrollDraggablePriority) {
		return
	}
	w := createWindow("Test")
	prop := canvas.NewRectangle(color.White)
	prop.SetMinSize(geo.NewSize(100, 100))
	big := canvas.NewRectangle(color.White)
	big.SetMinSize(geo.NewSize(400, 400))
	drag := &draggableTappableObject{Rectangle: canvas.NewRectangle(color.White)}
	scroll := container.NewScroll(container.NewStack(big, drag))
	w.SetContent(container.NewStack(prop, scroll))
	repaintWindow(w)

	inLoop(func() {
		// A Draggable under the finger (thumb, slider, handle) still wins over
		// content scrolling.
		w.touchEvent(w.viewport, 1, glfw.TouchBegin, 50, 60)
		w.touchEvent(w.viewport, 1, glfw.TouchMove, 50, 40)
		w.touchEvent(w.viewport, 1, glfw.TouchEnd, 50, 40)

		assert.Len(t, drag.events, 1, "the Draggable latches the gesture")
		assert.Len(t, drag.endEvents, 1)
		assert.Equal(t, float32(0), scroll.Offset().Y, "no content scroll under a latched drag")
	})
}

func TestWindow_TouchScrollNestedPropagation(t *testing.T) {
	if onLoop(t, TestWindow_TouchScrollNestedPropagation) {
		return
	}
	w := createWindow("Test")
	prop := canvas.NewRectangle(color.White)
	prop.SetMinSize(geo.NewSize(100, 100))
	innerContent := canvas.NewRectangle(color.White)
	innerContent.SetMinSize(geo.NewSize(50, 50))
	inner := container.NewScroll(innerContent)
	big := canvas.NewRectangle(color.White)
	big.SetMinSize(geo.NewSize(400, 400))
	outer := container.NewScroll(container.NewStack(big, inner))
	w.SetContent(container.NewStack(prop, outer))
	repaintWindow(w)

	inLoop(func() {
		// The touch scroll rides the wheel's nested-propagation chain: the
		// inner scroller's content fits, so it reports not-consumed and the
		// outer one scrolls.
		w.touchEvent(w.viewport, 1, glfw.TouchBegin, 50, 60)
		w.touchEvent(w.viewport, 1, glfw.TouchMove, 50, 40)
		assert.Equal(t, float32(0), inner.Offset().Y, "fitting inner content does not consume")
		assert.Equal(t, float32(20), outer.Offset().Y, "the outer scroller consumes the propagated scroll")

		w.touchEvent(w.viewport, 1, glfw.TouchMove, 50, 39)
		w.touchEvent(w.viewport, 1, glfw.TouchEnd, 50, 39)
	})
}

func TestWindow_TouchScrollFlickMomentum(t *testing.T) {
	if onLoop(t, TestWindow_TouchScrollFlickMomentum) {
		return
	}
	w := createWindow("Test")
	prop := canvas.NewRectangle(color.White)
	prop.SetMinSize(geo.NewSize(100, 100))
	big := canvas.NewRectangle(color.White)
	big.SetMinSize(geo.NewSize(400, 400))
	scroll := container.NewScroll(big)
	w.SetContent(container.NewStack(prop, scroll))
	repaintWindow(w)

	inLoop(func() {
		w.touchEvent(w.viewport, 1, glfw.TouchBegin, 50, 70)
		w.touchEvent(w.viewport, 1, glfw.TouchMove, 50, 40) // a 30px flick
		assert.Equal(t, float32(30), scroll.Offset().Y)
		w.touchEvent(w.viewport, 1, glfw.TouchEnd, 50, 40)
	})

	// The flick's momentum keeps scrolling after the release, decaying per
	// tick. All reads hop to the main goroutine, where the momentum ticks run.
	deadline := time.Now().Add(3 * time.Second)
	continued := false
	for time.Now().Before(deadline) {
		var off float32
		inLoop(func() { off = scroll.Offset().Y })
		if off > 100 {
			continued = true
			break
		}
		pause(20 * time.Millisecond)
	}
	assert.True(t, continued, "flick momentum continues scrolling past the release")

	// Touch-to-stop: a new contact halts the in-flight momentum dead.
	var stopAt float32
	inLoop(func() {
		w.touchEvent(w.viewport, 2, glfw.TouchBegin, 50, 50)
		stopAt = scroll.Offset().Y
	})
	pause(150 * time.Millisecond)
	inLoop(func() {
		assert.Equal(t, stopAt, scroll.Offset().Y, "a new contact halts flick momentum")
		w.touchEvent(w.viewport, 2, glfw.TouchEnd, 50, 50)
	})
}

// touchScrollTaker accepts touch scrolls, as the x/dag canvas does since #400.
type touchScrollTaker struct {
	canvas.Rectangle
	taken int
}

func (t *touchScrollTaker) Scrolled(ev *event.ScrollEvent) { t.TryScrolled(ev) }

func (t *touchScrollTaker) TryScrolled(ev *event.ScrollEvent) bool {
	if ev.Source != event.ScrollSourceTouch {
		return false
	}
	t.taken++
	return true
}

// A touch scroll keeps the scrollables under its origin for the whole gesture
// and its momentum (#416). It used to look them up again for every move, so a
// widget that takes touch scrolls, sliding under the origin as the page
// scrolled, took over the rest of the gesture: scrolling a page past a DAG
// canvas started panning the graph instead.
func TestWindow_TouchScrollKeepsItsTargetForTheGesture(t *testing.T) {
	if onLoop(t, TestWindow_TouchScrollKeepsItsTargetForTheGesture) {
		return
	}
	w := createWindow("Test")
	prop := canvas.NewRectangle(color.White)
	prop.SetMinSize(geo.NewSize(100, 100))
	above := canvas.NewRectangle(color.White)
	above.SetMinSize(geo.NewSize(100, 95)) // the taker starts just below the finger
	taker := &touchScrollTaker{}
	taker.SetMinSize(geo.NewSize(100, 200)) // still under the origin when the momentum runs
	below := canvas.NewRectangle(color.White)
	below.SetMinSize(geo.NewSize(100, 2000))
	scroll := container.NewVScroll(container.NewVBox(above, taker, below))
	w.SetContent(container.NewStack(prop, scroll))
	repaintWindow(w)

	inLoop(func() {
		w.touchEvent(w.viewport, 1, glfw.TouchBegin, 50, 90)
		for y := 80; y >= 10; y -= 10 { // the taker slides up under (50, 90)
			w.touchEvent(w.viewport, 1, glfw.TouchMove, 50, float64(y))
		}
		assert.Equal(t, float32(80), scroll.Offset().Y, "the page follows the finger the whole way")
		assert.Zero(t, taker.taken, "the widget that slid under the origin took nothing")
		w.touchEvent(w.viewport, 1, glfw.TouchEnd, 50, 10)
	})

	// The flick's momentum scrolls the page too, not the widget now under the origin.
	deadline := time.Now().Add(3 * time.Second)
	coasted := false
	for time.Now().Before(deadline) {
		var off float32
		inLoop(func() { off = scroll.Offset().Y })
		if off > 100 {
			coasted = true
			break
		}
		pause(20 * time.Millisecond)
	}
	assert.True(t, coasted, "momentum keeps scrolling the page")
	inLoop(func() {
		assert.Zero(t, taker.taken, "momentum went to the page, not the widget")
		w.touchEvent(w.viewport, 2, glfw.TouchBegin, 50, 50) // stop the momentum
		w.touchEvent(w.viewport, 2, glfw.TouchEnd, 50, 50)
	})
}

// A finger tapping while another one scrolls leaves the scroll going, on the
// scrollables it took at its first step (#1529). The tap used to end the
// scroll, and the scrolling finger's next move started a new one, taken under
// the finger where the widget had slid in by then.
func TestWindow_TouchScrollSurvivesATapBesideIt(t *testing.T) {
	if onLoop(t, TestWindow_TouchScrollSurvivesATapBesideIt) {
		return
	}
	w := createWindow("Test")
	prop := canvas.NewRectangle(color.White)
	prop.SetMinSize(geo.NewSize(100, 100))
	above := canvas.NewRectangle(color.White)
	above.SetMinSize(geo.NewSize(100, 95)) // the taker starts just below the finger
	taker := &touchScrollTaker{}
	taker.SetMinSize(geo.NewSize(100, 200))
	below := canvas.NewRectangle(color.White)
	below.SetMinSize(geo.NewSize(100, 2000))
	scroll := container.NewVScroll(container.NewVBox(above, taker, below))
	w.SetContent(container.NewStack(prop, scroll))
	repaintWindow(w)

	inLoop(func() {
		w.touchEvent(w.viewport, 1, glfw.TouchBegin, 50, 90)
		w.touchEvent(w.viewport, 1, glfw.TouchMove, 50, 80)
		w.touchEvent(w.viewport, 1, glfw.TouchMove, 50, 60) // the taker slides up under the finger
		w.touchEvent(w.viewport, 2, glfw.TouchBegin, 80, 20)
		w.touchEvent(w.viewport, 2, glfw.TouchEnd, 80, 20)
		for y := 50; y >= 20; y -= 10 {
			w.touchEvent(w.viewport, 1, glfw.TouchMove, 50, float64(y))
		}
		assert.Equal(t, float32(70), scroll.Offset().Y, "the page follows the scrolling finger past the tap")
		assert.Zero(t, taker.taken, "the widget that slid under the finger took nothing")
		w.touchEvent(w.viewport, 1, glfw.TouchCancel, 50, 20) // no momentum
	})
}

// positionTaker takes touch scrolls and records where each one landed in its
// own coordinates.
type positionTaker struct {
	canvas.Rectangle
	got []geo.Position
}

func (t *positionTaker) Scrolled(ev *event.ScrollEvent) { t.TryScrolled(ev) }

func (t *positionTaker) TryScrolled(ev *event.ScrollEvent) bool {
	t.got = append(t.got, ev.Position)
	return true
}

// A touch scroll over a translated object hands it the position in its own
// coordinates, through its world transform, as the hit-test found it (#1003).
// It used to subtract the layout position, off by the translation.
func TestWindow_TouchScrollPositionUnderTransform(t *testing.T) {
	if onLoop(t, TestWindow_TouchScrollPositionUnderTransform) {
		return
	}
	w := createWindow("Test")
	taker := &positionTaker{}
	taker.SetMinSize(geo.NewSize(100, 100))
	inLoop(func() { taker.SetTransform(geo.NewTranslation(30, 40)) })
	w.SetPadded(false)
	w.SetContent(container.NewWithoutLayout(taker))
	w.Resize(geo.NewSize(300, 300))
	inLoop(func() {
		taker.Resize(geo.NewSize(100, 100))
		taker.Move(geo.NewPos(10, 20))
	})
	repaintWindow(w)

	inLoop(func() {
		on := w.canvas.Content().Position().AddXY(10+30+50, 20+40+50)
		w.touchEvent(w.viewport, 1, glfw.TouchBegin, float64(on.X), float64(on.Y))
		for dy := 10; dy <= 30; dy += 10 {
			w.touchEvent(w.viewport, 1, glfw.TouchMove, float64(on.X), float64(on.Y)-float64(dy))
		}
		w.touchEvent(w.viewport, 1, glfw.TouchEnd, float64(on.X), float64(on.Y)-30)
		if assert.NotEmpty(t, taker.got, "the drawn object took the scroll") {
			assert.Equal(t, geo.NewPos(50, 50), taker.got[0], "offered at the gesture's origin, in its own coordinates")
		}
	})
}

// A reorderable TreeView on the desktop (#1296): a mouse drag on a row moves
// the row at once, as before, while a touch swipe that starts on a row scrolls
// the tree. On touch a row moves only after a long-press, which the mobile
// driver's tests pin.
func TestWindow_TreeViewRowMouseDragMovesTouchSwipeScrolls(t *testing.T) {
	if onLoop(t, TestWindow_TreeViewRowMouseDragMovesTouchSwipeScrolls) {
		return
	}
	w := createWindow("Test")
	tree := widget.NewTreeView()
	for i := range 40 {
		assert.NoError(t, tree.AddNode("", widget.TreeViewNode{ID: widget.TreeViewNodeID(strconv.Itoa(i)), Text: "row " + strconv.Itoa(i)}))
	}
	tree.SetAllowReorder(true)
	w.SetPadded(false)
	w.SetContent(tree)
	w.Resize(geo.NewSize(200, 300))
	repaintWindow(w)

	inLoop(func() {
		w.mouseMoved(w.viewport, 60, 10)
		w.mouseClicked(w.viewport, glfw.MouseButton1, glfw.Press, 0)
		for y := 20; y <= 100; y += 10 {
			w.mouseMoved(w.viewport, 60, float64(y))
		}
		w.mouseClicked(w.viewport, glfw.MouseButton1, glfw.Release, 0)
		assert.NotEqual(t, widget.TreeViewNodeID("0"), tree.ChildIDs("")[0], "the mouse drag moved the first row")
		assert.Contains(t, tree.ChildIDs("")[1:4], widget.TreeViewNodeID("0"), "to where the pointer let go")
		assert.Zero(t, tree.GetScrollOffset(), "the mouse drag did not scroll the tree")
	})

	order := append([]widget.TreeViewNodeID(nil), tree.ChildIDs("")...)
	inLoop(func() {
		w.touchEvent(w.viewport, 1, glfw.TouchBegin, 60, 150)
		for dy := 10; dy <= 60; dy += 10 {
			w.touchEvent(w.viewport, 1, glfw.TouchMove, 60, 150-float64(dy))
		}
		w.touchEvent(w.viewport, 1, glfw.TouchEnd, 60, 90)
		assert.Positive(t, tree.GetScrollOffset(), "the touch swipe on a row scrolled the tree")
		assert.Equal(t, order, tree.ChildIDs(""), "the touch swipe moved no row")
		w.touchEvent(w.viewport, 2, glfw.TouchBegin, 60, 150) // stop the momentum
		w.touchEvent(w.viewport, 2, glfw.TouchEnd, 60, 150)
	})
}
