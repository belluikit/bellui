//go:build (gl || (!darwin && !linux && !windows && !wasm)) && ((!gles && !arm && !arm64 && !android && !ios && !mobile && !wasm) || (darwin && !mobile && !ios && !wasm) || ((gles || arm || arm64) && !android && !ios && !mobile && !darwin && !wasm))

package gl

import "unsafe"

// floatsPtr is the address of points' first element, or nil when it has
// none. gl.Ptr(points) boxed the slice into an interface, which allocated
// at every vertex upload, so at every draw (#1831).
func floatsPtr(points []float32) unsafe.Pointer {
	if len(points) == 0 {
		return nil
	}
	return unsafe.Pointer(&points[0])
}
