package animation

import (
	"testing"
	"time"

	"github.com/belluikit/bellui"
)

func BenchmarkRunnerAllocs(b *testing.B) {
	r := Runner{}
	var fl float32
	// setup some animations
	for i := 0; i < 10; i++ {
		r.pendingAnimations = append(r.pendingAnimations, newAnim(
			bellui.NewAnimation(1000*time.Second, func(f float32) {
				fl = f
			}),
		))
	}
	for n := 0; n < b.N; n++ {
		r.runOneFrame()
	}

	b.ReportAllocs()
	fl = fl + 1 // dummy use of variable
}

// TestRunnerActive checks Active, which keeps the desktop loop ticking every
// frame while an animation runs (#470): true from Start until the last
// animation finishes.
func TestRunnerActive(t *testing.T) {
	r := Runner{}
	if r.Active() {
		t.Fatal("a new runner is active")
	}
	r.Start(bellui.NewAnimation(time.Millisecond, func(float32) {}))
	if !r.Active() {
		t.Fatal("a runner with a started animation is not active")
	}
	time.Sleep(2 * time.Millisecond)
	r.TickAnimations() // ends the animation
	if r.Active() {
		t.Fatal("a runner whose animations finished is still active")
	}
}

// TestRunnerStartAfterLastFrame checks that the frame which ends the last
// animation leaves the runner stopped in the same step, so an animation
// started right after it is active and ticks on the next frame. Marking it
// stopped later, under a second lock, let a Start in between queue its
// animation as pending on a runner about to be marked stopped: Active then
// said idle, and a driver that ticks only while active never ticked it
// (#1713).
func TestRunnerStartAfterLastFrame(t *testing.T) {
	r := Runner{}
	r.Start(bellui.NewAnimation(time.Millisecond, func(float32) {}))
	time.Sleep(2 * time.Millisecond)
	if done := r.runOneFrame(); !done {
		t.Fatal("the frame after the only animation ended is not done")
	}
	if r.Active() {
		t.Fatal("the frame that ended the last animation left the runner active")
	}
	ticked := false
	r.Start(bellui.NewAnimation(time.Second, func(float32) { ticked = true }))
	if !r.Active() {
		t.Fatal("an animation started after the last frame is not active")
	}
	r.TickAnimations()
	if !ticked {
		t.Fatal("an animation started after the last frame did not tick on the next frame")
	}
}
