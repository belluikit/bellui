package main

import (
	"bytes"
	_ "embed" // the clip
	"image"
	"image/draw"
	"log"
	"os"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/widget"

	"github.com/belluikit/bellui/x/mmedia/v2"
)

// clip is ten seconds of FFmpeg's test pattern, which shows the second it is
// at, with a 440 Hz tone:
//
//	ffmpeg -f lavfi -i testsrc=duration=10:size=320x240:rate=30 \
//	  -f lavfi -i sine=frequency=440:duration=10 \
//	  -c:v libx264 -preset slow -crf 30 -g 30 -pix_fmt yuv420p \
//	  -c:a aac -b:a 32k -ac 1 -movflags +faststart clip.mp4
//
//go:embed clip.mp4
var clip []byte

// session is what playprobe does without a file, on a phone too: it plays the
// clip in a MediaPlayer with sound, and pauses it, seeks it and takes it off
// screen, as an app does. It logs a PASS or FAIL line for each step.
type session struct {
	w      bellui.Window
	tabs   *container.AppTabs
	player *mmedia.MediaPlayer
	failed bool
}

func newSession(w bellui.Window) *session {
	player, err := mmedia.NewMediaPlayer(bytes.NewReader(clip), mmedia.WithOnError(func(err error) {
		log.Printf("playprobe error=%v", err)
	}))
	if err != nil {
		log.Fatalf("playprobe FAIL: open the clip: %v", err)
	}
	s := &session{w: w, player: player}
	s.tabs = container.NewAppTabs(
		container.NewTabItem("Video", player),
		container.NewTabItem("Other", widget.NewLabel("The sound plays on.")),
	)
	w.SetContent(s.tabs)
	return s
}

func (s *session) check(ok bool, format string, args ...any) {
	verdict := "PASS"
	if !ok {
		verdict, s.failed = "FAIL", true
	}
	log.Printf("playprobe "+verdict+": "+format, args...)
}

// picture is the part of the window above the controls, where the video is.
func (s *session) picture() (img *image.RGBA) {
	bellui.DoAndWait(func() {
		all := s.w.Canvas().Capture()
		if all == nil {
			return
		}
		scale := s.w.Canvas().Scale()
		at := bellui.CurrentApp().Driver().AbsolutePositionForObject(s.player)
		size := s.player.Size()
		img = image.NewRGBA(image.Rect(
			int(at.X*scale), int(at.Y*scale),
			int((at.X+size.Width)*scale), int((at.Y+size.Height-controlsHeight)*scale)))
		draw.Draw(img, img.Bounds(), all, img.Bounds().Min, draw.Src)
	})
	return img
}

// controlsHeight is more than two rows of controls take.
const controlsHeight = 120

func changed(a, b *image.RGBA) (n int) {
	if a == nil || b == nil {
		return -1
	}
	r := a.Bounds().Intersect(b.Bounds())
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				n++
			}
		}
	}
	return n
}

func (s *session) run() {
	near := func(got, want, by time.Duration) bool { return (got - want).Abs() <= by }
	do := bellui.DoAndWait

	time.Sleep(time.Second) // the window is up
	do(s.player.Play)
	pressed := time.Now()
	for s.player.CurrentTime() < 300*time.Millisecond && time.Since(pressed) < 10*time.Second {
		time.Sleep(20 * time.Millisecond) // a phone takes a while to start its sound
	}
	log.Printf("playprobe: 300ms of the clip had played %v after Play", time.Since(pressed).Round(time.Millisecond))
	at, first := s.player.CurrentTime(), s.picture()
	time.Sleep(time.Second)
	now, second := s.player.CurrentTime(), s.picture()
	s.check(near(now-at, time.Second, 400*time.Millisecond), "playing: the time went from %v to %v in a second", at, now)
	s.check(changed(first, second) > 0, "playing: %d pixels of the video changed", changed(first, second))

	do(s.player.Pause)
	time.Sleep(300 * time.Millisecond)
	at, first = s.player.CurrentTime(), s.picture()
	time.Sleep(700 * time.Millisecond)
	now, second = s.player.CurrentTime(), s.picture()
	s.check(now == at, "paused: the time stayed at %v (%v)", at, now)
	s.check(changed(first, second) == 0, "paused: %d pixels of the video changed", changed(first, second))

	do(func() { s.player.Seek(6 * time.Second) })
	time.Sleep(700 * time.Millisecond)
	now, second = s.player.CurrentTime(), s.picture()
	s.check(near(now, 6*time.Second, 200*time.Millisecond), "seek to 6s while paused: the time is %v", now)
	s.check(changed(first, second) > 0, "seek while paused: %d pixels of the video changed", changed(first, second))

	do(s.player.Play)
	time.Sleep(300 * time.Millisecond)
	do(func() { s.tabs.SelectIndex(1) })
	at = s.player.CurrentTime()
	time.Sleep(time.Second)
	now = s.player.CurrentTime()
	s.check(near(now-at, time.Second, 400*time.Millisecond), "on another tab: the time went from %v to %v in a second", at, now)
	do(s.player.Pause)
	time.Sleep(200 * time.Millisecond)
	do(func() { s.tabs.SelectIndex(0) })
	time.Sleep(500 * time.Millisecond)
	first = s.picture()
	s.check(changed(second, first) > 0, "back while paused: the newest frame shows, %d pixels differ from the one at 6s", changed(second, first))

	do(func() {
		s.player.Seek(time.Second)
		s.player.Play()
	})
	time.Sleep(700 * time.Millisecond)
	first = s.picture()
	time.Sleep(500 * time.Millisecond)
	second = s.picture()
	now = s.player.CurrentTime()
	s.check(near(now, 2200*time.Millisecond, 700*time.Millisecond), "seek to 1s and play: the time is %v", now)
	s.check(changed(first, second) > 0, "playing again: %d pixels of the video changed", changed(first, second))

	st := s.player.Stats()
	log.Printf("playprobe stats: decoded %d, shown %d, dropped %d", st.FramesDecoded, st.FramesRendered, st.FramesDropped)
	result := "PASS"
	if s.failed {
		result = "FAIL"
	}
	log.Printf("playprobe session: %s", result)
}

// runSession is the program without arguments.
func runSession(a bellui.App, quit bool) {
	w := a.NewWindow("playprobe")
	w.Resize(geo.NewSize(700, 560))
	s := newSession(w)
	a.Lifecycle().SetOnStarted(func() {
		go func() {
			s.run()
			if !quit {
				return
			}
			bellui.DoAndWait(s.player.Close)
			if s.failed {
				os.Exit(1)
			}
			bellui.Do(a.Quit)
		}()
	})
	bellui.ShowAndRun(w)
}
