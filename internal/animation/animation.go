package animation

import (
	"sync/atomic"
	"time"

	"github.com/belluikit/bellui/v2"
)

type anim struct {
	a           *bellui.Animation
	end         time.Time
	repeatsLeft int
	reverse     bool
	start       time.Time
	total       int64
	// stopped is set by Stop, which may run on any goroutine, and read by the
	// frame after it has let go of the runner's lock (#1815).
	stopped atomic.Bool
}

func newAnim(a *bellui.Animation) *anim {
	animate := &anim{a: a, start: time.Now(), end: time.Now().Add(a.Duration)}
	animate.total = animate.end.Sub(animate.start).Milliseconds()
	animate.repeatsLeft = a.RepeatCount
	return animate
}

func (a *anim) setStopped() {
	a.stopped.Store(true)
}

func (a *anim) isStopped() bool {
	return a.stopped.Load()
}
