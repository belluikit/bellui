package embedded_test

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/driver/embedded"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/driver/common"
	intNoos "github.com/belluikit/bellui/v2/internal/driver/embedded"
)

// The driver draws after a touch goes down, before it reads the release. A
// frame that takes longer than a long press must not turn a tap into one: on a
// slow device no button could be pressed (#2071).
func TestNoOSDriver_SlowFrame(t *testing.T) {
	const frame = common.TapSecondaryDelay + 50*time.Millisecond
	for name, tt := range map[string]struct {
		move bool          // a small move, and so another frame, before the release
		hold time.Duration // how long the finger stays down after the last frame
		want []string
	}{
		"a tap":                     {want: []string{"tap"}},
		"a tap that moves a little": {move: true, want: []string{"tap"}},
		"a hold":                    {hold: 2 * common.TapSecondaryDelay, want: []string{"hold"}},
	} {
		t.Run(name, func(t *testing.T) {
			events := make(chan embedded.Event)
			d := intNoos.NewNoOSDriver(func(image.Image) { time.Sleep(frame) }, func(f func()) { f() }, events,
				func() geo.Size { return geo.NewSquareSize(100) })
			runOn(t, d)
			p := newPad(color.NRGBA{B: 0xff, A: 0xff})
			d.CreateWindow("slow").SetContent(p)
			stopped := make(chan struct{})
			go func() {
				d.Run()
				close(stopped)
			}()
			defer func() {
				close(events)
				<-stopped
			}()

			at := geo.NewSquareOffsetPos(50)
			events <- &embedded.TouchDownEvent{Position: at}
			if tt.move {
				events <- &embedded.TouchMoveEvent{Position: at.AddXY(1, 0)}
			}
			d.DoFromGoroutine(func() {}, true) // the frame is drawn
			time.Sleep(tt.hold)
			if tt.hold > 0 {
				d.DoFromGoroutine(func() {
					assert.Equal(t, tt.want, p.log, "the long press comes while the finger is down")
				}, true)
			}
			events <- &embedded.TouchUpEvent{Position: at}
			d.DoFromGoroutine(func() { assert.Equal(t, tt.want, p.log) }, true)
		})
	}
}
