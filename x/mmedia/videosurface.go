package mmedia

import (
	"image"
	"sync"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/widget"
)

// videoSurface shows decoded frames at the video's aspect ratio, through a
// streaming canvas.Raster: each frame goes into the texture of the last one
// instead of a new texture, which is what a canvas.Image would get.
//
// The pipeline's goroutine writes frames and the main goroutine shows them, and
// neither waits for the other. A Seek, Stop or Close on the main goroutine waits for
// the pipeline's, so a frame that waited for the main goroutine would hang the
// app. WriteFrame copies the frame into a buffer, leaves it in ready and asks
// for one call of showReady, which takes whatever is ready by then. A frame
// that comes before the last one was taken replaces it.
//
// There are at most three buffers: the one the raster draws, the one in ready
// and the one being written. The raster keeps the pixels it was given and reads
// them when it is painted, so its buffer is only used again once the raster has
// the next.
//
// It is a widget so that it is told when it goes off screen, wherever a player
// puts it (#2165). The sound and the time go on then, and the frames are kept
// but not shown: the main goroutine has nothing to do for them. Back on screen
// it shows the newest at once, also when playback was paused meanwhile.
type videoSurface struct {
	widget.BaseWidget

	raster *canvas.Raster
	box    *bellui.Container // the raster, letterboxed
	shown  *videoFrame       // what the raster draws; the main goroutine's

	mu        sync.Mutex
	ready     *videoFrame   // the newest frame that is not shown yet
	free      []*videoFrame // buffers to write to
	asked     bool          // showReady is on its way to the main goroutine
	offScreen bool
}

// videoFrame is one picture, in tightly packed RGBA.
type videoFrame struct {
	pix           []byte
	width, height int
}

var (
	_ core.Appearer    = (*videoSurface)(nil)
	_ core.Disappearer = (*videoSurface)(nil)
)

// newVideoSurface returns a surface for a video of the given size. A source may
// declare none (0x0), and its frames may come in another: the first frame of a
// new size changes the letterboxing (#431).
func newVideoSurface(width, height int) *videoSurface {
	s := &videoSurface{raster: canvas.NewRaster(nil)}
	s.raster.SetStreaming(true)
	s.box = container.New(aspectLayout{width: width, height: height}, s.raster)
	s.ExtendBaseWidget(s)
	return s
}

// WriteFrame copies frame and has it shown. It is for the pipeline's goroutine,
// which calls it for one frame at a time and reuses frame afterwards.
func (s *videoSurface) WriteFrame(frame *image.RGBA) {
	if frame == nil || frame.Rect.Empty() {
		return
	}
	f := s.buffer(frame.Rect.Dx(), frame.Rect.Dy())
	copy(f.pix, frame.Pix)

	s.mu.Lock()
	if s.ready != nil {
		s.free = append(s.free, s.ready)
	}
	s.ready = f
	ask := !s.asked && !s.offScreen
	s.asked = s.asked || ask
	s.mu.Unlock()
	if ask {
		bellui.Do(s.showReady)
	}
}

// buffer returns a free frame of the size, or a new one.
func (s *videoSurface) buffer(width, height int) *videoFrame {
	s.mu.Lock()
	var f *videoFrame
	if n := len(s.free); n > 0 {
		f, s.free = s.free[n-1], s.free[:n-1]
	}
	s.mu.Unlock()

	size := width * height * 4
	if f == nil || cap(f.pix) < size {
		f = &videoFrame{pix: make([]byte, size)}
	}
	f.pix, f.width, f.height = f.pix[:size], width, height
	return f
}

// showReady gives the raster the newest frame, if there is one it doesn't have.
func (s *videoSurface) showReady() {
	s.mu.Lock()
	s.asked = false
	f := s.ready
	if f == nil || s.offScreen {
		s.mu.Unlock()
		return
	}
	s.ready = nil
	s.mu.Unlock()

	s.raster.SetPixels(f.pix, f.width, f.height)
	s.box.SetLayout(aspectLayout{width: f.width, height: f.height}) // does nothing for the same size

	// Only now has the raster let go of the one before.
	if s.shown != nil {
		s.mu.Lock()
		s.free = append(s.free, s.shown)
		s.mu.Unlock()
	}
	s.shown = f
}

// Appeared is called when the surface comes on screen. See [core.Appearer].
func (s *videoSurface) Appeared() {
	s.setOffScreen(false)
	s.showReady()
}

// Disappeared is called when nobody can see the surface any more.
func (s *videoSurface) Disappeared() { s.setOffScreen(true) }

func (s *videoSurface) setOffScreen(off bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.offScreen = off
}

// CreateRenderer returns the renderer of the surface.
func (s *videoSurface) CreateRenderer() core.WidgetRenderer {
	return widget.NewSimpleRenderer(s.box)
}

// aspectLayout centres a single object at the largest size that fits the
// available space while preserving the video's aspect ratio.
//
// canvas.Raster is always drawn stretched over its size, so the letterboxing
// has to happen here, by sizing the raster to the contained rectangle rather
// than to the whole area.
type aspectLayout struct {
	width, height int
}

func (a aspectLayout) Layout(objects []core.CanvasObject, size geo.Size) {
	if len(objects) == 0 {
		return
	}
	obj := objects[0]
	if a.width <= 0 || a.height <= 0 || size.Width <= 0 || size.Height <= 0 {
		obj.Resize(size)
		obj.Move(geo.NewPos(0, 0))
		return
	}

	aspect := float32(a.width) / float32(a.height)
	w, h := size.Width, size.Height
	if w/h > aspect {
		// Area is wider than the video: pillarbox.
		w = h * aspect
	} else {
		// Area is taller than the video: letterbox.
		h = w / aspect
	}
	obj.Resize(geo.NewSize(w, h))
	obj.Move(geo.NewPos((size.Width-w)/2, (size.Height-h)/2))
}

// minVideoSize keeps the surface from collapsing inside a flexible container. A
// video scales to whatever space it is given.
const minVideoSize = 16

func (a aspectLayout) MinSize([]core.CanvasObject) geo.Size {
	return geo.NewSize(minVideoSize, minVideoSize)
}

func (a aspectLayout) HeightForWidth([]core.CanvasObject, float32) float32 { return minVideoSize }
