package embedded_test

import (
	"image"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/driver/embedded"
	"github.com/belluikit/bellui/v2/geo"
	intNoos "github.com/belluikit/bellui/v2/internal/driver/embedded"
	"github.com/belluikit/bellui/v2/widget"
)

func squareSize() geo.Size { return geo.NewSquareSize(100) }

// runUntilCleanup runs the loop of d on a goroutine of its own, waits for it,
// and stops it when the test ends.
func runUntilCleanup(t *testing.T, d bellui.Driver, events chan embedded.Event) {
	t.Helper()
	stopped := make(chan struct{})
	go func() {
		d.Run()
		close(stopped)
	}()
	t.Cleanup(func() {
		close(events)
		select {
		case <-stopped:
		case <-time.After(5 * time.Second):
			t.Error("the driver loop did not stop: it is stuck")
		}
	})
	waitForLoop(d)
}

// Before Run, the goroutine that made the driver is building the UI, and its
// Do, DoAndWait and widget setters run at once, as on the glfw and mobile
// drivers. They blocked forever: nothing was main before the loop started, and
// the queue had no room for a post until the loop took it (#2128).
func TestNoOSDriver_SetupCallsBeforeRun(t *testing.T) {
	events := make(chan embedded.Event)
	label := widget.NewLabel("")
	var d bellui.Driver
	var did, waited, nested bool
	returned := make(chan struct{})
	go func() { // the setup goroutine
		defer close(returned)
		d = intNoos.NewNoOSDriver(func(image.Image) {}, func(f func()) { f() }, events, squareSize)
		runOn(t, d)
		d.CreateWindow("setup").SetContent(label)

		bellui.Do(func() { did = true })
		bellui.DoAndWait(func() { waited = true })
		bellui.Do(func() { bellui.DoAndWait(func() { nested = true }) })
		label.SetText("set") // a widget setter moves itself to main through DoAndWait
	}()
	select {
	case <-returned:
	case <-time.After(5 * time.Second):
		t.Fatal("a call from the setup goroutine before Run blocked")
	}

	assert.True(t, did, "Do ran before it returned")
	assert.True(t, waited, "DoAndWait ran before it returned")
	assert.True(t, nested, "a DoAndWait inside such a call ran too")
	assert.Equal(t, "set", label.Text())

	// The loop still runs what is posted once it is up.
	runUntilCleanup(t, d, events)
	var text string
	d.DoFromGoroutine(func() { text = label.Text() }, true)
	assert.Equal(t, "set", text)
}

// A post made before Run from any goroutine but the setup one returns at once
// and runs on the loop once it starts. Run where it was made it would race the
// setup (#890), and the post blocked until the loop took it (#2128).
func TestNoOSDriver_PostFromAnotherGoroutineBeforeRun(t *testing.T) {
	events := make(chan embedded.Event)
	d := intNoos.NewNoOSDriver(func(image.Image) {}, func(f func()) { f() }, events, squareSize)
	runOn(t, d)
	d.CreateWindow("setup").SetContent(widget.NewLabel(""))

	var ran, ranOnLoop, waitedOnLoop atomic.Bool
	posted := make(chan struct{})
	go func() {
		bellui.Do(func() {
			ranOnLoop.Store(bellui.IsMainGoroutine())
			ran.Store(true)
		})
		close(posted)
	}()
	waited := make(chan struct{})
	go func() {
		bellui.DoAndWait(func() { waitedOnLoop.Store(bellui.IsMainGoroutine()) })
		close(waited)
	}()

	select {
	case <-posted:
	case <-time.After(5 * time.Second):
		t.Fatal("Do from another goroutine before Run blocked")
	}
	assert.False(t, ran.Load(), "the Do is queued for the loop, not run where it was made")
	select {
	case <-waited:
		t.Fatal("DoAndWait returned before the loop had started to run it")
	case <-time.After(100 * time.Millisecond):
	}

	runUntilCleanup(t, d, events) // its own post comes after the Do, so the Do has run
	assert.True(t, ran.Load(), "the Do ran once the loop started")
	assert.True(t, ranOnLoop.Load(), "on the loop")
	select {
	case <-waited:
	case <-time.After(5 * time.Second):
		t.Fatal("DoAndWait posted before Run did not return once the loop started")
	}
	assert.True(t, waitedOnLoop.Load(), "the wait ran on the loop")
}

// A call on the setup goroutine before the loop starts finishes before the
// loop starts, when Run is called from another goroutine meanwhile: the two
// never run at once, so the first frame shows what the call did (#2128).
func TestNoOSDriver_SetupCallFinishesBeforeLoopStarts(t *testing.T) {
	events := make(chan embedded.Event)
	label := widget.NewLabel("before")
	var drawn []string // written on the loop, read once it has stopped
	d := intNoos.NewNoOSDriver(func(image.Image) { drawn = append(drawn, label.Text()) },
		func(f func()) { f() }, events, squareSize)
	runOn(t, d)
	d.CreateWindow("setup").SetContent(label)

	stopped := make(chan struct{})
	d.DoFromGoroutine(func() {
		go func() {
			d.Run()
			close(stopped)
		}()
		// Were the loop not held back, it would draw its first frame meanwhile.
		time.Sleep(100 * time.Millisecond)
		label.SetText("after")
	}, false)
	waitForLoop(d)
	close(events)
	select {
	case <-stopped:
	case <-time.After(5 * time.Second):
		t.Fatal("the driver loop did not stop: it is stuck")
	}

	require.NotEmpty(t, drawn, "the loop drew its first frame")
	assert.Equal(t, "after", drawn[0], "the first frame came after the setup call had finished")
}
