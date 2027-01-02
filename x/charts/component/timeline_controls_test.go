package component

import (
	"fmt"
	"testing"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
)

// shown puts obj in a window of the test app.
func shown(t *testing.T, obj core.CanvasObject) bellui.Window {
	t.Helper()
	w := test.NewTempWindow(t, obj)
	w.Resize(geo.NewSize(500, 100))
	return w
}

// onUI runs f as the UI thread does.
func onUI[T any](f func() T) T {
	var v T
	bellui.DoAndWait(func() { v = f() })
	return v
}

// eventually waits for f, on the UI thread, to be true.
func eventually(t *testing.T, what string, f func() bool) {
	t.Helper()
	for end := time.Now().Add(10 * time.Second); !onUI(f); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("not within 10s: %s", what)
		}
	}
}

func timelineOf(t *testing.T, total int, cfg TimelineConfig, labels ...string) (*TimelineState, *TimelineControls, *[]int) {
	t.Helper()
	test.NewTempApp(t)
	var steps []int
	ts := NewTimelineState(total, cfg, func(i int) { steps = append(steps, i) })
	return ts, NewTimelineControls(ts, labels...), &steps
}

func playName(t *TimelineControls) string { return t.play.AccessibilityLabel() }

// state is what the controls show: the step's name, the slider's place and
// which buttons can be pressed.
func controlsState(t *TimelineControls) string {
	s := fmt.Sprintf("%q %v/%v %s", t.label.Text(), t.slider.Value(), t.slider.Max(), playName(t))
	for _, b := range []struct {
		name string
		off  bool
	}{{"prev", t.prev.Disabled()}, {"play", t.play.Disabled()}, {"next", t.next.Disabled()}, {"slider", t.slider.Disabled()}} {
		if b.off {
			s += " no-" + b.name
		}
	}
	return s
}

func wantControls(t *testing.T, c *TimelineControls, want string) {
	t.Helper()
	if got := controlsState(c); got != want {
		t.Errorf("controls show %s, want %s", got, want)
	}
}

// The buttons and the slider step the timeline, and the controls follow it,
// whoever steps it.
func TestTimelineControls_StepAndFollow(t *testing.T) {
	ts, c, steps := timelineOf(t, 3, TimelineConfig{}, "2019", "", "2021")
	w := shown(t, c)
	wantControls(t, c, `"2019" 0/2 Play no-prev`)

	test.Tap(c.next)
	wantControls(t, c, `"2 / 3" 1/2 Play`)
	if got := c.slider.AccessibleValue(); got != "2 / 3" {
		t.Errorf("the slider's value is %q to a screen reader", got)
	}
	test.Tap(c.next)
	wantControls(t, c, `"2021" 2/2 Play no-next`)
	test.Tap(c.prev)
	c.slider.SetValue(0) // as a drag does
	wantControls(t, c, `"2019" 0/2 Play no-prev`)
	ts.GoTo(2)
	wantControls(t, c, `"2021" 2/2 Play no-next`)
	if got := fmt.Sprint(*steps); got != "[1 2 1 0 2]" {
		t.Errorf("steps applied: %s, want each once", got)
	}

	c.SetLabels([]string{"2019", "2020", "now"})
	test.Frame(w.Canvas())
	wantControls(t, c, `"now" 2/2 Play no-next`)
}

// With Loop, the step after the last is the first.
func TestTimelineControls_Loop(t *testing.T) {
	_, c, _ := timelineOf(t, 2, TimelineConfig{Loop: true})
	shown(t, c)
	test.Tap(c.next)
	wantControls(t, c, `"2 / 2" 1/1 Play`)
	test.Tap(c.next)
	wantControls(t, c, `"1 / 2" 0/1 Play no-prev`)
}

// A timeline with nothing to step through has no controls to press, and its
// methods do nothing.
func TestTimelineControls_NothingToStep(t *testing.T) {
	ts, c, steps := timelineOf(t, 0, TimelineConfig{})
	shown(t, c)
	wantControls(t, c, `"" 0/1 Play no-prev no-play no-next no-slider`)
	ts.Next()
	ts.Prev()
	ts.GoTo(1)
	if len(*steps) != 0 || ts.current != 0 {
		t.Errorf("an empty timeline stepped: %v, at %d", *steps, ts.current)
	}
	_, one, _ := timelineOf(t, 1, TimelineConfig{Loop: true})
	wantControls(t, one, `"1 / 1" 0/1 Play no-prev no-play no-next no-slider`)
}

// Play plays to the end, showing Pause; pressed at the end it starts over.
func TestTimelineControls_PlayPause(t *testing.T) {
	ts, c, _ := timelineOf(t, 3, TimelineConfig{Interval: 20 * time.Millisecond})
	shown(t, c)
	bellui.DoAndWait(func() { test.Tap(c.play) })
	eventually(t, "playing to the end", func() bool { return !ts.playing && ts.current == 2 })
	bellui.DoAndWait(func() { wantControls(t, c, `"3 / 3" 2/2 Play no-next`) })

	bellui.DoAndWait(func() {
		test.Tap(c.play)
		wantControls(t, c, `"1 / 3" 0/2 Pause no-prev`)
		test.Tap(c.play)
		wantControls(t, c, `"1 / 3" 0/2 Play no-prev`)
		ts.Play()
		wantControls(t, c, `"1 / 3" 0/2 Pause no-prev`)
		ts.Stop()
		wantControls(t, c, `"1 / 3" 0/2 Play no-prev`)
	})
}

// Paused in the middle, Play goes on from there.
func TestTimelineControls_PlayGoesOn(t *testing.T) {
	ts, c, steps := timelineOf(t, 3, TimelineConfig{Interval: time.Hour})
	shown(t, c)
	ts.GoTo(1)
	test.Tap(c.play)
	if !ts.playing || ts.current != 1 || len(*steps) != 1 {
		t.Errorf("after Play at step 1: playing %v, at %d, steps %v", ts.playing, ts.current, *steps)
	}
	ts.Stop()
}

// AutoPlay starts when the controls are first shown, not when they are made,
// nor while they are hidden. It starts once.
func TestTimelineControls_AutoPlayWhenFirstShown(t *testing.T) {
	ts, c, _ := timelineOf(t, 3, TimelineConfig{Interval: time.Hour, AutoPlay: true})
	tab := container.NewStack(c)
	tab.Hide()
	var w bellui.Window
	bellui.DoAndWait(func() {
		w = shown(t, container.NewStack(tab))
		test.WidgetRenderer(c) // as a container measuring its hidden tabs makes
	})
	time.Sleep(600 * time.Millisecond) // two looks
	if onUI(func() bool { return ts.playing }) {
		t.Fatal("AutoPlay started out of sight")
	}
	bellui.DoAndWait(tab.Show)
	eventually(t, "AutoPlay when shown", func() bool { return ts.playing })
	bellui.DoAndWait(func() {
		wantControls(t, c, `"1 / 3" 0/2 Pause no-prev`)
		ts.Stop()
	})

	// The user paused it: shown again, it stays paused.
	bellui.DoAndWait(func() {
		test.DestroyRenderers(t, c)
		w.SetContent(c)
	})
	time.Sleep(600 * time.Millisecond)
	if onUI(func() bool { return ts.playing }) {
		t.Error("AutoPlay started a second time")
	}
}

// Without AutoPlay nothing plays by itself.
func TestTimelineControls_NoAutoPlay(t *testing.T) {
	ts, c, _ := timelineOf(t, 3, TimelineConfig{Interval: time.Hour})
	bellui.DoAndWait(func() { shown(t, c) })
	time.Sleep(600 * time.Millisecond)
	if onUI(func() bool { return ts.playing }) {
		t.Error("the timeline plays without AutoPlay")
	}
}

// Playback the controls started pauses with them, and goes on when they are
// back: a loop would otherwise go on for a window that is gone. Playback the
// app started is the app's.
func TestTimelineControls_PausesWhenGone(t *testing.T) {
	ts, c, _ := timelineOf(t, 3, TimelineConfig{Interval: time.Hour, Loop: true})
	var w bellui.Window
	bellui.DoAndWait(func() {
		w = shown(t, c)
		test.Tap(c.play)
		test.DestroyRenderers(t, c)
		if ts.playing {
			t.Error("the timeline plays on with its controls gone")
		}
		if n := len(ts.watchers); n != 0 {
			t.Errorf("the gone controls still watch the timeline (%d)", n)
		}
		w.SetContent(container.NewStack(c))
		test.WidgetRenderer(c)
	})
	eventually(t, "going on", func() bool { return ts.playing })

	bellui.DoAndWait(func() {
		ts.Stop()
		ts.Play() // the app's
		test.DestroyRenderers(t, c)
		if !ts.playing {
			t.Error("the controls stopped playback the app started")
		}
		ts.Stop()
	})
}

// Controls gone before they were shown look for the screen no more.
func TestTimelineControls_GoneBeforeShown(t *testing.T) {
	ts, c, _ := timelineOf(t, 3, TimelineConfig{Interval: time.Hour, AutoPlay: true})
	bellui.DoAndWait(func() {
		r := c.CreateRenderer()
		r.Destroy()
		ts.config.AutoPlay = false // so a look that went on is all that could play
		shown(t, c)
	})
	time.Sleep(600 * time.Millisecond)
	if onUI(func() bool { return ts.playing || ts.autoPlayed }) {
		t.Error("AutoPlay started for controls that are gone")
	}
}

// The label's room fits the widest name, so the slider keeps its place as the
// steps go by.
func TestTimelineControls_SliderStaysPut(t *testing.T) {
	ts, c, _ := timelineOf(t, 3, TimelineConfig{}, "a", "a much longer name", "b")
	shown(t, c)
	size := c.slider.Size()
	if size.Width < 50 {
		t.Fatalf("the slider is %v wide", size.Width)
	}
	ts.GoTo(1)
	if got := c.slider.Size(); got != size {
		t.Errorf("the slider went from %v to %v", size, got)
	}
	if c.label.MinSize().Width > c.label.Size().Width {
		t.Errorf("the name needs %v and has %v", c.label.MinSize(), c.label.Size())
	}
}

func TestTimelineControls_SetLabels(t *testing.T) {
	first := []string{"a", "b", "c"}
	_, c, _ := timelineOf(t, 3, TimelineConfig{}, first...)
	first[0] = "changed"
	if got := c.Labels(); got[0] != "a" {
		t.Errorf("the labels follow the slice given to the constructor: %q", got)
	}
	labels := []string{"x", "y", "z"}
	c.SetLabels(labels) // not drawn yet
	w := shown(t, c)
	if got := c.label.Text(); got != "x" {
		t.Errorf("the first drawing shows %q, want x", got)
	}
	labels[0] = "changed"
	c.Labels()[0] = "changed"
	if got := c.Labels(); got[0] != "x" {
		t.Errorf("the labels follow the app's slice: %q", got)
	}
	c.SetLabels([]string{"1", "2", "3"})
	test.Frame(w.Canvas())
	if got := c.label.Text(); got != "1" {
		t.Errorf("after SetLabels it shows %q, want 1", got)
	}
	c.label.SetText("odd") // a redraw would put it right
	c.SetLabels([]string{"1", "2", "3"})
	test.Frame(w.Canvas())
	if got := c.label.Text(); got != "odd" {
		t.Errorf("the same labels draw again: %q", got)
	}
	c.SetLabels(nil)
	test.Frame(w.Canvas())
	if got := c.label.Text(); got == "odd" || got == "1" {
		t.Errorf("without labels it still shows %q", got)
	}
}

type wideFontTheme struct{ bellui.Theme }

func (wideFontTheme) Font(bellui.TextStyle) bellui.Resource { return theme.DefaultTextMonospaceFont() }

// The widest name has room in a ThemeOverride with a wider font (bellui#2319).
func TestThemeOverride_TimelineRoomForNames(t *testing.T) {
	const long = "iiiiiiiiiiiiiiiiiiii"
	_, c, _ := timelineOf(t, 2, TimelineConfig{}, "i", long)
	w := test.NewTempWindow(t, container.NewThemeOverride(c, wideFontTheme{test.Theme()}))
	w.Resize(geo.NewSize(500, 100))
	test.Frame(w.Canvas())
	want := theme.MeasureTextForWidget(long, theme.TextSize(), c.label.TextStyle(), c.label).Width
	if got := c.label.Size().Width; got < want {
		t.Errorf("the name needs %v and has %v", want, got)
	}
}
