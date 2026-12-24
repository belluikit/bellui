//go:build (!windows || !ci) && !wasm

package mobile

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/internal/async"
	"github.com/belluikit/bellui/internal/driver/common"
	"github.com/belluikit/bellui/internal/driver/mobile/app"
	"github.com/belluikit/bellui/internal/driver/mobile/event/paint"
	"github.com/belluikit/bellui/internal/driver/mobile/event/touch"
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
func newBusyLoop(t *testing.T) (d *driver, w *window, a *busyApp, r *longPressRecorder, on func(func())) {
	t.Helper()
	a = &busyApp{events: async.NewUnboundedChan[any]()}
	d = &driver{app: a, queuedFuncs: async.NewUnboundedChan[func()](), wake: make(chan struct{}, 1)}
	d.loopStarted.Store(true)
	old := bellui.CurrentApp()
	bellui.SetCurrentApp(&mobileApp{App: old, driver: d})

	w = d.CreateWindow("busy").(*window)
	r = newLongPressRecorder()
	w.SetContent(r)
	w.Show()
	w.canvas.Resize(geo.NewSize(200, 200))

	done := make(chan struct{})
	go func() {
		d.runLoop(a)
		close(done)
	}()
	t.Cleanup(func() {
		a.events.Close()
		<-done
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
			d, w, a, r, on := newBusyLoop(t)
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
	_, w, a, r, on := newBusyLoop(t)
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
