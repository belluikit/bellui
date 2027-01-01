package pipeline

import (
	"image"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// TestStopWhilePausedReportsNoEnd pins #2140: with a few frames of the clip
// left, all queued, Stop woke the paused display, which could run through them
// to the end marker and report the end. It did in about one stop in ten.
func TestStopWhilePausedReportsNoEnd(t *testing.T) {
	const tries = 100
	var ends atomic.Int64
	for range tries {
		stopPausedClip(t, &ends)
	}
	if n := ends.Load(); n > 0 {
		t.Errorf("%d of %d stops of a paused clip reported its end", n, tries)
	}
}

// stopPausedClip plays a short clip, pauses it once it is all decoded, and
// stops it with the display resting on the pause, a frame and the end marker
// still queued. Each end the clip reports is added to ends.
//
// The clip's first frame holds the display until the pause has taken effect.
// The clip lasts 0.1 s, and when the test only raced it, a machine that stalled
// the test for 40 ms let it play to its end first: Pause then did nothing, and
// the display never rested on it (#2306).
func stopPausedClip(t *testing.T, ends *atomic.Int64) {
	t.Helper()
	p := newTestPipeline(t, &clipSource{frames: 3})
	defer p.Close()
	held, release := make(chan struct{}), make(chan struct{})
	var first, released sync.Once
	letGo := func() { released.Do(func() { close(release) }) }
	defer letGo() // before Close, which waits for the display
	// Without an onFrame no frame is queued.
	p.SetOnFrame(func(*image.RGBA) { first.Do(func() { close(held); <-release }) })
	p.SetOnEnd(func() { ends.Add(1) })

	p.Play()
	select {
	case <-held:
	case <-time.After(2 * time.Second):
		t.Fatal("no frame was shown")
	}
	// The decoder marks the source ended before it queues the end marker. A
	// decoder that stalled between the two left the marker out of the queue
	// when Stop came, and such a try could not report an end with the fix for
	// #2140 taken out. So wait for the marker: with the first frame held, the
	// queue holds the other decoded frames and the marker.
	if !eventually(func() bool {
		pool := p.pool.Load()
		return p.sourceEnded() && pool != nil && int64(len(pool.queue)) == p.framesDecoded.Load()
	}) {
		t.Fatal("the clip was not decoded to its end marker")
	}
	passes := p.pausedPasses.Load()
	p.Pause()
	if !p.state.IsPaused() {
		t.Fatal("the clip had stopped playing before the pause")
	}
	letGo()
	if !eventually(func() bool { return p.pausedPasses.Load() > passes }) {
		t.Fatal("the display did not rest on the pause")
	}
	p.Stop()
}

// TestEndStands covers what can come between the display taking the end marker
// and reporting the end.
func TestEndStands(t *testing.T) {
	for name, tt := range map[string]struct {
		then func(p *Pipeline, stop chan struct{})
		want bool
	}{
		"nothing":           {func(*Pipeline, chan struct{}) {}, true},
		"stop":              {func(p *Pipeline, _ chan struct{}) { p.state.Set(StateStopped) }, false},
		"seek":              {func(p *Pipeline, _ chan struct{}) { p.seekGen.Add(1) }, false},
		"pause, then play":  {pauseThen(func(p *Pipeline, _ chan struct{}) { p.state.Set(StatePlaying) }), true},
		"pause, then stop":  {pauseThen(func(p *Pipeline, _ chan struct{}) { p.state.Set(StateStopped) }), false},
		"pause, then close": {pauseThen(func(_ *Pipeline, stop chan struct{}) { close(stop) }), false},
		"pause, seek and play": {pauseThen(func(p *Pipeline, _ chan struct{}) {
			p.seekGen.Add(1)
			p.state.Set(StatePlaying)
		}), false},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				p := newTestPipeline(t, &clipSource{frames: 2})
				stop := make(chan struct{})
				p.state.Set(StatePlaying)
				gen := p.seekGen.Load()
				tt.then(p, stop)
				if got := p.endStands(stop, gen); got != tt.want {
					t.Errorf("got %v, want %v", got, tt.want)
				}
				p.state.Set(StateStopped)
			})
		})
	}
}

// pauseThen pauses p, and does next a second later.
func pauseThen(next func(*Pipeline, chan struct{})) func(*Pipeline, chan struct{}) {
	return func(p *Pipeline, stop chan struct{}) {
		p.state.Set(StatePaused)
		go func() {
			time.Sleep(time.Second)
			next(p, stop)
		}()
	}
}

func eventually(cond func() bool) bool {
	for end := time.Now().Add(2 * time.Second); time.Now().Before(end); time.Sleep(time.Millisecond) {
		if cond() {
			return true
		}
	}
	return false
}
