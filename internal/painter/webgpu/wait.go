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

// waitIdle waits until the GPU has finished everything submitted to it, and
// until the callbacks of that work have run. It reports false when the GPU
// didn't finish.
//
// It polls, and never asks wgpu to wait. On a Pixel 10 (PowerVR) that wait
// soon fails with a timeout it didn't wait for, and wgpu-native turns the error
// into a panic that ends the app (#2271).
func (d *Device) waitIdle() bool {
	return waitFor(func() bool { return pollGPU(d.device) }, gpuWaitLimit)
}
