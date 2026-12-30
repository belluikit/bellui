//go:build !gl && !js

package webgpu

import (
	"time"

	"github.com/belluikit/webgpu/wgpu"
)

// gpuWaitStep is the time between two looks at the GPU.
const gpuWaitStep = 100 * time.Microsecond

// Variables so that a test can have a GPU that never finishes.
var (
	// gpuWaitLimit is how long the painter waits for the GPU. A frame takes
	// milliseconds, so one that is not done by then never will be.
	gpuWaitLimit = 5 * time.Second
	// pollGPU runs the callbacks of finished work, and reports whether the GPU
	// has none left.
	pollGPU = func(d *wgpu.Device) (idle bool) { return d.Poll(false, nil) }
)

// waitFor calls done until it reports true, and reports whether it did so
// within limit.
func waitFor(done func() bool, limit time.Duration) bool {
	for start := time.Now(); !done(); time.Sleep(gpuWaitStep) {
		if time.Since(start) > limit {
			return false
		}
	}
	return true
}

// waitUntil polls until done reports true, such as when a callback of the GPU's
// work has run. It reports false when that took too long.
//
// It never asks wgpu to wait. On a Pixel 10 (PowerVR) that wait soon fails with
// a timeout it didn't wait for, and wgpu-native turns the error into a panic
// that ends the app (#2271).
func (d *Device) waitUntil(done func() bool) bool {
	return waitFor(func() bool {
		pollGPU(d.device)
		return done()
	}, gpuWaitLimit)
}

// waitIdle waits until the GPU has finished everything submitted to it. The
// callbacks of that work may still have to run: use waitUntil for those.
func (d *Device) waitIdle() bool {
	idle := waitFor(func() bool { return pollGPU(d.device) }, gpuWaitLimit)
	// The GPU may have finished after that poll had looked at its work and
	// before it looked for more. This one runs the callbacks and frees what the
	// work used.
	pollGPU(d.device)
	return idle
}
