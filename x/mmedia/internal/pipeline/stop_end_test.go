package pipeline

import (
	"image"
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
		p := newTestPipeline(t, &clipSource{frames: 3})
		p.SetOnFrame(func(*image.RGBA) {}) // without it no frame is queued
		p.SetOnEnd(func() { ends.Add(1) })

		p.Play()
		if !eventually(p.sourceEnded) {
			t.Fatal("the clip was not decoded")
		}
		passes := p.pausedPasses.Load()
		p.Pause()
		if !eventually(func() bool { return p.pausedPasses.Load() > passes }) {
			t.Fatal("the display did not rest on the pause")
		}
		p.Stop()
		p.Close()
	}
	if n := ends.Load(); n > 0 {
		t.Errorf("%d of %d stops of a paused clip reported its end", n, tries)
	}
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
