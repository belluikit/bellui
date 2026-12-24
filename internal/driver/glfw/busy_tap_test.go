//go:build !no_glfw && !ci && !mobile && !wasm

package glfw

import (
	"image/color"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/canvas"
	"github.com/belluikit/bellui/container"
	"github.com/belluikit/bellui/event"
	"github.com/belluikit/bellui/geo"

	"github.com/belluikit/glfw"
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

// menuLog is a pressLog without the long press: a touch held on it is a
// secondary tap, decided at its release.
type menuLog struct {
	*canvas.Rectangle
	log *pressLog
}

func (l *menuLog) Tapped(e *event.PointEvent)          { l.log.Tapped(e) }
func (l *menuLog) TappedSecondary(e *event.PointEvent) { l.log.TappedSecondary(e) }

// busyDriverApp is an app of the real driver. The test binary's current app has
// the test driver, which runs what a timer posts on the timer's goroutine.
type busyDriverApp struct{ bellui.App }

func (busyDriverApp) Driver() bellui.Driver { return d }

// A press released while the app was busy is a click, or a tap, though the
// loop finds the hold timer and the release waiting together (#2077). One still
// down then is a long press. The loop is the real one; what is waiting in the
// platform's queue is the test's, handed over by the first poll.
func TestWindow_BusyAppPress(t *testing.T) {
	click := func(w *safeWindow, action glfw.Action) {
		w.mouseClicked(w.viewport, glfw.MouseButton1, action, 0)
	}
	press := map[string]struct{ down, up func(*safeWindow) }{
		"mouse": {
			down: func(w *safeWindow) { click(w, glfw.Press) },
			up:   func(w *safeWindow) { click(w, glfw.Release) },
		},
		"touch": {
			down: func(w *safeWindow) { w.touchEvent(w.viewport, 1, glfw.TouchBegin, 50, 60) },
			up:   func(w *safeWindow) { w.touchEvent(w.viewport, 1, glfw.TouchEnd, 50, 60) },
		},
	}
	for name, tt := range map[string]struct {
		input    string
		menu     bool // press a widget that takes no long press
		released bool // while the app is busy
		want     []string
	}{
		"quick click":                      {input: "mouse", released: true, want: []string{"tap"}},
		"held click":                       {input: "mouse", want: []string{"long"}},
		"quick touch":                      {input: "touch", released: true, want: []string{"tap"}},
		"held touch":                       {input: "touch", want: []string{"long", "secondary"}},
		"quick touch without a long press": {input: "touch", menu: true, released: true, want: []string{"tap"}},
		"held touch without a long press":  {input: "touch", menu: true, want: []string{"secondary"}},
	} {
		t.Run(name, func(t *testing.T) {
			old := bellui.CurrentApp()
			bellui.SetCurrentApp(busyDriverApp{old})
			t.Cleanup(func() { bellui.SetCurrentApp(old) })

			w := createWindow("Busy")
			log := &pressLog{Rectangle: canvas.NewRectangle(color.White)}
			prop := canvas.NewRectangle(color.White)
			prop.SetMinSize(geo.NewSquareSize(100))
			if tt.menu {
				w.SetContent(container.NewStack(prop, &menuLog{Rectangle: log.Rectangle, log: log}))
			} else {
				w.SetContent(container.NewStack(prop, log))
			}
			repaintWindow(w)

			in := press[tt.input]
			polled := make(chan struct{})
			runOnMain(func() {
				w.mousePos = geo.NewPos(50, 60)
				in.down(w)
				time.Sleep(400 * time.Millisecond) // busy: the hold timer goes off
				real := pollPlatform
				pollPlatform = func() {
					pollPlatform = real
					if tt.released {
						in.up(w)
					}
					real()
					close(polled)
				}
			})
			<-polled
			time.Sleep(100 * time.Millisecond) // let the timer's work run
			runOnMain(func() {
				if !tt.released {
					in.up(w)
				}
				assert.Equal(t, tt.want, log.got)
			})
		})
	}
}
