package component

import (
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/test"
)

// Playback advances on the UI thread, so the app can read and change the
// timeline from there while it plays. The steps used to run on the ticker's
// goroutine, which -race reports here as a data race on Current (#343).
func TestTimeline_PlaybackStepsOnTheUIThread(t *testing.T) {
	test.NewTempApp(t)
	steps := make(chan int, 16)
	ts := NewTimelineState(4, TimelineConfig{Interval: time.Millisecond}, func(i int) { steps <- i })

	bellui.DoAndWait(ts.Play)
	for want := 1; want <= 3; want++ {
		select {
		case got := <-steps:
			if got != want {
				t.Fatalf("step %d, want %d", got, want)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("playback stalled before step %d", want)
		}
		bellui.DoAndWait(func() { _ = ts.Current() }) // the app reading the timeline as it plays
	}

	var playing bool
	deadline := time.Now().Add(5 * time.Second)
	for {
		bellui.DoAndWait(func() { playing = ts.Playing() })
		if !playing || time.Now().After(deadline) {
			break
		}
		time.Sleep(time.Millisecond)
	}
	if playing {
		t.Error("playback did not stop at the last step")
	}
	select {
	case extra := <-steps:
		t.Errorf("a step (%d) ran after the last one", extra)
	case <-time.After(20 * time.Millisecond):
	}
}

// Stop ends the ticker goroutine even when it is not waiting at that moment;
// a dropped send used to leave it blocked forever. Stopping twice is harmless.
func TestTimeline_StopTwiceAndRestart(t *testing.T) {
	test.NewTempApp(t)
	ts := NewTimelineState(3, TimelineConfig{Interval: time.Hour}, nil)
	bellui.DoAndWait(func() {
		ts.Play()
		ts.Stop()
		ts.Stop()
		ts.Play()
		if !ts.playing {
			t.Error("Play after Stop did not restart playback")
		}
		ts.Stop()
	})
}

func TestTimelineState_SetTotal(t *testing.T) {
	test.NewTempApp(t)
	var steps []int
	ts := NewTimelineState(4, TimelineConfig{Interval: time.Hour}, func(i int) { steps = append(steps, i) })
	c := NewTimelineControls(ts)
	w := shown(t, c)
	ts.GoTo(3)
	ts.SetTotal(6)
	if ts.Total() != 6 || ts.Current() != 3 {
		t.Errorf("with more steps: %d of %d, want 3 of 6", ts.Current(), ts.Total())
	}
	test.Frame(w.Canvas())
	if got := c.slider.Max(); got != 5 {
		t.Errorf("the slider ends at %v, want 5", got)
	}
	ts.SetTotal(2)
	if ts.Current() != 1 || fmt.Sprint(steps) != "[3 1]" {
		t.Errorf("the last step is not shown: at %d, steps %v", ts.Current(), steps)
	}
	ts.Play()
	ts.SetTotal(0)
	if ts.Playing() || ts.Current() != 0 {
		t.Errorf("without steps: playing %v at %d", ts.Playing(), ts.Current())
	}
	ts.SetTotal(-1)
	if ts.Total() != 0 {
		t.Errorf("total %d, want 0", ts.Total())
	}
}

func TestTimelineState_SetConfig(t *testing.T) {
	test.NewTempApp(t)
	ts := NewTimelineState(3, TimelineConfig{Interval: time.Hour}, nil)
	c := NewTimelineControls(ts)
	w := shown(t, c)
	ts.GoTo(2)
	test.Frame(w.Canvas())
	if !c.next.Disabled() {
		t.Fatal("Next can be pressed at the end")
	}
	ts.SetConfig(TimelineConfig{Loop: true})
	test.Frame(w.Canvas())
	if c.next.Disabled() {
		t.Error("Loop does not enable Next")
	}
	if got := ts.Config(); got.Interval != 2*time.Second || !got.Loop {
		t.Errorf("config %+v, want the default interval and Loop", got)
	}

	ts.SetConfig(TimelineConfig{Interval: time.Hour, Loop: true})
	bellui.DoAndWait(func() {
		ts.Play()
		ts.SetConfig(TimelineConfig{Interval: time.Millisecond, Loop: true})
	})
	eventually(t, "a step after the new interval", func() bool { return ts.Current() != 2 })
	bellui.DoAndWait(ts.Stop)
}

// The state changes under the controls' feet when somebody writes a field.
func TestTimelineState_NoExportedFields(t *testing.T) {
	typ := reflect.TypeFor[TimelineState]()
	for i := range typ.NumField() {
		if f := typ.Field(i); f.IsExported() {
			t.Errorf("TimelineState.%s is a field", f.Name)
		}
	}
}
