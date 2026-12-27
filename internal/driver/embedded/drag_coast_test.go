package embedded_test

import (
	"image"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/embedded"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	intNoos "github.com/belluikit/bellui/v2/internal/driver/embedded"
	"github.com/belluikit/bellui/v2/widget"
)

// A released drag coasts on, and the next touch must stop it (#751): before,
// the coast kept dragging for about half a second after the next touch went
// down, and its late DragEnd could end that touch's own drag of the widget.

// coastRecorder logs its drag events, and coasts like a Scroll. Only the driver's loop touches it:
// tests read it through onLoop.
type coastRecorder struct {
	widget.BaseWidget
	log []string
	// direct makes it a direct-manipulation Draggable, which asks for no
	// momentum, like a Slider.
	direct bool
}

func newCoastRecorder() *coastRecorder {
	r := &coastRecorder{}
	r.ExtendBaseWidget(r)
	return r
}

func (r *coastRecorder) CreateRenderer() core.WidgetRenderer {
	return widget.NewSimpleRenderer(widget.NewLabel(""))
}

func (r *coastRecorder) Dragged(*event.DragEvent) { r.log = append(r.log, "drag") }
func (r *coastRecorder) DragEnd()                 { r.log = append(r.log, "end") }

// DragMomentum opts the recorder into coasting (event.MomentumDraggable):
// only a Draggable that asks for momentum coasts (#751).
func (r *coastRecorder) DragMomentum() bool { return !r.direct }

// coastDriver runs a driver whose window is filled by a coastRecorder. Its
// event channel is unbuffered, so a send returns once the loop has the event,
// and the loop handles it before it runs anything queued after the send.
func coastDriver(t *testing.T) (bellui.Driver, chan embedded.Event, *coastRecorder, func(time.Duration)) {
	t.Helper()
	events := make(chan embedded.Event)
	size := func() geo.Size { return geo.NewSquareSize(200) }
	d := intNoos.NewNoOSDriver(func(image.Image) {}, func(f func()) { f() }, events, size)
	rec := newCoastRecorder()
	w := d.CreateWindow("coast")
	w.SetContent(rec)
	// The driver stamps each touch with the time it handles it, so on a
	// loaded machine a 40ms stall before the release made the flick count as
	// held still, and it did not coast (#786).
	hold := intNoos.StepTouchClock(w)
	stopped := make(chan struct{})
	go func() {
		d.Run()
		close(stopped)
	}()
	t.Cleanup(func() {
		close(events)
		<-stopped
	})
	waitForLoop(d)
	return d, events, rec, hold
}

func flickEvents(events chan embedded.Event) {
	events <- &embedded.TouchDownEvent{Position: geo.NewPos(10, 100)}
	events <- &embedded.TouchMoveEvent{Position: geo.NewPos(60, 100)}
	events <- &embedded.TouchMoveEvent{Position: geo.NewPos(110, 100)}
	events <- &embedded.TouchUpEvent{Position: geo.NewPos(160, 100)}
}

// coastFor is longer than any coast from a flick. Its moves arrive within one
// 16ms step, so it seeds the whole 150pt it covered (velocity.go, #751), which
// decays under the end threshold in about 52 steps: 0.85s.
const coastFor = 1500 * time.Millisecond

func TestNoOSDriver_TouchStopsDragCoast(t *testing.T) {
	d, events, rec, _ := coastDriver(t)
	onLoop := func(fn func()) { d.DoFromGoroutine(fn, true) }

	flickEvents(events)
	time.Sleep(50 * time.Millisecond)
	onLoop(func() { assert.NotContains(t, rec.log, "end", "the flick coasts") })
	events <- &embedded.TouchDownEvent{Position: geo.NewPos(100, 100), ID: 1}
	var atTouch []string
	onLoop(func() { atTouch = append([]string(nil), rec.log...) })
	require.NotEmpty(t, atTouch, "the flick was recorded before the touch")
	assert.Equal(t, "end", atTouch[len(atTouch)-1], "the touch ends the coast's drag at once")

	time.Sleep(coastFor)
	onLoop(func() {
		assert.Equal(t, atTouch, rec.log, "nothing from the coast arrives after the touch went down")
	})
	events <- &embedded.TouchUpEvent{Position: geo.NewPos(100, 100), ID: 1}
}

func TestNoOSDriver_DragCoastDoesNotEndALaterDrag(t *testing.T) {
	d, events, rec, hold := coastDriver(t)
	onLoop := func(fn func()) { d.DoFromGoroutine(fn, true) }

	flickEvents(events)
	time.Sleep(50 * time.Millisecond)
	events <- &embedded.TouchDownEvent{Position: geo.NewPos(100, 100), ID: 1}
	var started int
	onLoop(func() { started = len(rec.log) })
	events <- &embedded.TouchMoveEvent{Position: geo.NewPos(140, 100), ID: 1}

	time.Sleep(coastFor)
	onLoop(func() {
		if !assert.LessOrEqual(t, started, len(rec.log)) { // on the loop: no require
			return
		}
		assert.Equal(t, []string{"drag"}, rec.log[started:],
			"the second drag is still going: no coast step or DragEnd landed in it")
	})
	// Held still for coastFor on the touch clock too, its release does not
	// coast (#751): it just ends the drag, at once. On the stepped clock alone
	// the release came a few milliseconds after the move and coasted, and a
	// slow runner's coast outlasted the wait for it (#830).
	hold(coastFor)
	events <- &embedded.TouchUpEvent{Position: geo.NewPos(140, 100), ID: 1}
	var atRelease []string
	onLoop(func() {
		if !assert.LessOrEqual(t, started, len(rec.log)) { // on the loop: no require
			return
		}
		atRelease = append([]string(nil), rec.log[started:]...)
	})
	assert.Equal(t, []string{"drag", "end"}, atRelease, "its own release ends it, once")
	time.Sleep(coastFor)
	onLoop(func() {
		if !assert.LessOrEqual(t, started, len(rec.log)) { // on the loop: no require
			return
		}
		assert.Equal(t, atRelease, rec.log[started:], "and nothing coasts after it")
	})
}

// Only a Draggable that asks for momentum coasts (#751): any other gets
// DragEnd where the finger lifted, however fast it was moving.
func TestNoOSDriver_DirectDragDoesNotCoast(t *testing.T) {
	d, events, rec, _ := coastDriver(t)
	onLoop := func(fn func()) { d.DoFromGoroutine(fn, true) }
	onLoop(func() { rec.direct = true })

	flickEvents(events)
	var atRelease []string
	onLoop(func() { atRelease = append([]string(nil), rec.log...) })
	assert.Equal(t, []string{"drag", "drag", "end"}, atRelease, "the release ends it at once")
	time.Sleep(coastFor)
	onLoop(func() { assert.Equal(t, atRelease, rec.log, "and nothing coasts after it") })
}
