//go:build !no_glfw && !ci && !mobile && !wasm

package glfw

import (
	"image/color"
	"runtime"
	"testing"
	"time"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/gpu"
	"github.com/belluikit/bellui/v2/widget"
	"github.com/stretchr/testify/assert"
)

// ensureCanvasSizeOrSkip waits for the window's canvas to reach size, SKIPPING
// the test if it never does within the retry budget — unlike the shared
// ensureCanvasSize, which fails. A headless or degraded surface cannot configure
// the window to the requested size (e.g. a CI runner whose xvfb lacks
// DRI3 — "libEGL DRI3 error: Could not get DRI3 device" — where the WebGPU
// swapchain lands at a garbage size). These present→capture tests exercise the
// GPU round-trip, not window sizing, so an environment that can't size the
// surface is a gap to skip, matching the tests' existing no-window / no-capture
// skips — not a regression to fail on. A real sizing bug is caught by the
// dedicated resize tests on a healthy runner.
//
// Under BELLUI_REQUIRE_WEBGPU=1 (CI's GPU legs) that gap fails the test
// instead (#449): those legs are expected to size the window.
func ensureCanvasSizeOrSkip(t *testing.T, w *safeWindow, size geo.Size) {
	t.Helper()
	const maxAttempts = 100 // ~1s at 10ms, matching waitForCanvasSize
	for attempts := 0; ; attempts++ {
		if w.Canvas().Size() == size {
			return
		}
		if attempts >= maxAttempts {
			noWindowGPU(t, "canvas did not reach %v (got %v) — headless/degraded surface (e.g. no DRI3); "+
				"cannot exercise present/capture", size, w.Canvas().Size())
		}
		if attempts%20 == 0 {
			w.Resize(size) // the resize sometimes does not reach the window
		}
		pause(10 * time.Millisecond)
	}
}

// TestWindowedSurfaceCapture exercises the real-window present + Canvas().Capture()
// path under the default backend (WebGPU unless built -tags gl). Every WebGPU GPU
// test that runs in CI is offscreen texture readback — none creates a real
// surface, calls presentWindow, or goes through Canvas().Capture() on a live
// window, so the surface-configure / present / capture-fallback path has zero
// automated coverage (pre-rebrand tracker #329). This drives that path on a real window (Metal on
// macOS, Vulkan/lavapipe on Linux, D3D12 on Windows) and asserts a known solid
// color survives a present→capture round-trip within tolerance.
//
// Run it with NO ci/gl/no_glfw tags so it builds the WebGPU backend on a real
// window; it self-skips when no window/GPU surface is available so it can't break
// a box without a GUI session.
func TestWindowedSurfaceCapture(t *testing.T) {
	if onLoop(t, TestWindowedSurfaceCapture) {
		return
	}
	want := color.NRGBA{R: 0, G: 180, B: 80, A: 255}

	w := createWindow("WebGPU surface capture")
	windowOrSkip(t, w)
	defer w.Close()
	w.SetPadded(false)

	rect := canvas.NewRectangle(want)
	// The label exercises the glyph/text present path too; it is centered, so we
	// sample a quadrant point that stays on the solid rectangle, not on a glyph.
	w.SetContent(container.NewStack(rect, widget.NewLabel("webgpu surface capture")))
	inLoop(func() { w.window.Show() })
	w.Resize(geo.NewSize(200, 150))
	ensureCanvasSizeOrSkip(t, w, geo.NewSize(200, 150))

	repaintWindow(w)
	repaintWindow(w)

	img := captureOrSkip(t, w)

	// Sample the top-left quadrant: solid rectangle, away from the centered label.
	b := img.Bounds()
	sx, sy := b.Min.X+b.Dx()/4, b.Min.Y+b.Dy()/4
	r, g, bl, _ := img.At(sx, sy).RGBA()
	gr, gg, gb := int(r>>8), int(g>>8), int(bl>>8)

	const tol = 16 // WebGPU writes straight sRGB into a non-sRGB surface (pre-rebrand tracker #322), so near-exact.
	if absInt(gr-int(want.R)) > tol || absInt(gg-int(want.G)) > tol || absInt(gb-int(want.B)) > tol {
		t.Fatalf("captured pixel (%d,%d) = R%d G%d B%d, want ~R%d G%d B%d — real-surface present/capture regression (#329)",
			sx, sy, gr, gg, gb, want.R, want.G, want.B)
	}
}

// TestWindowedSurfaceCaptureResizeStorm drives a burst of resizes interleaved with
// repaints before capturing, to provoke the surface-acquire recovery path (pre-rebrand tracker #385):
// on software Vulkan (lavapipe) a resize the swapchain hasn't reconfigured for makes
// the next GetCurrentTexture return Outdated. Before pre-rebrand tracker #384/#385 that aborted; now
// BeginFrame reconfigures and re-acquires, so frames must keep landing. This asserts
// a known solid color still survives present→capture after the storm — the
// integration coverage the static TestWindowedSurfaceCapture doesn't provide, since a
// single resize never races present against reconfigure (and Metal/D3D12 reconfigure
// transparently, so there the storm is simply exercised without ever hitting Outdated).
func TestWindowedSurfaceCaptureResizeStorm(t *testing.T) {
	if onLoop(t, TestWindowedSurfaceCaptureResizeStorm) {
		return
	}
	want := color.NRGBA{R: 0, G: 180, B: 80, A: 255}

	w := createWindow("WebGPU resize storm")
	windowOrSkip(t, w)
	defer w.Close()
	w.SetPadded(false)

	rect := canvas.NewRectangle(want)
	w.SetContent(container.NewStack(rect, widget.NewLabel("webgpu resize storm")))
	inLoop(func() { w.window.Show() })

	// Alternate sizes and repaint at each: every Resize reconfigures the surface, so
	// presenting/acquiring across the burst exercises the reconfigure-and-retry path.
	sizes := []geo.Size{
		geo.NewSize(200, 150), geo.NewSize(260, 180), geo.NewSize(200, 150),
		geo.NewSize(320, 140), geo.NewSize(180, 220), geo.NewSize(200, 150),
	}
	for _, s := range sizes {
		w.Resize(s)
		ensureCanvasSizeOrSkip(t, w, s)
		repaintWindow(w)
		repaintWindow(w)
	}

	// Settle at a known size and repaint so the captured frame is deterministic.
	final := geo.NewSize(200, 150)
	w.Resize(final)
	ensureCanvasSizeOrSkip(t, w, final)
	repaintWindow(w)
	repaintWindow(w)

	img := captureOrSkip(t, w)

	// Sample the top-left quadrant: solid rectangle, away from the centered label.
	b := img.Bounds()
	sx, sy := b.Min.X+b.Dx()/4, b.Min.Y+b.Dy()/4
	r, g, bl, _ := img.At(sx, sy).RGBA()
	gr, gg, gb := int(r>>8), int(g>>8), int(bl>>8)

	const tol = 16
	if absInt(gr-int(want.R)) > tol || absInt(gg-int(want.G)) > tol || absInt(gb-int(want.B)) > tol {
		// Only software Vulkan reaches #385's Outdated reconfigure here; on
		// Metal and D3D12 this is a frame drawn wrong after the storm (#309).
		t.Fatalf("after resize storm, captured pixel (%d,%d) = R%d G%d B%d, want ~R%d G%d B%d",
			sx, sy, gr, gg, gb, want.R, want.G, want.B)
	}
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// TestWindowedSurfaceCaptureOverlays pins the pre-rebrand tracker #473 fix: Canvas().Capture()
// must include the overlay pass — a shown PopUp was previously invisible to
// programmatic screenshots (the WebGPU per-frame copy never refreshed on a
// static scene and the fallback read the overlay-less canvas FBO).
func TestWindowedSurfaceCaptureOverlays(t *testing.T) {
	if onLoop(t, TestWindowedSurfaceCaptureOverlays) {
		return
	}
	marker := color.NRGBA{R: 220, G: 30, B: 30, A: 255}

	w := createWindow("capture overlays")
	windowOrSkip(t, w)
	defer w.Close()
	w.SetPadded(false)

	w.SetContent(widget.NewLabel("content beneath the popup"))
	inLoop(func() { w.window.Show() })
	w.Resize(geo.NewSize(220, 160))
	ensureCanvasSizeOrSkip(t, w, geo.NewSize(220, 160))
	repaintWindow(w)

	// Show a popup overlay carrying a solid marker rectangle, then stop
	// producing frames: the capture itself must render the fresh frame.
	// Resolve the canvas outside runOnMain — safeWindow.Canvas() marshals to
	// the main thread itself, and nesting that inside runOnMain deadlocks.
	c := w.Canvas()
	inLoop(func() {
		rect := canvas.NewRectangle(marker)
		rect.SetMinSize(geo.NewSize(80, 50))
		pop := widget.NewPopUp(rect, c)
		pop.ShowAtPosition(geo.NewPos(40, 40))
	})

	img := captureOrSkip(t, w)

	found := false
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y && !found; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, _ := img.At(x, y).RGBA()
			if int(r>>8) > 180 && int(g>>8) < 90 && int(bl>>8) < 90 {
				found = true
				break
			}
		}
	}
	if !found {
		// Say what the capture held instead, so a rare failure (#528) shows
		// whether it was blank, stale or sized for another frame.
		scale := float32(b.Dx()) / 220
		r, g, bl, a := img.At(b.Min.X+int(80*scale), b.Min.Y+int(65*scale)).RGBA()
		t.Errorf("popup overlay marker not present in Capture() output (#473): "+
			"capture %v for canvas %v, marker centre holds %d,%d,%d,%d",
			b, w.Canvas().Size(), r>>8, g>>8, bl>>8, a>>8)
	}
}

// unbegunPainter is a WebGPU painter whose frames never begin, as for a
// window macOS reports occluded: its frame count stands still.
type unbegunPainter struct {
	gpu.Painter
}

func (p unbegunPainter) EnableCapture()      { p.Painter.(interface{ EnableCapture() }).EnableCapture() }
func (p unbegunPainter) FramesBegun() uint64 { return 7 }

// TestCapture_NilWhenNoFrameBegins pins #631: a capture whose frame never
// began returns nil, where it returned the painter's last frame or a blank
// image, which a caller could not tell from a real capture.
func TestCapture_NilWhenNoFrameBegins(t *testing.T) {
	if onLoop(t, TestCapture_NilWhenNoFrameBegins) {
		return
	}
	w := createWindow("capture unbegun")
	defer w.Close()
	w.SetContent(canvas.NewRectangle(color.NRGBA{G: 180, B: 80, A: 255}))
	inLoop(func() { w.window.Show() })
	w.Resize(geo.NewSize(100, 100))
	ensureCanvasSizeOrSkip(t, w, geo.NewSize(100, 100))
	repaintWindow(w)

	real := w.canvas.Painter()
	if _, ok := real.(interface{ EnableCapture() }); !ok {
		t.Skip("the GL painter draws regardless of the surface")
	}
	captureOrSkip(t, w) // the window can be captured at all

	inLoop(func() { w.canvas.SetPainter(unbegunPainter{real}) })
	defer inLoop(func() { w.canvas.SetPainter(real) })
	assert.Nil(t, w.Canvas().Capture(), "a capture whose frame never began")
}

// TestWindowCloseReleasesGPUDevice pins #1621: closing a window releases its
// WebGPU device on the main thread, an open frame included. Nothing released
// it on close, so Go's finalizers freed it later off the main thread. A hidden
// window paints without presenting, which on Linux leaves its frame open,
// holding a surface texture; the finalizer's release of that surface aborted
// the process inside wgpu-native (lavapipe, every nightly run). The canvas FBO
// is the device's: it goes when the device does. The collections at the end
// are what used to run the finalizers.
func TestWindowCloseReleasesGPUDevice_Shown(t *testing.T) {
	if onLoop(t, TestWindowCloseReleasesGPUDevice_Shown) {
		return
	}
	closeReleasesGPUDevice(t, true)
}

func TestWindowCloseReleasesGPUDevice_HiddenFrameOpen(t *testing.T) {
	if onLoop(t, TestWindowCloseReleasesGPUDevice_HiddenFrameOpen) {
		return
	}
	closeReleasesGPUDevice(t, false)
}

func closeReleasesGPUDevice(t *testing.T, shown bool) {
	t.Helper()
	type gpuState interface {
		FrameOpen() bool
		HasCanvasFBO() bool
	}
	state := func(w *safeWindow) (p gpuState, open, fbo bool) {
		inLoop(func() {
			if p, _ = w.canvas.Painter().(gpuState); p != nil {
				open, fbo = p.FrameOpen(), p.HasCanvasFBO()
			}
		})
		return p, open, fbo
	}
	w := createWindow("WebGPU release on close")
	windowOrSkip(t, w)
	w.SetPadded(false)
	w.SetContent(canvas.NewRectangle(color.NRGBA{R: 200, A: 255}))
	size := geo.NewSize(120, 90)
	if shown {
		inLoop(func() { w.window.Show() })
		w.Resize(size)
		ensureCanvasSizeOrSkip(t, w, size)
	} else {
		w.Resize(size)
	}
	repaintWindow(w)
	repaintWindow(w)

	p, open, fbo := state(w)
	switch {
	case p == nil:
		w.Close()
		t.Skip("not the WebGPU painter (-tags gl)")
	case !fbo:
		w.Close()
		noWindowGPU(t, "the window painted without a GPU device")
	case !shown && !open:
		w.Close()
		t.Skip("this platform begins no frame for a hidden window, so none is left open")
	}

	w.Close()
	deadline := time.Now().Add(2 * time.Second)
	for {
		inLoop(func() { open, fbo = p.FrameOpen(), p.HasCanvasFBO() })
		if !open && !fbo {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("2s after Close the painter still holds its device: frame open %v, canvas FBO %v", open, fbo)
		}
		pause(20 * time.Millisecond)
	}
	for range 3 {
		runtime.GC()
		pause(50 * time.Millisecond)
	}
}
