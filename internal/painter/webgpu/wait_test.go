//go:build !gl && !js

package webgpu

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/webgpu/wgpu"
)

func TestWaitFor(t *testing.T) {
	calls := 0
	assert.True(t, waitFor(func() bool { calls++; return calls == 3 }, time.Minute))
	assert.Equal(t, 3, calls, "it stops as soon as the GPU is done")

	start := time.Now()
	assert.False(t, waitFor(func() bool { return false }, 20*time.Millisecond), "a GPU that never finishes")
	assert.Less(t, time.Since(start), 5*time.Second)
}

// A wait that wgpu makes ends the app on some phones (#2271), where no test
// runs. So the painter must not ask for one.
func TestPainter_NeverAsksWgpuToWait(t *testing.T) {
	files, err := filepath.Glob("*.go")
	require.NoError(t, err)
	polls := 0
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := os.ReadFile(f)
		require.NoError(t, err)
		polls += strings.Count(string(src), ".Poll(false, nil)")
		assert.NotContains(t, string(src), ".Poll(true", "%s: use waitIdle", f)
	}
	assert.Equal(t, 2, polls, "the search found the painter's polls")
}

// A GPU that never finishes costs a capture, not the app (#2271). The buffer of
// that capture is let go while the GPU may still write to it.
func TestCapture_GPUThatNeverFinishes(t *testing.T) {
	b := newBatchPainter(t)
	want := b.frame(t, true, b.drawShapes)

	poll, limit := pollGPU, gpuWaitLimit
	pollGPU = func(*wgpu.Device) bool { return false }
	gpuWaitLimit = 5 * time.Millisecond
	img := b.dev.CaptureTexture(b.target.tex, batchDim, batchDim)
	b.ReleaseWhileHidden() // waits too
	for range 3 {          // the buffer must not be released while it is waited for
		runtime.GC()
		time.Sleep(5 * time.Millisecond) // finalizers run on a goroutine of their own
	}
	pollGPU, gpuWaitLimit = poll, limit
	assert.Nil(t, img)

	assert.Equal(t, want.Pix, b.frame(t, true, b.drawShapes).Pix, "the next frame and capture")
	runtime.GC() // releases the buffer that was left alone
	b.frame(t, true, b.drawShapes)
}

// On some machines a poll says that the GPU is idle before the callback of the
// capture has run, which a later poll does. The capture has to wait for its own
// callback.
func TestCapture_IdleBeforeItsCallback(t *testing.T) {
	b := newBatchPainter(t)
	want := b.frame(t, true, b.drawShapes)

	poll, early := pollGPU, 3
	pollGPU = func(d *wgpu.Device) bool {
		if early > 0 {
			early--
			return true
		}
		return poll(d)
	}
	defer func() { pollGPU = poll }()
	img := b.dev.CaptureTexture(b.target.tex, batchDim, batchDim)
	require.NotNil(t, img)
	assert.Equal(t, want.Pix, img.Pix)
	assert.Zero(t, early)
}
