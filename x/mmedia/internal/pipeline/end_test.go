package pipeline

import (
	"image"
	"sync"
	"testing"
	"time"
)

// TestEndReportsTheFullDuration: time updates come every 100 ms, so the last
// one before the end of a stream fell short of it, and nothing reported the
// end itself: a progress bar stopped short of the end, and with nothing to stop
// it the clock ran on past the duration.
func TestEndReportsTheFullDuration(t *testing.T) {
	clip := &clipSource{frames: 20} // two thirds of a second
	p := newTestPipeline(t, clip)
	defer p.Close()
	p.SetOnFrame(func(*image.RGBA) {})

	var mu sync.Mutex
	var last time.Duration
	p.SetOnTime(func(current, _ time.Duration) {
		mu.Lock()
		last = current
		mu.Unlock()
	})
	ended := make(chan struct{})
	p.SetOnEnd(func() { close(ended) })

	p.Play()
	select {
	case <-ended:
	case <-time.After(3 * time.Second):
		t.Fatal("the stream did not end")
	}

	mu.Lock()
	reported := last
	mu.Unlock()
	if reported != clip.Duration() {
		t.Errorf("last time reported %v; want the %v duration", reported, clip.Duration())
	}
	time.Sleep(200 * time.Millisecond)
	if now := p.CurrentTime(); now != clip.Duration() {
		t.Errorf("time %v after the end; want it to rest at %v", now, clip.Duration())
	}
}

// TestAfterTheEndTheTimeStaysAtTheDuration pins #1530's race: the decoder
// follows the audio every 10 ms while it waits at the end, and one call can
// land just after reportEnd has rested the clock at the duration. The
// position is the heard one, short of the end while the device sounds what it
// queued, so set then it took the clock back off the end: 3.98 s of a 4 s
// video on a Mac. Once the end is reported, following the audio leaves the
// clock where it is.
func TestAfterTheEndTheTimeStaysAtTheDuration(t *testing.T) {
	withAudioOutput(t, detachedDevice) // no sound card on a CI runner
	p := newTestPipeline(t, &shortSong{})
	defer p.Close()
	if p.audioOutput == nil || p.Duration() == 0 {
		t.Fatal("the song has no audio or no duration: the test measures nothing")
	}
	p.reportEnd()
	if heard := p.audioOutput.PlaybackPosition(); heard == p.Duration() {
		t.Fatalf("the audio position is the %v duration: following it would not move the clock, and the test measures nothing", heard)
	}
	p.followAudio() // the decoder's, landing after the end
	if now := p.CurrentTime(); now != p.Duration() {
		t.Errorf("time %v after following the audio at the end; want it to stay at %v", now, p.Duration())
	}
}
