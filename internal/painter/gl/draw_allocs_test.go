//go:build (gl || (!darwin && !linux && !windows && !wasm)) && !android && !ios && !mobile && !wasm && !no_glfw

package gl

import (
	"image/color"
	"testing"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/geo"
)

// The coordinates of a line, rectangle or quad, the full-screen quad of a
// blur pass, and the rectangle a clip is stamped with are no longer made
// anew at every draw (#1831). Measured on a real GL context, so the calls
// reach the driver as they do in an app.
func TestDrawPathsDoNotAllocatePerDraw(t *testing.T) {
	o := newOffscreenPainter(t)
	frame := offscreenCanvas{}.Size()
	rect := canvas.NewRectangle(color.White)
	rect.Resize(geo.NewSize(40, 20))

	for name, draw := range map[string]func(){
		"line coords": func() {
			o.lineCoords(geo.NewPos(5, 5), geo.NewPos(0, 0), geo.NewPos(30, 10), 2, 0.5, frame)
		},
		"rect coords": func() {
			o.rectCoords(geo.NewSize(40, 20), geo.NewPos(5, 5), frame, canvas.ImageFillStretch, 0, 0)
		},
		"vector rect coords": func() { o.vecRectCoords(geo.NewPos(5, 5), rect, frame, 0) },
		"transformed quad":   func() { o.transformedAABBQuad(geo.NewPos(5, 5), geo.NewSize(40, 20), frame) },
		"transformed rect": func() {
			o.transformedRectCoords(geo.NewSize(40, 20), geo.NewPos(5, 5), frame, canvas.ImageFillStretch, 0, 0)
		},
		"stencil clip stamp": func() { o.drawStencilRect(geo.NewPos(5, 5), geo.NewSize(40, 20), 6, geo.Identity()) },
		"blur pass":          func() { o.blurPass(o.blurHProgram, o.fbo, 64, 64, 0, 1) },
	} {
		var allocs float64
		onMain(func() {
			draw() // the reused buffers grow once
			allocs = testing.AllocsPerRun(50, draw)
		})
		if allocs != 0 {
			t.Errorf("%s: %v allocations per draw, want 0", name, allocs)
		}
	}
}
