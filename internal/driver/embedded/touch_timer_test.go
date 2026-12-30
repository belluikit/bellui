package embedded_test

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/driver/embedded"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/driver/common"
	intNoos "github.com/belluikit/bellui/v2/internal/driver/embedded"
)

// A long press, and a tap that waited for a second one, come from a timer.
// They must run on the loop of the driver that has the touch. They ran on the
// current app's driver, here the test one, whose goroutine raced with the loop
// (#2214).
func TestNoOSDriver_TouchTimersRunOnItsLoop(t *testing.T) {
	for name, tt := range map[string]struct {
		hold, wait time.Duration // the finger stays down, and then the test waits
		want       string
	}{
		"a long press":  {hold: common.TapSecondaryDelay + 200*time.Millisecond, want: "hold"},
		"a delayed tap": {wait: common.TapDoubleDelay + 200*time.Millisecond, want: "tap"},
	} {
		t.Run(name, func(t *testing.T) {
			events := make(chan embedded.Event)
			d := intNoos.NewNoOSDriver(func(image.Image) {}, func(f func()) { f() }, events,
				func() geo.Size { return geo.NewSquareSize(100) })
			p := &doublePad{pad{fill: color.NRGBA{B: 0xff, A: 0xff}}}
			p.ExtendBaseWidget(p)
			var onLoop []bool
			p.onTap = func() { onLoop = append(onLoop, bellui.IsMainGoroutine()) }
			p.onHold = p.onTap
			d.CreateWindow("timers").SetContent(p)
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
			time.Sleep(tt.hold)
			var log []string
			if tt.hold > 0 {
				d.DoFromGoroutine(func() { log = append(log, p.log...) }, true)
				assert.Equal(t, []string{tt.want}, log, "it comes while the finger is down")
			}
			events <- &embedded.TouchUpEvent{Position: at}
			time.Sleep(tt.wait)
			d.DoFromGoroutine(func() {
				assert.Equal(t, []string{tt.want}, p.log)
				assert.Equal(t, []bool{true}, onLoop, "the loop's goroutine ran it")
			}, true)
		})
	}
}
