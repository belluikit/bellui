//go:build !gl

package webgpu

import (
	"errors"
	"sync"
	"sync/atomic"
	"time"
)

// errNoGPU is what a device's start fails with where there is no adapter that
// can draw on the window, or none that gives a device.
var errNoGPU = errors.New("no usable GPU")

// noGPUDelay is how long after a failed start OnNoGPU's function waits. A phone
// can take a window away while its device starts, and give the app another.
const noGPUDelay = 2 * time.Second

// gpuWatch finds out that an app has no GPU to draw with.
type gpuWatch struct {
	tell    func() // set before the first window, and not changed after
	started atomic.Bool
	once    sync.Once
	after   func(time.Duration, func())
}

var watch = gpuWatch{after: func(d time.Duration, f func()) { time.AfterFunc(d, f) }}

// OnNoGPU sets what to call when the first GPU device of the app can't be
// started, which leaves its window blank (#2144). It is called once at most,
// on a goroutine of its own. Call OnNoGPU from an init function.
func OnNoGPU(tell func()) { watch.tell = tell }

// result is told how the start of a device ended.
func (g *gpuWatch) result(err error) {
	if err == nil {
		g.started.Store(true)
		return
	}
	if g.tell == nil || g.started.Load() || !errors.Is(err, errNoGPU) {
		return
	}
	g.once.Do(func() {
		g.after(noGPUDelay, func() {
			if !g.started.Load() {
				g.tell()
			}
		})
	})
}
