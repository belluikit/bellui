//go:build (!windows || !ci) && !wasm

package mobile

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/async"
	"github.com/belluikit/bellui/v2/internal/driver/common"
	"github.com/belluikit/bellui/v2/internal/driver/mobile/app"
	"github.com/belluikit/bellui/v2/internal/driver/mobile/event/paint"
	"github.com/belluikit/bellui/v2/internal/driver/mobile/event/touch"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/thread"
)

// busyApp is the platform app as runLoop needs it. While held, the loop is
// not given the platform's events, only its queued functions: the order in
// which a loop that was busy can find the two when it gets back to them.
type busyApp struct {
	app.App
	events *async.UnboundedChan[any]
	held   atomic.Bool
}

func (a *busyApp) Filter(e any) any     { return e }
func (a *busyApp) HideVirtualKeyboard() {}

func (a *busyApp) Events() <-chan any {
	if a.held.Load() {
		return nil
	}
	return a.events.Out()
}

func (a *busyApp) Send(e any) {
	if _, ok := e.(paint.Event); !ok { // nothing here paints
		a.events.In() <- e
	}
}

// newBusyLoop runs the loop of a driver that is the current app's, with one
// window filled by a widget that records its presses. on runs a function on
// that loop and waits for it.
func newBusyLoop(t *testing.T, content func(*longPressRecorder) core.CanvasObject) (d *driver, w *window, a *busyApp, r *longPressRecorder, on func(func())) {
	t.Helper()
	a = &busyApp{events: async.NewUnboundedChan[any]()}
	d = &driver{app: a, queuedFuncs: async.NewUnboundedChan[func()](), wake: make(chan struct{}, 1)}
	d.loopStarted.Store(true)

	// Built before d is the app's driver: what the content refreshes as it is
	// laid out and shown would wait for the loop, which does not run yet.
	w = d.CreateWindow("busy").(*window)
	r = newLongPressRecorder()
	w.SetContent(content(r))
	w.canvas.Resize(geo.NewSize(200, 200))
	w.Show()
	old := bellui.CurrentApp()
	bellui.SetCurrentApp(&mobileApp{App: old, driver: d})

	done := make(chan struct{})
	var loop atomic.Uint64 // the goroutine that owns w, beside the one of TestMain's loop
	var was func() bool
	was = own.SetRule(func() bool { return thread.GoroutineID() == loop.Load() || was != nil && was() })
	go func() {
		loop.Store(thread.GoroutineID())
		d.runLoop(a)
		close(done)
	}()
	t.Cleanup(func() {
		a.events.Close()
		<-done
		own.SetRule(was)
		w.Close()
		bellui.SetCurrentApp(old)
	})
	on = func(f func()) {
		ran := make(chan struct{})
		d.queuedFuncs.In() <- func() {
			f()
			close(ran)
		}
		<-ran
	}
	return d, w, a, r, on
}

type pressCounts struct{ tapped, long, secondary int }

func (r *longPressRecorder) counts() pressCounts {
	return pressCounts{r.tapped, r.longPressed, r.secondary}
}

// A tap whose release waits because the app is busy is still a tap: its length
// is the platform's, and the long-press timer lets the waiting release go
// first (#2073). A finger that was down long enough is still a long press.
func Test_driver_BusyAppTap(t *testing.T) {
	for name, tt := range map[string]struct {
		exploring bool          // under a touch-exploring screen reader
		hold      time.Duration // how long the finger is down, by the platform's clock
		want      pressCounts
	}{
		"tap":         {hold: 50 * time.Millisecond, want: pressCounts{tapped: 1}},
		"hold":        {hold: common.TapSecondaryDelay + 50*time.Millisecond, want: pressCounts{long: 1}},
		"explore tap": {exploring: true, hold: 50 * time.Millisecond}, // the reader's, not the app's
	} {
		t.Run(name, func(t *testing.T) {
			d, w, a, r, on := newBusyLoop(t, func(r *longPressRecorder) core.CanvasObject { return r })
			m := middle(w)
			down := time.Now()
			on(func() {
				d.routeTouch(w, touch.Event{X: m, Y: m, Type: touch.TypeBegin, Time: down}, tt.exploring)
				a.held.Store(true)
			})
			a.Send(touch.Event{X: m, Y: m, Type: touch.TypeEnd, Time: down.Add(tt.hold)})
			time.Sleep(common.TapSecondaryDelay + 100*time.Millisecond) // the timer goes off meanwhile
			on(func() { a.held.Store(false) })

			handled := make(chan struct{})
			a.Send(inputDone(func() { close(handled) }))
			<-handled
			on(func() { assert.Equal(t, tt.want, r.counts()) })
		})
	}
}

// A finger that stays down long-presses while it is down, and its release
// then offers the secondary tap, as before #2073.
func Test_driver_HoldFiresWhileDown(t *testing.T) {
	_, w, a, r, on := newBusyLoop(t, func(r *longPressRecorder) core.CanvasObject { return r })
	m := middle(w)
	down := time.Now()
	a.Send(touch.Event{X: m, Y: m, Type: touch.TypeBegin, Time: down})
	time.Sleep(common.TapSecondaryDelay + 100*time.Millisecond)
	on(func() { assert.Equal(t, pressCounts{long: 1}, r.counts(), "the finger is still down") })

	a.Send(touch.Event{X: m, Y: m, Type: touch.TypeEnd, Time: time.Now()})
	handled := make(chan struct{})
	a.Send(inputDone(func() { close(handled) }))
	<-handled
	on(func() { assert.Equal(t, pressCounts{long: 1, secondary: 1}, r.counts()) })
}

// doubleTapRecorder is a longPressRecorder that also takes double taps.
type doubleTapRecorder struct {
	*longPressRecorder
	doubled int
}

func (r *doubleTapRecorder) DoubleTapped(*event.PointEvent) { r.doubled++ }

// Two taps handled late because the app was busy are a double tap if the
// platform saw them close enough together, and two taps if not, whether the
// app was busy before both of them or between them (#2078).
func Test_driver_BusyAppDoubleTap(t *testing.T) {
	const slow = common.TapDoubleDelay + 100*time.Millisecond
	for name, tt := range map[string]struct {
		firstWaits   bool          // the first tap waits too
		apart        time.Duration // between the two releases, by the platform's clock
		tapped, both int
	}{
		"quick, busy between": {apart: 200 * time.Millisecond, both: 1},
		"slow, busy between":  {apart: slow, tapped: 2},
		"quick, both waiting": {firstWaits: true, apart: 200 * time.Millisecond, both: 1},
		"slow, both waiting":  {firstWaits: true, apart: slow, tapped: 2},
	} {
		t.Run(name, func(t *testing.T) {
			r := &doubleTapRecorder{longPressRecorder: &longPressRecorder{}}
			r.ExtendBaseWidget(r)
			d, w, a, _, on := newBusyLoop(t, func(*longPressRecorder) core.CanvasObject { return r })
			m := middle(w)
			start := time.Now()
			tap := func(send func(touch.Event), at time.Time) {
				send(touch.Event{X: m, Y: m, Type: touch.TypeBegin, Time: at.Add(-50 * time.Millisecond)})
				send(touch.Event{X: m, Y: m, Type: touch.TypeEnd, Time: at})
			}
			wait := func(e touch.Event) { a.Send(e) }
			on(func() {
				if !tt.firstWaits {
					tap(func(e touch.Event) { d.routeTouch(w, e, false) }, start)
				}
				a.held.Store(true)
			})
			if tt.firstWaits {
				tap(wait, start)
			}
			tap(wait, start.Add(tt.apart))
			time.Sleep(common.TapDoubleDelay + 100*time.Millisecond) // a first tap's timer goes off meanwhile
			on(func() { a.held.Store(false) })

			time.Sleep(common.TapDoubleDelay + 200*time.Millisecond) // a second tap waits for a third
			on(func() {
				assert.Equal(t, tt.both, r.doubled, "double taps")
				assert.Equal(t, pressCounts{tapped: tt.tapped}, r.counts())
			})
		})
	}
}
