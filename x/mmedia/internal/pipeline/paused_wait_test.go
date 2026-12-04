package pipeline

import (
	"image"
	"sync/atomic"
	"testing"
	"time"
)

// TestPausedPipelineWaitsForAChange pins #1712: paused, the decoder and the
// display each looked at the state every 10 ms, so a paused song woke the app
// about 190 times a second. Measured on an Android phone, that was about half
// of a paused app's CPU. Paused, both loops now wait until Play, Stop or a
// seek wakes them.
func TestPausedPipelineWaitsForAChange(t *testing.T) {
	p := newTestPipeline(t, &clipSource{frames: 300})
	defer p.Close()

	var shown atomic.Int64
	p.SetOnFrame(func(*image.RGBA) { shown.Add(1) })

	p.Play()
	time.Sleep(200 * time.Millisecond)
	p.Pause()
	time.Sleep(100 * time.Millisecond) // both loops reach their paused wait

	before := p.pausedPasses.Load()
	if before == 0 {
		t.Fatal("neither loop went through its paused branch, so this measured nothing")
	}
	time.Sleep(500 * time.Millisecond)
	if n := p.pausedPasses.Load() - before; n > 2 {
		t.Errorf("the paused loops went round %d times in 500 ms with nothing changing, want at most 2", n)
	}

	// A change still wakes them: resumed, frames show again.
	was := shown.Load()
	p.Play()
	deadline := time.Now().Add(2 * time.Second)
	for shown.Load() == was && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if shown.Load() == was {
		t.Fatal("no frame shown within 2 s of resuming")
	}
}
