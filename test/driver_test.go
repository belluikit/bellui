package test

import (
	"image/color"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	belluicanvas "github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/geo"
)

func Test_driver_AbsolutePositionForObject(t *testing.T) {
	d := &driver{}
	w := d.CreateWindow("Test Window")
	o := belluicanvas.NewRectangle(color.Black)
	w.SetContent(o)
	w.Resize(geo.NewSize(320, 200))

	// It counts from the canvas's top-left, as event positions do, whatever
	// the canvas's interactive area: the test canvas's is (2,3) in, as a
	// phone's starts below its status bar (#1555). Subtracting that inset put
	// a pointer one status bar off wherever code took one position from the
	// other.
	inset, _ := w.Canvas().InteractiveArea()
	require.NotZero(t, inset, "the test canvas has no inset, so this proves nothing")

	t.Run("for padded window", func(t *testing.T) {
		w.SetPadded(true)
		assert.Equal(t, geo.NewPos(4, 4), d.AbsolutePositionForObject(o), "the window padding, and no inset taken off")
	})

	t.Run("for non-padded window", func(t *testing.T) {
		w.SetPadded(false)
		assert.Equal(t, geo.NewPos(0, 0), d.AbsolutePositionForObject(o), "no inset taken off")
	})
}

func TestDriver_CreateWindow(t *testing.T) {
	d := &driver{}
	w := d.CreateWindow("Test Window")

	assert.Equal(t, "Test Window", w.Title())
}

func TestDriver_DoFromGoroutineNested(t *testing.T) {
	NewTempApp(t)

	ran := false
	bellui.DoAndWait(func() {
		// a nested call from within a running callback must not deadlock
		bellui.Do(func() {
			ran = true
		})
	})

	assert.True(t, ran)
}

// Do on the test driver has run its function by the time it returns, under
// every tag set. A bare -tags mobile build used to hand it to a new goroutine
// instead, because the test app registers no main goroutine and the mobile
// build counts an unregistered caller as main (#625).
func TestDriver_DoRunsBeforeReturning(t *testing.T) {
	NewTempApp(t)

	ran := false
	bellui.Do(func() { ran = true })

	assert.True(t, ran)
}

// A goroutine leaked from (or still in flight at the end of) a previous test
// keeps calling bellui.Do against the previous test app's driver while the next
// test's work runs on a fresh driver instance. The Do mutex is package-level,
// shared across driver instances, so those callbacks are still serialized and
// carry happens-before edges (pre-rebrand tracker #1049).
func TestDriver_DoFromGoroutineSerializedAcrossInstances(t *testing.T) {
	d1 := NewDriver()
	d2 := NewDriver()

	var active, overlaps atomic.Int32
	shared := 0 // plain int: -race verifies the cross-instance happens-before edges
	body := func() {
		if active.Add(1) > 1 {
			overlaps.Add(1)
		}
		shared++
		time.Sleep(100 * time.Microsecond)
		active.Add(-1)
	}

	const calls = 20
	var wg sync.WaitGroup
	for i := 0; i < calls; i++ {
		d := bellui.Driver(d1)
		if i%2 == 1 {
			d = d2
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			d.DoFromGoroutine(body, true)
		}()
	}
	wg.Wait()

	assert.Zero(t, overlaps.Load(), "Do callbacks through different driver instances must not run concurrently")
	bellui.Driver(d1).DoFromGoroutine(func() {
		assert.Equal(t, calls, shared)
	}, true)
}

// A call of Do was run when it returns under the test driver, which says so
// (#1356): a caller that must not wait for main runs its work inline here.
func TestDriver_DoRunsInline(t *testing.T) {
	NewTempApp(t)
	assert.True(t, bellui.DoRunsInline())

	ran := false
	bellui.Do(func() { ran = true })
	assert.True(t, ran, "the call ran before Do returned, as DoRunsInline says")
}

// Closing every window while ranging over AllWindows, as App.Quit does,
// must close each one. The result used to be the driver's own slice, which
// shifted under the loop and handed it a nil window.
func TestDriver_AllWindowsSurvivesClosingWhileRanging(t *testing.T) {
	d := NewDriver()
	d.CreateWindow("a")
	d.CreateWindow("b")

	for _, w := range d.AllWindows() {
		w.Close()
	}

	assert.Empty(t, d.AllWindows())
}
