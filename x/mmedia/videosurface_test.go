package mmedia

import (
	"fmt"
	"image"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
	"github.com/belluikit/bellui/x/mmedia/v2/internal/audio"
	"github.com/belluikit/bellui/x/mmedia/v2/internal/pipeline"
)

// TestMain starts a test app so bellui.Do has a driver to queue onto. Without
// one it panics with "Attempt to access current Bellui app when none is started",
// which is also what a library consumer would hit if a frame arrived before the
// app was running.
//
// It also lets these tests build players with sound where there is no sound
// card, as on a Linux CI runner: there a player's construction fails on the
// device (#690), and these tests are about the widgets, not the device, which
// internal/audio and internal/pipeline test. Where a device opens, it is used.
func TestMain(m *testing.M) {
	test.NewApp()
	restore := pipeline.SetAudioOutputForTests(audioOrDetached)
	code := m.Run()
	restore()
	os.Exit(code)
}

// audioOrDetached opens the audio device, or, where it will not open, an
// Output on no device that plays nothing.
func audioOrDetached(channels int) (*audio.Output, error) {
	out, err := audio.NewOutput(channels)
	if err != nil {
		reportNoDevice.Do(func() {
			fmt.Fprintf(os.Stderr, "mmedia tests: no audio device, players play silent: %v\n", err)
		})
		return audio.NewDetachedOutput(channels), nil
	}
	return out, nil
}

// reportNoDevice says once that there is no device.
var reportNoDevice sync.Once

func TestAspectLayoutLetterboxes(t *testing.T) {
	// 16:9 video in a 4:3 area — bars top and bottom, full width.
	l := aspectLayout{width: 1920, height: 1080}
	obj := canvas.NewRaster(nil)
	l.Layout([]core.CanvasObject{obj}, geo.NewSize(800, 600))

	if got := obj.Size(); got.Width != 800 || got.Height != 450 {
		t.Errorf("size = %v, want 800x450", got)
	}
	if got := obj.Position(); got.X != 0 || got.Y != 75 {
		t.Errorf("position = %v, want (0,75) — centred vertically", got)
	}
}

func TestAspectLayoutPillarboxes(t *testing.T) {
	// 4:3 video in a 16:9 area — bars left and right, full height.
	l := aspectLayout{width: 640, height: 480}
	obj := canvas.NewRaster(nil)
	l.Layout([]core.CanvasObject{obj}, geo.NewSize(1600, 900))

	if got := obj.Size(); got.Width != 1200 || got.Height != 900 {
		t.Errorf("size = %v, want 1200x900", got)
	}
	if got := obj.Position(); got.X != 200 || got.Y != 0 {
		t.Errorf("position = %v, want (200,0) — centred horizontally", got)
	}
}

func TestAspectLayoutExactMatchFills(t *testing.T) {
	l := aspectLayout{width: 1920, height: 1080}
	obj := canvas.NewRaster(nil)
	l.Layout([]core.CanvasObject{obj}, geo.NewSize(1280, 720))

	if got := obj.Size(); got.Width != 1280 || got.Height != 720 {
		t.Errorf("size = %v, want 1280x720 (no bars)", got)
	}
}

// TestAspectLayoutDegenerate guards the paths that would divide by zero.
func TestAspectLayoutDegenerate(t *testing.T) {
	obj := canvas.NewRaster(nil)
	for _, tc := range []struct {
		name string
		l    aspectLayout
		size geo.Size
	}{
		{"zero video size", aspectLayout{0, 0}, geo.NewSize(800, 600)},
		{"zero area", aspectLayout{1920, 1080}, geo.NewSize(0, 0)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.l.Layout([]core.CanvasObject{obj}, tc.size) // must not panic
		})
	}
	// No objects at all.
	aspectLayout{1920, 1080}.Layout(nil, geo.NewSize(800, 600))
}

// plain returns a frame of one gray.
func plain(width, height int, gray byte) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for i := range img.Pix {
		img.Pix[i] = gray
	}
	return img
}

// drawn is the gray and the size of the frame that s draws. It fails the test
// when the frame is not all one gray.
func drawn(t *testing.T, s *videoSurface) (gray byte, size image.Point) {
	t.Helper()
	img, ok := s.raster.PixelImage(1, 1).(*image.RGBA)
	if !ok || len(img.Pix) == 0 {
		return 0, image.Point{}
	}
	for i, p := range img.Pix {
		if p != img.Pix[0] {
			t.Fatalf("the frame drawn is torn: %d at 0 and %d at %d", img.Pix[0], p, i)
		}
	}
	return img.Pix[0], img.Rect.Size()
}

func TestVideoSurface_ShowsEachFrame(t *testing.T) {
	s := newVideoSurface(4, 2)
	if _, size := drawn(t, s); size != (image.Point{}) {
		t.Errorf("a surface with no frame yet draws one of %v", size)
	}
	if !s.raster.Streaming() {
		t.Error("the raster makes a texture for each frame (#100)")
	}
	frame := plain(4, 2, 0)
	for gray := byte(1); gray < 9; gray++ {
		// The pipeline reuses its frame at once, so the surface has to copy it.
		copy(frame.Pix, plain(4, 2, gray).Pix)
		s.WriteFrame(frame)
		copy(frame.Pix, plain(4, 2, 0xEE).Pix)
		if got, size := drawn(t, s); got != gray || size != image.Pt(4, 2) {
			t.Fatalf("after frame %d the surface draws %d of %v", gray, got, size)
		}
	}
	s.WriteFrame(nil)
	s.WriteFrame(&image.RGBA{})
	if got, size := drawn(t, s); got != 8 || size != image.Pt(4, 2) {
		t.Errorf("after an empty frame the surface draws %d of %v, want the one before", got, size)
	}
}

// whileMainIsBusy runs f on another goroutine while this one does nothing but
// look whether f is done, and reports whether it was within a second. The test
// driver makes a call that waits for the main goroutine as soon as a test waits
// for a channel or sleeps, which a real window's busy main goroutine doesn't.
func whileMainIsBusy(f func()) bool {
	var done atomic.Bool
	go func() {
		f()
		done.Store(true)
	}()
	for start := time.Now(); time.Since(start) < time.Second; {
		if done.Load() {
			return true
		}
	}
	return false
}

// waitRecorder is an app whose driver notes the calls that wait for the main
// goroutine. The test driver makes every caller wait, so what a real window
// would do can only be told by what the driver is asked for.
type waitRecorder struct {
	bellui.App
	calls, waits int
}

func (r *waitRecorder) Driver() bellui.Driver { return waitDriver{r.App.Driver(), r} }

type waitDriver struct {
	bellui.Driver
	rec *waitRecorder
}

func (d waitDriver) DoFromGoroutine(f func(), wait bool) {
	d.rec.calls++
	if wait {
		d.rec.waits++
	}
	d.Driver.DoFromGoroutine(f, wait)
}

// Seek, Stop and Close on the main goroutine wait for the pipeline's, so a frame
// that waited for the main goroutine would hang the app.
func TestVideoSurface_WritingDoesNotWaitForTheMainGoroutine(t *testing.T) {
	app := test.NewTempApp(t)
	s := newVideoSurface(4, 2)
	rec := &waitRecorder{App: app}
	bellui.SetCurrentApp(rec)
	defer bellui.SetCurrentApp(app)
	s.WriteFrame(plain(4, 2, 1))
	if rec.calls != 1 || rec.waits != 0 {
		t.Errorf("a frame made %d calls to the main goroutine and waited for %d, want 1 and 0", rec.calls, rec.waits)
	}
}

// While an update waits for the main goroutine, the raster goes on drawing the
// frame it has. The frames written meanwhile must not land in that one's buffer,
// however many they are, and only the newest of them is shown.
func TestVideoSurface_FramesWrittenWhileTheMainGoroutineIsBusy(t *testing.T) {
	s := newVideoSurface(4, 2)
	s.WriteFrame(plain(4, 2, 1))

	buffers := map[*byte]bool{&s.shown.pix[0]: true}
	for round := byte(1); round < 4; round++ {
		s.asked = true // the update is on its way
		before, _ := drawn(t, s)
		for i := range byte(5) {
			s.WriteFrame(plain(4, 2, round*10+i))
			buffers[&s.ready.pix[0]] = true
			if got, _ := drawn(t, s); got != before {
				t.Fatalf("the frame being drawn was written to: %d, want %d", got, before)
			}
		}
		s.showReady()
		if got, _ := drawn(t, s); got != round*10+4 {
			t.Errorf("round %d shows %d, want the newest, %d", round, got, round*10+4)
		}
	}
	if len(buffers) != 3 {
		t.Errorf("%d buffers used, want 3", len(buffers))
	}
	s.showReady() // nothing new: keeps the picture
	if got, _ := drawn(t, s); got != 34 {
		t.Errorf("an update with nothing new shows %d, want 34", got)
	}
}

// A goroutine writes as fast as it can while the main one shows and reads. Run
// with -race it also checks the handover.
func TestVideoSurface_NoTornFrame(t *testing.T) {
	test.NewTempApp(t)
	s := newVideoSurface(64, 64)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := range 2000 {
			s.WriteFrame(plain(64, 64, byte(i%250+1)))
		}
	}()
	seen := map[byte]bool{}
	for running := true; running; {
		select {
		case <-done:
			running = false
		default:
		}
		bellui.DoAndWait(func() {
			gray, _ := drawn(t, s)
			seen[gray] = true
		})
	}
	if len(seen) < 3 {
		t.Errorf("only %d different frames were seen: the test checked nothing", len(seen))
	}
}

// Frames of another size than declared change the letterboxing. A device may
// declare no size at all (#431, #712), and a switch to another camera brings
// another one (#96).
func TestVideoSurface_FollowsTheSizeOfItsFrames(t *testing.T) {
	s := newVideoSurface(0, 0)
	w := test.NewTempWindow(t, s)
	w.SetPadded(false)
	w.Resize(geo.NewSize(400, 400))

	for _, tc := range []struct {
		width, height int
		want          geo.Size
	}{
		{8, 4, geo.NewSize(400, 200)},
		{4, 8, geo.NewSize(200, 400)},
		{16, 16, geo.NewSize(400, 400)},
		{2, 1, geo.NewSize(400, 200)},
	} {
		s.WriteFrame(plain(tc.width, tc.height, 7))
		test.Frame(w.Canvas())
		if gray, size := drawn(t, s); gray != 7 || size != image.Pt(tc.width, tc.height) {
			t.Errorf("a %dx%d frame is drawn as %v, gray %d", tc.width, tc.height, size, gray)
		}
		if got := s.raster.Size(); got != tc.want {
			t.Errorf("a %dx%d frame takes %v of 400x400, want %v", tc.width, tc.height, got, tc.want)
		}
	}
}

// Off screen the frames are kept and the main goroutine is left alone. Back on
// screen the newest shows, with no new frame needed: playback may have been
// paused meanwhile (#2165).
func TestVideoSurface_OffScreen(t *testing.T) {
	s := newVideoSurface(4, 4)
	holder := container.NewStack(s)
	w := test.NewTempWindow(t, holder)
	w.Resize(geo.NewSize(100, 100))
	s.WriteFrame(plain(4, 4, 1))

	for name, move := range map[string]struct{ away, back func() }{
		"hidden":        {s.Hide, s.Show},
		"parent hidden": {holder.Hide, holder.Show},
		"taken out": {
			func() { w.SetContent(widget.NewLabel("elsewhere")) },
			func() { w.SetContent(holder) },
		},
		"window hidden": {w.Hide, w.Show},
	} {
		t.Run(name, func(t *testing.T) {
			s.WriteFrame(plain(4, 4, 1))
			move.away()
			test.Frame(w.Canvas())
			written := whileMainIsBusy(func() {
				for gray := byte(2); gray < 6; gray++ {
					s.WriteFrame(plain(4, 4, gray))
				}
			})
			if !written {
				t.Fatal("a frame off screen waited for the main goroutine")
			}
			if s.asked {
				t.Error("a frame off screen asked for the main goroutine")
			}
			if got, _ := drawn(t, s); got != 1 {
				t.Errorf("a frame written off screen was shown: %d", got)
			}
			move.back()
			test.Frame(w.Canvas())
			if got, _ := drawn(t, s); got != 5 {
				t.Errorf("back on screen it draws %d, want the newest, 5", got)
			}
			s.WriteFrame(plain(4, 4, 6))
			if got, _ := drawn(t, s); got != 6 {
				t.Errorf("the next frame is not shown: %d, want 6", got)
			}
		})
	}
}

// An update that was on its way when the surface went off screen shows nothing,
// and doesn't stop the later ones.
func TestVideoSurface_GoesOffScreenBeforeAnUpdate(t *testing.T) {
	s := newVideoSurface(4, 4)
	s.asked = true
	s.WriteFrame(plain(4, 4, 1))
	s.Disappeared()
	s.showReady()
	if _, size := drawn(t, s); size != (image.Point{}) {
		t.Error("the update was shown off screen")
	}
	s.Appeared()
	if got, _ := drawn(t, s); got != 1 {
		t.Errorf("back on screen it draws %d, want 1", got)
	}
	s.WriteFrame(plain(4, 4, 2))
	if got, _ := drawn(t, s); got != 2 {
		t.Errorf("the next frame is not shown: %d, want 2", got)
	}
}
