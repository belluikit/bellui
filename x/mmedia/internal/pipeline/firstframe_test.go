package pipeline

import (
	"image"
	"testing"
	"time"
)

// slowDecodeSource is a slowSeekSource whose decoder takes per for each frame,
// as on a loaded machine or a slow phone.
type slowDecodeSource struct {
	slowSeekSource
	per time.Duration
}

func (s *slowDecodeSource) Decode(d time.Duration) {
	time.Sleep(s.per)
	s.slowSeekSource.Decode(d)
}

// TestSlowDecodeStillStartsAtTheFirstFrame pins #1709. The display waits for
// prerollFrames before it starts, while the clock already runs. At 4 ms a
// frame that wait is at least 120 ms, so the first frame was four frames late
// when the display reached it, and it was dropped with the two after it:
// playback began at frame 3. It begins at frame 0 now, on a first Play and on
// a Play after Stop.
func TestSlowDecodeStillStartsAtTheFirstFrame(t *testing.T) {
	for _, stopFirst := range []bool{false, true} {
		name := "first play"
		if stopFirst {
			name = "play after stop"
		}
		t.Run(name, func(t *testing.T) {
			src := &slowDecodeSource{slowSeekSource: slowSeekSource{clipSource: clipSource{frames: 300}}, per: 4 * time.Millisecond}
			p := newTestPipeline(t, src)
			defer p.Close()
			var shown frameLog
			p.SetOnFrame(shown.record)
			if stopFirst {
				p.Play()
				time.Sleep(500 * time.Millisecond)
				p.Stop()
			}

			mark, dropped := shown.len(), p.framesDropped.Load()
			p.Play()
			deadline := time.Now().Add(3 * time.Second)
			for shown.len() == mark && time.Now().Before(deadline) {
				time.Sleep(5 * time.Millisecond)
			}
			if got := prerollExit(p.prerollEnd.Load()); got != prerollQueued {
				t.Fatalf("the display started with the preroll %v; want it to wait for a full queue, which is what makes the first frame late", got)
			}
			after := shown.since(mark)
			if len(after) == 0 || after[0] != 0 {
				t.Errorf("frames after Play: %v, %d dropped; want them to start at frame 0",
					after, p.framesDropped.Load()-dropped)
			}
		})
	}
}

// earlySeekSource lands a seek before its target, as a decoder that starts
// from the keyframe before it does.
type earlySeekSource struct {
	slowDecodeSource
	early time.Duration
}

func (s *earlySeekSource) Seek(pos time.Duration) { s.slowDecodeSource.Seek(pos - s.early) }

// TestLateFirstFrameNeverPutsTheClockBeforeTheTarget pins the other half of
// #1709's fix: the clock moves back to a late first frame, but never to before
// the seek's target, even when the source lands before it. A slider following
// the time would otherwise jump back past where the user put it.
func TestLateFirstFrameNeverPutsTheClockBeforeTheTarget(t *testing.T) {
	src := &earlySeekSource{
		slowDecodeSource: slowDecodeSource{slowSeekSource: slowSeekSource{clipSource: clipSource{frames: 300}}, per: 4 * time.Millisecond},
		early:            100 * time.Millisecond,
	}
	p := newTestPipeline(t, src)
	defer p.Close()
	var shown frameLog
	p.SetOnFrame(shown.record)

	const target = time.Second
	p.Seek(target)
	p.Play()
	lowest := time.Duration(1 << 62)
	deadline := time.Now().Add(3 * time.Second)
	for shown.len() < 3 && time.Now().Before(deadline) {
		lowest = min(lowest, p.CurrentTime())
		time.Sleep(time.Millisecond)
	}
	if shown.len() == 0 {
		t.Fatal("no frame shown: the test measures nothing")
	}
	if src.lastSeek.Load() != int64(target-src.early) {
		t.Fatalf("the source landed at %v; want %v, before the target", time.Duration(src.lastSeek.Load()), target-src.early)
	}
	if first := shown.since(0)[0]; first != 27 {
		t.Fatalf("the first frame shown was %d; want frame 27, the one 100 ms before the target, which is what tests the floor", first)
	}
	if lowest < target {
		t.Errorf("the time read %v after a seek to %v; want it never before the target", lowest, target)
	}
}

// TestLateFrameMidPlaybackIsStillSkipped holds #1709's fix to the first frame.
// Later in playback a late frame is skipped as before, and the wall clock runs
// on: moving it back there would slow the video down by every stall instead of
// catching up with it.
func TestLateFrameMidPlaybackIsStillSkipped(t *testing.T) {
	p := newTestPipeline(t, &clipSource{frames: 300})
	defer p.Close()
	var shown frameLog
	stalled := make(chan struct{})
	// Read while the display is still inside the slow render, so before it
	// can skip anything: read after it returns, the skipping had sometimes
	// happened already, on CI's macOS runner, and looked like none at all.
	var dropped int64
	var before time.Duration
	p.SetOnFrame(func(img *image.RGBA) {
		shown.record(img)
		if frameIndex(img) == 10 {
			time.Sleep(300 * time.Millisecond) // one slow render, nine frames long
			dropped, before = p.framesDropped.Load(), p.CurrentTime()
			close(stalled)
		}
	})

	p.Play()
	select {
	case <-stalled:
	case <-time.After(3 * time.Second):
		t.Fatal("frame 10 was never shown: the test measures nothing")
	}
	time.Sleep(200 * time.Millisecond)
	if after := p.CurrentTime(); after < before {
		t.Errorf("the time went back from %v to %v after a stall; want the clock to run on", before, after)
	}
	if p.framesDropped.Load() == dropped {
		t.Errorf("no frame skipped after a 300 ms stall, frames %v; want the display to catch up", shown.since(0))
	}
}
