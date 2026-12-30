package mmedia

import (
	"testing"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/driver/mobile"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

// countedControls are controls whose callbacks count what input caused.
type countedControls struct {
	*TransportControls
	plays, pauses, stops, seeks, volumes, scrubs int
}

func newCountedControls() *countedControls {
	c := &countedControls{TransportControls: NewTransportControls()}
	c.SetOnPlay(func() { c.plays++ })
	c.SetOnPause(func() { c.pauses++ })
	c.SetOnStop(func() { c.stops++ })
	c.SetOnSeek(func(time.Duration) { c.seeks++ })
	c.SetOnVolume(func(float64) { c.volumes++ })
	c.SetOnScrub(func(time.Duration) { c.scrubs++ })
	c.SetTime(10*time.Second, time.Minute)
	return c
}

// useEveryControl drives each control as a user would: a tap on each button,
// a tap and a drag on each slider, and a hover on the seek bar.
func useEveryControl(c *countedControls) {
	test.Tap(c.playBtn)
	test.Tap(c.stopBtn)
	test.Tap(c.muteBtn)
	for _, s := range []*widget.Slider{c.seekBar, c.volumeBar} {
		s.Resize(geo.NewSize(200, s.MinSize().Height))
		test.TapAt(s, geo.NewPos(150, s.Size().Height/2))
		s.Dragged(&event.DragEvent{PointEvent: event.PointEvent{Position: geo.NewPos(40, 0)}})
		s.DragEnd()
	}
	c.seekBar.OnHover()(0.5)
}

// requireNothingFrom fails if input reached a callback.
func requireNothingFrom(t *testing.T, c *countedControls, when string) {
	t.Helper()
	if c.plays+c.pauses+c.stops+c.seeks+c.volumes+c.scrubs != 0 {
		t.Fatalf("%s: input reached the callbacks: play %d pause %d stop %d seek %d volume %d scrub %d",
			when, c.plays, c.pauses, c.stops, c.seeks, c.volumes, c.scrubs)
	}
}

// Disabled controls take no input from any control, before and after they
// are first drawn; Enable restores every control (#1278).
func TestTransportControlsDisableRefusesInput(t *testing.T) {
	for _, drawn := range []bool{false, true} {
		test.NewTempApp(t)
		c := newCountedControls()
		if drawn {
			w := test.NewTempWindow(t, c.TransportControls) // the widget itself, not the wrapper
			w.Resize(geo.NewSize(600, 200))
		}
		c.Disable()
		if !c.Disabled() {
			t.Fatal("Disabled() false after Disable")
		}
		for i, part := range c.parts() {
			if !part.Disabled() {
				t.Errorf("drawn %v: control %d enabled while the controls are disabled", drawn, i)
			}
		}
		muted := c.muted
		useEveryControl(c)
		requireNothingFrom(t, c, "disabled")
		if c.muted != muted {
			t.Errorf("drawn %v: the mute button toggled while disabled", drawn)
		}

		c.Enable()
		for i, part := range c.parts() {
			if part.Disabled() {
				t.Errorf("drawn %v: control %d still disabled after Enable", drawn, i)
			}
		}
		useEveryControl(c)
		if c.plays == 0 || c.stops == 0 || c.seeks == 0 || c.volumes == 0 || c.scrubs == 0 {
			t.Errorf("drawn %v: after Enable some control does nothing: play %d stop %d seek %d volume %d scrub %d",
				drawn, c.plays, c.stops, c.seeks, c.volumes, c.scrubs)
		}
	}
}

// What the player drives still shows on disabled controls: the position moves
// the seek bar and the time label, the play state changes the button's icon,
// and the volume moves the volume bar.
func TestTransportControlsDisabledStillFollowPlayback(t *testing.T) {
	test.NewTempApp(t)
	c := newCountedControls()
	c.Disable()

	c.SetTime(30*time.Second, time.Minute)
	if got := c.seekBar.Value(); got != 0.5 {
		t.Errorf("seek bar at %v after SetTime to the middle, want 0.5", got)
	}
	if got, want := c.timeLabel.Text(), "00:30 / 01:00"; got != want {
		t.Errorf("time label %q, want %q", got, want)
	}
	icon := c.playBtn.Icon()
	c.SetPlaying(true)
	if c.playBtn.Icon() == icon {
		t.Error("the play button's icon didn't follow SetPlaying while disabled")
	}
	c.SetVolume(0.25)
	if got := c.volumeBar.Value(); got != 0.25 {
		t.Errorf("volume bar at %v after SetVolume(0.25), want 0.25", got)
	}
	requireNothingFrom(t, c, "following playback")
}

// The seek bar has a second reason to be disabled, a live source. Enabling
// the controls leaves it disabled for one, and a source that becomes seekable
// while the controls are disabled keeps it disabled until they are enabled.
func TestTransportControlsDisableKeepsALiveSourceUnseekable(t *testing.T) {
	test.NewTempApp(t)
	c := newCountedControls()

	c.SetSeekable(false)
	c.Disable()
	c.Enable()
	if !c.seekBar.Disabled() {
		t.Error("Enable enabled the seek bar of a live source")
	}
	if c.playBtn.Disabled() {
		t.Error("Enable left the play button disabled")
	}

	c.Disable()
	c.SetSeekable(true)
	if !c.seekBar.Disabled() {
		t.Error("SetSeekable(true) enabled the seek bar of disabled controls")
	}
	c.Enable()
	if c.seekBar.Disabled() {
		t.Error("the seek bar of a seekable source stayed disabled after Enable")
	}
}

// A scrub preview showing when the controls are disabled is taken down, and
// disabling without one reports no scrub end.
func TestTransportControlsDisableEndsAScrub(t *testing.T) {
	test.NewTempApp(t)
	c := newCountedControls()
	ends := 0
	c.SetOnScrubEnd(func() { ends++ })
	preview := widget.NewLabel("preview")
	c.SetScrubPreview(preview, geo.NewSize(80, 40))

	c.Disable()
	c.Enable()
	if ends != 0 {
		t.Fatalf("disabling with no scrub reported %d scrub end(s)", ends)
	}

	c.seekBar.OnHover()(0.5)
	if !c.previewShown {
		t.Fatal("precondition: hovering the seek bar shows the preview")
	}
	c.Disable()
	if c.previewShown || preview.Visible() {
		t.Error("the scrub preview stayed up on disabled controls")
	}
	if ends != 1 {
		t.Errorf("disabling mid-scrub reported %d scrub end(s), want 1", ends)
	}
}

// An AudioPlayer passes its state to its controls. Playback from code goes on
// while it is disabled, and the controls follow it (#1278). Taking the player
// out of its window and putting it back keeps it disabled: the state is the
// widget's, not its renderer's.
func TestAudioPlayerDisable(t *testing.T) {
	test.NewTempApp(t)
	pb := newAudioPlaybackFromPipeline(clipPipeline(t, 2000), buildOptions(nil))
	defer closeWithin(t, pb.Close)
	ap := NewAudioPlayerFor(pb)
	defer ap.Close()
	var _ core.Disableable = ap
	w := test.NewTempWindow(t, ap)
	w.Resize(geo.NewSize(600, 300))

	ap.Disable()
	if !ap.Disabled() || !ap.controls.Disabled() {
		t.Fatalf("Disable: player %v, controls %v", ap.Disabled(), ap.controls.Disabled())
	}
	test.Tap(ap.controls.playBtn)
	time.Sleep(100 * time.Millisecond)
	if pb.IsPlaying() {
		t.Fatal("a tap on a disabled player's play button started playback")
	}

	ap.Play() // from code
	if !playingWithin(pb.IsPlaying, 500*time.Millisecond) {
		t.Fatal("Play from code didn't play a disabled player")
	}
	// The seek bar follows the position continuously; the label only in whole
	// seconds, too coarse to wait for here.
	// Playback moves the bar on the main goroutine, so it is read there.
	seekAt := func() (v float64) {
		bellui.DoAndWait(func() { v = ap.controls.seekBar.Value() })
		return v
	}
	start := seekAt()
	moved := false
	for deadline := time.Now().Add(2 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if seekAt() > start {
			moved = true
			break
		}
	}
	if !moved {
		t.Errorf("a disabled player's seek bar stayed at %v while playing", start)
	}

	w.SetContent(widget.NewLabel("elsewhere"))
	w.SetContent(ap)
	if !ap.controls.playBtn.Disabled() {
		t.Error("putting the player back in its window enabled its controls")
	}

	ap.Enable()
	if ap.Disabled() || ap.controls.Disabled() || ap.controls.playBtn.Disabled() {
		t.Error("Enable left the player or its controls disabled")
	}
	ap.Pause()
}

// VideoPlayer is deliberately not core.Disableable because it takes no input
// (owner decision on #1278). This fails the day it gains an input handler or a
// Disable method: then whether disabled should reach it is a question again.
func TestVideoPlayerTakesNoInputSoIsNotDisableable(t *testing.T) {
	var vp any = (*VideoPlayer)(nil)
	for name, has := range map[string]bool{
		"core.Disableable":        is[core.Disableable](vp),
		"event.Tappable":          is[event.Tappable](vp),
		"event.SecondaryTappable": is[event.SecondaryTappable](vp),
		"event.DoubleTappable":    is[event.DoubleTappable](vp),
		"event.LongPressable":     is[event.LongPressable](vp),
		"event.Draggable":         is[event.Draggable](vp),
		"event.Scrollable":        is[event.Scrollable](vp),
		"event.Focusable":         is[event.Focusable](vp),
		"desktop.Mouseable":       is[desktop.Mouseable](vp),
		"event.Hoverable":         is[event.Hoverable](vp),
		"desktop.Keyable":         is[desktop.Keyable](vp),
		"mobile.Touchable":        is[mobile.Touchable](vp),
	} {
		if has {
			t.Errorf("VideoPlayer is %s now: revisit #1278's decision that it is not disableable", name)
		}
	}
}

func is[T any](v any) bool {
	_, ok := v.(T)
	return ok
}

// Disable drops a focus held by one of the controls. Neither type takes the
// focus itself; each part that can is disabled, and a disabled widget gives
// its focus up (#1221).
func TestTransportControlsDisableDropsFocus(t *testing.T) {
	tc := NewTransportControls()
	w := test.NewTempWindow(t, tc)
	for _, part := range []event.Focusable{tc.seekBar, tc.playBtn} {
		tc.Enable()
		w.Canvas().Focus(part)
		if w.Canvas().Focused() != part {
			t.Fatalf("%T did not take the focus: the test measures nothing", part)
		}
		tc.Disable()
		if f := w.Canvas().Focused(); f != nil {
			t.Errorf("focus on %T after Disable, want none", f)
		}
	}
}
