//go:build wasm || (!no_glfw && !ci && !mobile)

package glfw

import (
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/event"
)

// pressLog records what a press on it came to, in order. Main goroutine only.
type pressLog struct {
	*canvas.Rectangle
	got []string
}

var (
	_ event.LongPressable     = (*pressLog)(nil)
	_ event.SecondaryTappable = (*pressLog)(nil)
)

func (l *pressLog) Tapped(*event.PointEvent)          { l.got = append(l.got, "tap") }
func (l *pressLog) TappedSecondary(*event.PointEvent) { l.got = append(l.got, "secondary") }
func (l *pressLog) LongPressed(*event.PointEvent)     { l.got = append(l.got, "long") }

// doubleLog logs taps and double taps. It takes no long press: the hold timer
// lets waiting input in too, and would hide a tap's timer that does not.
type doubleLog struct {
	*canvas.Rectangle
	log *pressLog
}

func (l *doubleLog) Tapped(e *event.PointEvent)     { l.log.Tapped(e) }
func (l *doubleLog) DoubleTapped(*event.PointEvent) { l.log.got = append(l.log.got, "double") }
