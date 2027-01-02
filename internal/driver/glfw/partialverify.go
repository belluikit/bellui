package glfw

import (
	"fmt"
	"hash/fnv"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/belluikit/bellui/v2/internal/shapes"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/build"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/gpu"
)

// partialVerifier checks partial repaint against a full repaint on the real GPU
// path, which the software-painter golden suite cannot reach (#496). It is
// enabled by BELLUI_PARTIAL_VERIFY=N where partial repaint is on
// (build.PartialRepaint), and is otherwise inert.
//
// Every N painted frames it reads back the kept canvas as partial repaint left
// it, which draws nothing, then makes a full repaint (Canvas.MarkFullRepaint),
// reads the kept canvas again, and compares the two. A capture of the window
// would not do for the first: it paints a frame, whose own region can put right
// what the frame before it missed (#648). Both reads run in one main-thread
// call, so only another goroutine can change the scene between them: any other
// pixel that differs is one partial repaint got wrong. A check also corrects
// what it found, so a wrong pixel is reported by the first check after the frame
// that left it.
//
// Overlays and menus are not in the kept canvas. They are drawn whole every
// frame, and a fault in that is not seen here.
//
// A check whose two captures differ counts as unstable, not as a mismatch,
// when the scene changed during it: a streaming raster's pixels changed, as a
// video decoder writes them from its own goroutine (#613), or a second full
// repaint differs from the first.
//
// It logs each mismatch with the differing pixel count and their bounding box,
// and, when BELLUI_PARTIAL_VERIFY_DIR names a directory, saves the first few as
// PNGs (partial, full and a diff mask). It prints a summary every summaryEvery
// checks, as a page in a browser has no end, and one at the driver's shutdown.
type partialVerifier struct {
	enabled bool
	every   int
	dir     string

	busy                     bool
	frames, checks, failures int
	differing                int // pixels, over all checks
	// unstable counts checks during which the scene changed, so they prove
	// nothing: newFrames of them had a streaming raster's pixels change.
	unstable, newFrames int
}

// summaryEvery is how many checks go by between two summaries.
const summaryEvery = 100

// maxSavedMismatches bounds the PNGs a run writes.
const maxSavedMismatches = 5

var verifier = newPartialVerifier()

func newPartialVerifier() *partialVerifier {
	v := os.Getenv("BELLUI_PARTIAL_VERIFY")
	if v == "" {
		return &partialVerifier{}
	}
	if !build.PartialRepaint {
		bellui.LogError("BELLUI_PARTIAL_VERIFY: ignored, partial repaint is off (nopartialrepaint, or BELLUI_PARTIAL_REPAINT=0)", nil)
		return &partialVerifier{}
	}
	every, err := strconv.Atoi(v)
	if err != nil || every <= 0 {
		every = 1
	}
	dir := os.Getenv("BELLUI_PARTIAL_VERIFY_DIR")
	bellui.LogError(fmt.Sprintf("BELLUI_PARTIAL_VERIFY: comparing partial repaint with a full repaint every %d frames", every), nil)
	return &partialVerifier{enabled: true, every: every, dir: dir}
}

// afterFrame runs after w presented a frame.
func (v *partialVerifier) afterFrame(w *window) {
	if !v.enabled || v.busy || !w.visible {
		return
	}
	v.frames++
	if v.frames%v.every != 0 {
		return
	}
	v.busy = true // a full repaint calls this again
	defer func() { v.busy = false }()

	streams := streamHashes(w.canvas, nil)
	partial := keptCanvas(w)
	full := fullRepaint(w)
	if partial == nil || full == nil || partial.Bounds().Empty() {
		return
	}
	v.checks++
	if v.checks%summaryEvery == 0 {
		defer v.Flush()
	}
	n, box, maxDelta := diffImages(partial, full)
	if n == 0 {
		return
	}
	if !slices.Equal(streams, streamHashes(w.canvas, streams[:0:0])) {
		v.unstable++
		v.newFrames++
		return
	}
	// Something drawing from another goroutine (a video, a streaming raster)
	// can change the scene between the captures. A second full repaint tells
	// that apart from a partial repaint error: it should match the first.
	again := fullRepaint(w)
	if again == nil {
		v.unstable++
		return
	}
	if m, _, _ := diffImages(full, again); m != 0 {
		v.unstable++
		return
	}
	v.failures++
	v.differing += n
	msg := fmt.Sprintf("BELLUI_PARTIAL_VERIFY: frame %d: %d pixels differ from a full repaint, within %v, max channel delta %d",
		v.frames, n, box, maxDelta)
	if v.dir != "" && v.failures <= maxSavedMismatches {
		if err := saveMismatch(v.dir, v.frames, partial, full); err != nil {
			msg += fmt.Sprintf(" (saving failed: %v)", err)
		} else {
			msg += fmt.Sprintf(" (saved in %s)", v.dir)
		}
	}
	bellui.LogError(msg, nil)
}

// keptCanvas reads back w's kept canvas as its last frame left it.
func keptCanvas(w *window) (img image.Image) {
	if r, ok := w.canvas.Painter().(gpu.CanvasFBOReader); ok {
		w.RunWithContext(func() { img = r.ReadCanvasFBO() })
	}
	return img
}

// fullRepaint repaints w in full and reads back its kept canvas. It is nil if
// the frame could not begin.
func fullRepaint(w *window) image.Image {
	w.canvas.MarkFullRepaint()
	// Reading the kept canvas gave the GL context back, and without one the
	// repaint would draw nothing and the check compare a picture with itself.
	w.RunWithContext(func() { w.driver.repaintWindow(w) })
	if !w.paintRetryAt.IsZero() {
		return nil
	}
	return keptCanvas(w)
}

// streamHashes appends to buf a hash of the pixels each streaming raster shown
// on c draws, RGBA or Y'CbCr. A video decoder writes them from its own goroutine, often more
// than once during a check, which repaints twice in full: swapping between
// two buffers can leave the same one in place with a new frame in it (#613).
func streamHashes(c *glCanvas, buf []uint64) []uint64 {
	h := fnv.New64a()
	for _, tree := range c.ObjectTrees() {
		driver.WalkVisibleObjectTree(tree, func(o core.CanvasObject, _, _ geo.Position, _ geo.Size) bool {
			if r, ok := o.(*canvas.Raster); ok && r.Streaming() {
				stream := shapes.StreamOf(r)
				h.Reset()
				h.Write(stream.Pix)
				if yuv := stream.YCbCr; yuv != nil {
					h.Write(yuv.Y)
					h.Write(yuv.Cb)
					h.Write(yuv.Cr)
				}
				buf = append(buf, h.Sum64())
			}
			return false
		}, nil)
	}
	return buf
}

// Flush prints the run's summary. Safe to call when disabled.
func (v *partialVerifier) Flush() {
	if v == nil || !v.enabled {
		return
	}
	bellui.LogError(fmt.Sprintf("BELLUI_PARTIAL_VERIFY: summary: frames=%d checks=%d mismatches=%d unstable=%d (stream changed %d) differing_pixels=%d",
		v.frames, v.checks, v.failures, v.unstable, v.newFrames, v.differing), nil)
}

// diffImages counts the pixels that differ between a and b, which must have the
// same bounds, and returns their bounding box and the largest channel delta.
// Differently sized images differ everywhere.
func diffImages(a, b image.Image) (n int, box image.Rectangle, maxDelta uint8) {
	if a.Bounds() != b.Bounds() {
		return a.Bounds().Dx() * a.Bounds().Dy(), a.Bounds(), 255
	}
	ra, rb := toRGBA(a), toRGBA(b)
	r := ra.Bounds()
	for y := r.Min.Y; y < r.Max.Y; y++ {
		pa := ra.Pix[ra.PixOffset(r.Min.X, y):ra.PixOffset(r.Max.X, y)]
		pb := rb.Pix[rb.PixOffset(r.Min.X, y):rb.PixOffset(r.Max.X, y)]
		for i := 0; i < len(pa); i += 4 {
			d := maxChannelDelta(pa[i:i+4], pb[i:i+4])
			if d == 0 {
				continue
			}
			n++
			maxDelta = max(maxDelta, d)
			p := image.Pt(r.Min.X+i/4, y)
			box = box.Union(image.Rectangle{Min: p, Max: p.Add(image.Pt(1, 1))})
		}
	}
	return n, box, maxDelta
}

func maxChannelDelta(a, b []uint8) uint8 {
	var m uint8
	for i := range a {
		d := a[i] - b[i]
		if b[i] > a[i] {
			d = b[i] - a[i]
		}
		m = max(m, d)
	}
	return m
}

func toRGBA(img image.Image) *image.RGBA {
	if r, ok := img.(*image.RGBA); ok {
		return r
	}
	r := image.NewRGBA(img.Bounds())
	draw.Draw(r, r.Bounds(), img, img.Bounds().Min, draw.Src)
	return r
}

// saveMismatch writes the partial and full captures and a mask of where they
// differ (white) into dir.
func saveMismatch(dir string, frame int, partial, full image.Image) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	pa, fu := toRGBA(partial), toRGBA(full)
	mask := image.NewGray(pa.Bounds())
	for y := pa.Rect.Min.Y; y < pa.Rect.Max.Y; y++ {
		for x := pa.Rect.Min.X; x < pa.Rect.Max.X; x++ {
			i := pa.PixOffset(x, y)
			if maxChannelDelta(pa.Pix[i:i+4], fu.Pix[i:i+4]) != 0 {
				mask.SetGray(x, y, color.Gray{Y: 255})
			}
		}
	}
	for name, img := range map[string]image.Image{"partial": pa, "full": fu, "diff": mask} {
		f, err := os.Create(filepath.Join(dir, fmt.Sprintf("frame%06d-%s.png", frame, name)))
		if err != nil {
			return err
		}
		err = png.Encode(f, img)
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return err
		}
	}
	return nil
}
