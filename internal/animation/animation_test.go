//go:build !ci || !darwin

package animation

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
)

func tick(run *Runner) {
	time.Sleep(time.Millisecond * 5) // wait long enough that we are not at 0 time
	run.TickAnimations()
}

func TestGLDriver_StartAnimation(t *testing.T) {
	done := make(chan float32)
	run := &Runner{}
	a := &bellui.Animation{
		Duration: time.Millisecond * 100,
		Tick: func(d float32) {
			done <- d
		},
	}

	run.Start(a)
	go tick(run) // simulate a graphics draw loop
	select {
	case d := <-done:
		assert.Greater(t, d, float32(0))
	case <-time.After(100 * time.Millisecond):
		t.Error("animation was not ticked")
	}
}

func TestGLDriver_StopAnimation(t *testing.T) {
	done := make(chan float32, 1)
	run := &Runner{}
	a := &bellui.Animation{
		Duration: time.Second * 10,
		Tick: func(d float32) {
			done <- d
		},
	}

	run.Start(a)
	frameDone := make(chan struct{})
	go func() { // simulate a graphics draw loop
		tick(run)
		close(frameDone)
	}()
	select {
	case d := <-done:
		assert.Greater(t, d, float32(0))
	case <-time.After(time.Second):
		t.Error("animation was not ticked")
	}
	// Stop between frames. Tick runs mid-frame, and an animation stopped
	// before its frame ends stays listed until the next frame (see
	// TestGLDriver_StopAnimationImmediatelyAndInsideTick), which made this
	// assertion flaky.
	<-frameDone
	run.Stop(a)
	run.animationMutex.RLock()
	assert.Zero(t, len(run.animations))
	run.animationMutex.RUnlock()
}

// Each part has a runner of its own. The middle part used to start its
// animations and then replace the runner before any frame, so it tested
// nothing (#1815).
func TestGLDriver_StopAnimationImmediatelyAndInsideTick(t *testing.T) {
	t.Run("stopped right after start", func(t *testing.T) {
		run := &Runner{}
		ticks := 0
		a := &bellui.Animation{Duration: time.Second, Tick: func(float32) { ticks++ }}
		run.Start(a) // the first goes straight to the animation list
		run.Stop(a)
		tick(run)

		assert.Zero(t, ticks)
		assertNoAnimations(t, run)
	})

	t.Run("stopped inside its tick", func(t *testing.T) {
		run := &Runner{}
		ticks := make(map[*bellui.Animation]int)
		for i := 0; i < 10; i++ {
			var b *bellui.Animation
			b = &bellui.Animation{
				Duration: time.Second,
				Tick: func(float32) {
					ticks[b]++
					run.Stop(b)
				},
			}
			run.Start(b)
		}
		// The first frame ticks the first animation and lists the other nine;
		// the second ticks them. One stopped inside its tick is still listed
		// for the frame after, which drops it without a tick.
		for i := 0; i < 4; i++ {
			tick(run)
		}

		assert.Len(t, ticks, 10)
		for b, n := range ticks {
			assert.Equal(t, 1, n, "animation %p ticked %d times", b, n)
		}
		assertNoAnimations(t, run)
	})

	t.Run("stopped while pending", func(t *testing.T) {
		run := &Runner{}
		first := &bellui.Animation{Duration: time.Second, Tick: func(float32) {}}
		run.Start(first)
		ticks := 0
		c := &bellui.Animation{Duration: time.Second, Tick: func(float32) { ticks++ }}
		run.Start(c) // the runner has started, so this one waits for the next frame
		run.animationMutex.RLock()
		assert.Len(t, run.pendingAnimations, 1)
		run.animationMutex.RUnlock()

		run.Stop(c)
		tick(run)
		tick(run)
		assert.Zero(t, ticks)

		run.Stop(first)
		tick(run)
		assertNoAnimations(t, run)
	})
}

func assertNoAnimations(t *testing.T, run *Runner) {
	t.Helper()
	run.animationMutex.RLock()
	defer run.animationMutex.RUnlock()
	assert.Empty(t, run.animations)
	assert.Empty(t, run.pendingAnimations)
	assert.False(t, run.runnerStarted)
}
