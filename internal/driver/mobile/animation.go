//go:build !wasm

package mobile

import "github.com/belluikit/bellui/v2"

func (d *driver) StartAnimation(a *bellui.Animation) {
	d.animation.Start(a)
	// An idle loop ticks only every idleTick; wake it so the animation's
	// first frame is not late when it starts from another goroutine (#1713).
	d.wakeLoop()
}

func (d *driver) StopAnimation(a *bellui.Animation) {
	d.animation.Stop(a)
}
