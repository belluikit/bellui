//go:build !wasm

package test_test

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/thread"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

// An app that changes widgets through bellui.Do from a goroutine is right, and a
// test of it may go on using them. Both changed the object tree at once, which ended
// in a nil pointer (#2248). Under -race it also reported the widgets.
func TestDo_FromAGoroutineWhileTheTestUsesWidgets(t *testing.T) {
	test.NewTempApp(t)
	for range 20 {
		box := container.NewVBox()
		label := widget.NewLabel("")
		box.Add(label)
		w := test.NewWindow(box)
		var wg sync.WaitGroup
		for g := range 3 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := range 5 {
					bellui.Do(func() {
						label.SetText(fmt.Sprint(g, i))
						box.Add(widget.NewButton("from a goroutine", nil))
					})
				}
			}()
		}
		for i := range 10 {
			label.SetText(fmt.Sprint("test ", i))
			box.Add(widget.NewLabel("from the test"))
			w.Resize(geo.NewSize(200, float32(200+i)))
			test.Frame(w.Canvas())
		}
		wg.Wait()
		test.Frame(w.Canvas())
		require.Len(t, box.Objects(), 1+10+15)
		w.Close()
	}
}

// startDo calls Do on a goroutine, and returns once that is about to happen.
func startDo(f func()) (done <-chan struct{}) {
	started, ended := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(ended)
		close(started)
		bellui.Do(f)
	}()
	<-started
	return ended
}

// spin keeps the test's goroutine busy, as a long layout does.
func spin(d time.Duration) {
	for end := time.Now().Add(d); time.Now().Before(end); { //nolint:revive // on purpose
	}
}

func TestDo_IsHeldWhileTheTestIsBusy(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, widget.NewLabel(""))
	for name, point := range map[string]func(){
		"Frame":      func() { test.Frame(w.Canvas()) },
		"Do":         func() { bellui.Do(func() {}) },
		"DoAndWait":  func() { bellui.DoAndWait(func() {}) },
		"Resize":     func() { w.Resize(geo.NewSize(50, 50)) },
		"SetContent": func() { w.SetContent(widget.NewLabel("")) },
		"NewWindow":  func() { test.NewWindow(nil).Close() },
	} {
		t.Run(name, func(t *testing.T) {
			own := thread.GoroutineID()
			var ranOn atomic.Uint64
			done := startDo(func() { ranOn.Store(thread.GoroutineID()) })
			spin(30 * time.Millisecond)
			assert.Zero(t, ranOn.Load(), "it ran while the test was busy")
			point()
			assert.Equal(t, own, ranOn.Load(), "it runs on the test's goroutine")
			<-done
		})
	}
}

// A test may wait for its goroutine in any way, without a call to Bellui.
func TestDo_RunsWhenTheTestOnlyWaits(t *testing.T) {
	test.NewTempApp(t)
	for name, wait := range map[string]func(<-chan struct{}, *atomic.Bool){
		"channel": func(done <-chan struct{}, _ *atomic.Bool) { <-done },
		"select": func(done <-chan struct{}, _ *atomic.Bool) {
			select {
			case <-done:
			case <-time.After(10 * time.Second):
			}
		},
		"WaitGroup": func(done <-chan struct{}, _ *atomic.Bool) {
			var wg sync.WaitGroup
			wg.Add(1)
			go func() { <-done; wg.Done() }()
			wg.Wait()
		},
		"sleep": func(_ <-chan struct{}, ran *atomic.Bool) {
			for i := 0; i < 1000 && !ran.Load(); i++ {
				time.Sleep(time.Millisecond)
			}
		},
		"mutex": func(done <-chan struct{}, _ *atomic.Bool) {
			var mu sync.Mutex
			mu.Lock()
			go func() { <-done; mu.Unlock() }()
			mu.Lock()
			defer mu.Unlock()
		},
	} {
		t.Run(name, func(t *testing.T) {
			var ran atomic.Bool
			start := time.Now()
			wait(startDo(func() { ran.Store(true) }), &ran)
			assert.True(t, ran.Load())
			assert.Less(t, time.Since(start), time.Second, "it was held until the time limit")
		})
	}
}

// Calls run in the order they were made, wherever they run.
func TestDo_KeepsTheOrder(t *testing.T) {
	test.NewTempApp(t)
	var got []int
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := range 5 {
			bellui.Do(func() { got = append(got, i) })
		}
	}()
	<-done
	bellui.Do(func() { assert.Equal(t, []int{0, 1, 2, 3, 4}, got) })
}

// A test that wakes up during a call waits for its end before it uses a widget.
func TestDo_TheTestWaitsForACallThatRuns(t *testing.T) {
	test.NewTempApp(t)
	label := widget.NewLabel("")
	w := test.NewTempWindow(t, label)
	for name, use := range map[string]func(){
		"Frame":  func() { test.Frame(w.Canvas()) },
		"widget": func() { _ = label.Text() },
	} {
		t.Run(name, func(t *testing.T) {
			if name == "widget" && !checksOwner {
				t.Skip("widget methods check their goroutine with -race and the debug and ci tags only")
			}
			inside := make(chan struct{})
			var ended atomic.Bool
			done := startDo(func() {
				close(inside)
				time.Sleep(50 * time.Millisecond)
				ended.Store(true)
			})
			<-inside
			use()
			assert.True(t, ended.Load(), "the test went on during the call")
			<-done
		})
	}
}

// What a held call does wrong is reported in the test, and its caller goes on.
func TestDo_AHeldCallThatPanics(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, widget.NewLabel(""))
	done := startDo(func() { panic("in the call") })
	spin(30 * time.Millisecond)
	assert.PanicsWithValue(t, "in the call", func() { test.Frame(w.Canvas()) })
	<-done
	ran := false
	bellui.Do(func() { ran = true })
	assert.True(t, ran, "the lock is free")
}

// A call that runs while the test waits comes after what the test did. The race
// detector is only told so by Frame, Do and what changes a window, so one of these has
// to be last. This fails under -race without that; it needs the call to come late.
func TestDo_NoRaceWithWhatTheTestDidBeforeItWaits(t *testing.T) {
	test.NewTempApp(t)
	for name, last := range map[string]func(w bellui.Window){
		"Frame":      func(w bellui.Window) { test.Frame(w.Canvas()) },
		"DoAndWait":  func(bellui.Window) { bellui.DoAndWait(func() {}) },
		"Resize":     func(w bellui.Window) { w.Resize(geo.NewSize(300, 300)) },
		"SetContent": func(w bellui.Window) { w.SetContent(widget.NewLabel("other")) },
	} {
		t.Run(name, func(t *testing.T) {
			label := widget.NewLabel("")
			box := container.NewVBox(label)
			w := test.NewTempWindow(t, box)
			var ofTheApp string
			done, late := make(chan struct{}), time.Now().Add(50*time.Millisecond)
			go func() {
				defer close(done)
				time.Sleep(time.Until(late))
				bellui.Do(func() {
					assert.Equal(t, "set", ofTheApp)
					label.SetText("from a goroutine")
					box.Add(widget.NewLabel("new"))
					w.Resize(geo.NewSize(400, 400))
					test.Frame(w.Canvas())
				})
			}()
			label.SetText("from the test")
			ofTheApp = "set"
			last(w)
			<-done
		})
	}
}

// A test that wakes up just when a call starts doesn't run beside it (#2348). Here it
// wakes up all the time; -race reports the two when they meet.
func TestDo_TheTestWakesUpAsACallStarts(t *testing.T) {
	test.NewTempApp(t)
	label := widget.NewLabel("")
	w := test.NewTempWindow(t, label)
	var inCall atomic.Bool
	var left atomic.Int32
	for range 8 {
		left.Add(1)
		go func() {
			defer left.Add(-1)
			for range 40 {
				bellui.Do(func() {
					inCall.Store(true)
					label.SetText(label.Text() + "x")
					inCall.Store(false)
				})
			}
		}()
	}
	for left.Load() > 0 {
		time.Sleep(time.Microsecond)
		test.Frame(w.Canvas())
		assert.False(t, inCall.Load(), "the test went on during the call")
		label.SetText("")
		test.Frame(w.Canvas())
	}
}
