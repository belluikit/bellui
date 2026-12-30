package mmedia

import (
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/x/mmedia/v2/internal/codecset"
)

// SetLoop while the clip keeps ending: the end callback reads the loop flag
// on the pipeline's display goroutine (#1827). The race detector is the
// check; the test also makes sure the clip really wrapped meanwhile.
func TestSetLoopWhilePlaying(t *testing.T) {
	test.NewTempApp(t)
	type looper interface {
		Play()
		Close()
		SetLoop(bool)
		IsPlaying() bool
	}
	build := map[string]func(*shortClip) (looper, error){
		"MediaPlayer": func(c *shortClip) (looper, error) {
			return newMediaPlayerFromPipeline(newTestPipeline(t, c), buildOptions([]Option{WithLoop()}), "")
		},
		"VideoPlayer": func(c *shortClip) (looper, error) {
			return newVideoPlayerFromPipeline(newTestPipeline(t, c), buildOptions([]Option{WithLoop()}))
		},
	}
	for name, newPlayer := range build {
		t.Run(name, func(t *testing.T) {
			clip := &shortClip{frames: 3} // 0.1 s, so it ends several times
			p, err := newPlayer(clip)
			if err != nil {
				t.Fatal(err)
			}
			defer p.Close()
			p.Play()

			deadline := time.Now().Add(600 * time.Millisecond)
			for time.Now().Before(deadline) {
				p.SetLoop(true)
				time.Sleep(time.Millisecond)
			}
			// Not a single look: the player reads as stopped while it wraps.
			if !playingWithin(p.IsPlaying, 500*time.Millisecond) {
				t.Error("not playing: the loop did not keep the clip going")
			}
		})
	}
}

// Attaching subtitles to a player that is already playing neither races
// the time callback nor drops the app's WithOnTimeUpdate (#1827).
func TestSubtitlesKeepTheAppsTimeCallback(t *testing.T) {
	test.NewTempApp(t)
	var appTicks atomic.Int64
	clip := &shortClip{frames: 90} // three seconds
	mp, err := newMediaPlayerFromPipeline(newTestPipeline(t, clip),
		buildOptions([]Option{WithOnTimeUpdate(func(time.Duration, time.Duration) { appTicks.Add(1) })}), "")
	if err != nil {
		t.Fatal(err)
	}
	defer mp.Close()
	mp.Play()
	bellui.DoAndWait(func() {}) // tells the race detector that the test waits now
	time.Sleep(250 * time.Millisecond)

	so := NewSubtitleOverlay()
	if err := so.LoadSRT(strings.NewReader("1\n00:00:00,000 --> 00:00:10,000\nhello\n")); err != nil {
		t.Fatal(err)
	}
	MediaPlayerWithSubtitles(mp, so)
	attached := appTicks.Load()
	bellui.DoAndWait(func() {})
	time.Sleep(400 * time.Millisecond)

	if got := appTicks.Load(); got <= attached {
		t.Errorf("WithOnTimeUpdate stopped once subtitles were attached: %d ticks before, %d after", attached, got)
	}
	var text string
	bellui.DoAndWait(func() { text = so.label.Text() })
	if text != "hello" {
		t.Errorf("subtitle shows %q, want %q", text, "hello")
	}
}

// The preview's size is measured where the label's text is set, on the main
// goroutine. Measuring it from the decode goroutine raced setTime (#1827).
func TestScrubPreviewMeasuresTheLabelOnMain(t *testing.T) {
	codecset.NeedsMedia(t) // the fixture is a video
	test.NewTempApp(t)
	p := newScrubPreview(urlTestMedia)
	defer p.close()
	frame, err := p.thumb.FrameAt(0) // opens the decoder, so Size is known
	if err != nil {
		t.Fatal(err)
	}
	var resizes atomic.Int64
	p.onResize = func(geo.Size) { resizes.Add(1) }

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for range 200 {
			p.mu.Lock()
			p.aspectKnown = false // measure on every frame
			p.mu.Unlock()
			p.show(frame)
		}
	}()
	for i := range 200 {
		bellui.DoAndWait(func() { p.setTime(time.Duration(i) * time.Second) })
	}
	wg.Wait()
	if resizes.Load() == 0 {
		t.Error("the preview never reported its size: the test measured nothing")
	}
}
