//go:build !no_glfw && !ci && !mobile && !wasm

package glfw

import (
	"image/color"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/driver/common"
	"github.com/belluikit/bellui/v2/internal/scale"

	"github.com/belluikit/glfw"
)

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
	if onLoop(t, TestWindow_BusyAppPress) {
		return
	}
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
		runOnLoop(t, name, func(t *testing.T) {
			old := bellui.CurrentApp()
			bellui.SetCurrentApp(busyDriverApp{old})
			afterTest(t, func() { bellui.SetCurrentApp(old) })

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
			inLoop(func() {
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
			_, asked := arrives(polled, 5*time.Second)
			require.True(t, asked, "the loop did not poll")
			pause(100 * time.Millisecond) // let the timer's work run
			inLoop(func() {
				if !tt.released {
					in.up(w)
				}
				assert.Equal(t, tt.want, log.got)
			})
		})
	}
}

// Two clicks are a double click or not by when the platform saw them, however
// late a busy app gets to them. Without its times, two handled one right after
// the other are one: the first must not need anything to run in between before
// the second can find it (#2081).
func TestWindow_BusyAppDoubleClick(t *testing.T) {
	if onLoop(t, TestWindow_BusyAppDoubleClick) {
		return
	}
	for name, tt := range map[string]struct {
		apart time.Duration // by the platform's clock
		timed bool          // it gives one
		busy  bool          // for longer than the delay, between the two
		want  []string
	}{
		"back to back, no times": {want: []string{"double"}},
		"quick, both waiting":    {timed: true, apart: d.DoubleTapDelay() - time.Millisecond, want: []string{"double"}},
		"slow, both waiting":     {timed: true, apart: d.DoubleTapDelay(), want: []string{"tap", "tap"}},
		"quick, busy between":    {timed: true, apart: d.DoubleTapDelay() - time.Millisecond, busy: true, want: []string{"double"}},
		"slow, busy between":     {timed: true, apart: d.DoubleTapDelay(), busy: true, want: []string{"tap", "tap"}},
	} {
		runOnLoop(t, name, func(t *testing.T) {
			w := createWindow("Busy")
			log := &pressLog{Rectangle: canvas.NewRectangle(color.White)}
			prop := canvas.NewRectangle(color.White)
			prop.SetMinSize(geo.NewSquareSize(100))
			w.SetContent(container.NewStack(prop, &doubleLog{Rectangle: log.Rectangle, log: log}))
			repaintWindow(w)

			first := time.Now()
			click := func(at time.Time) {
				if tt.timed {
					w.clickAt = at
				}
				w.window.mouseClicked(w.viewport, glfw.MouseButton1, glfw.Press, 0)
				w.window.mouseClicked(w.viewport, glfw.MouseButton1, glfw.Release, 0)
				w.clickAt = time.Time{}
			}
			inLoop(func() {
				w.mousePos = geo.NewPos(50, 60)
				click(first)
				if !tt.busy {
					click(first.Add(tt.apart))
					return
				}
				time.Sleep(d.DoubleTapDelay() + 100*time.Millisecond) // the first click's timer goes off
				real := pollPlatform
				pollPlatform = func() {
					pollPlatform = real
					click(first.Add(tt.apart))
					real()
				}
			})
			pause(d.DoubleTapDelay() + 200*time.Millisecond) // a second click waits for a third
			inLoop(func() { assert.Equal(t, tt.want, log.got) })
		})
	}
}

// Quick clicks on two widgets that take double clicks are a click on each. The
// second used to be lost.
func TestWindow_QuickClicksOnTwoWidgets(t *testing.T) {
	if onLoop(t, TestWindow_QuickClicksOnTwoWidgets) {
		return
	}
	w := createWindow("Two")
	log := func() *pressLog {
		r := canvas.NewRectangle(color.White)
		r.SetMinSize(geo.NewSquareSize(100))
		return &pressLog{Rectangle: r}
	}
	left, right := log(), log()
	w.SetContent(container.NewGridWithColumns(2, &doubleLog{left.Rectangle, left}, &doubleLog{right.Rectangle, right}))
	repaintWindow(w)

	inLoop(func() {
		for _, x := range []float32{50, 160} {
			w.mousePos = geo.NewPos(x, 50)
			w.window.mouseClicked(w.viewport, glfw.MouseButton1, glfw.Press, 0)
			w.window.mouseClicked(w.viewport, glfw.MouseButton1, glfw.Release, 0)
		}
	})
	pause(d.DoubleTapDelay() + 200*time.Millisecond)
	inLoop(func() {
		assert.Equal(t, []string{"tap"}, left.got, "left")
		assert.Equal(t, []string{"tap"}, right.got, "right")
	})
}

// reportAs makes f's click or touch one the platform saw at a time and place of
// its own, as glfw reports them while its callback runs.
func reportAs(at time.Duration, x, y float64, f func()) {
	oldTime, oldPos, oldRefresh := platformEventTime, clickPos, refreshCursorOnClick
	defer func() { platformEventTime, clickPos, refreshCursorOnClick = oldTime, oldPos, oldRefresh }()
	platformEventTime = func() (time.Duration, bool) { return at, true }
	clickPos = func(*glfw.Window) (float64, float64) { return x, y }
	refreshCursorOnClick = true
	f()
}

// A click lands where it was made, though the app handles it after the pointer
// went elsewhere (#2112), and two are a double click by the platform's times
// (#2081). The next click without a time does not get the last one's.
func TestWindow_LateClickKeepsItsPlaceAndTime(t *testing.T) {
	if onLoop(t, TestWindow_LateClickKeepsItsPlaceAndTime) {
		return
	}
	w := createWindow("Late")
	log := func() *pressLog {
		r := canvas.NewRectangle(color.White)
		r.SetMinSize(geo.NewSquareSize(100))
		return &pressLog{Rectangle: r}
	}
	left, right := log(), log()
	w.SetContent(container.NewGridWithColumns(2, &doubleLog{left.Rectangle, left}, &doubleLog{right.Rectangle, right}))
	repaintWindow(w)

	click := func(at time.Duration) {
		x := float64(scale.ToScreenCoordinate(w.canvas, 50))
		for _, action := range []glfw.Action{glfw.Press, glfw.Release} {
			reportAs(at, x, x, func() { w.window.mouseClicked(w.viewport, glfw.MouseButton1, action, 0) })
			w.mousePos = geo.NewPos(160, 50) // the pointer has moved on
		}
	}
	inLoop(func() {
		w.mousePos = geo.NewPos(160, 50)
		click(time.Hour)
		click(time.Hour + d.DoubleTapDelay())
	})
	pause(d.DoubleTapDelay() + 200*time.Millisecond)
	inLoop(func() {
		assert.Equal(t, []string{"tap", "tap"}, left.got, "slow clicks, both waiting")
		left.got = nil
		click(2 * time.Hour)
		click(2*time.Hour + d.DoubleTapDelay() - time.Millisecond)
		assert.Equal(t, []string{"double"}, left.got, "quick clicks, both waiting")
		assert.Empty(t, right.got, "a click went to where the pointer was later")
		assert.True(t, w.clickAt.IsZero(), "a click's time outlived it")
	})
}

// Two taps on a touchscreen are a double tap by the platform's times too.
func TestWindow_LateTouchKeepsItsTime(t *testing.T) {
	if onLoop(t, TestWindow_LateTouchKeepsItsTime) {
		return
	}
	// Touch has its own delay, the same on every platform: DoubleTapDelay is
	// the mouse's, and shorter on Linux and Windows (#2138).
	const delay = common.TapDoubleDelay
	for name, tt := range map[string]struct {
		apart time.Duration
		want  []string
	}{
		"quick": {apart: delay - 50*time.Millisecond, want: []string{"double"}},
		"slow":  {apart: delay + 50*time.Millisecond, want: []string{"tap", "tap"}},
	} {
		runOnLoop(t, name, func(t *testing.T) {
			old := bellui.CurrentApp()
			bellui.SetCurrentApp(busyDriverApp{old})
			afterTest(t, func() { bellui.SetCurrentApp(old) })

			w := createWindow("Late")
			log := &pressLog{Rectangle: canvas.NewRectangle(color.White)}
			prop := canvas.NewRectangle(color.White)
			prop.SetMinSize(geo.NewSquareSize(100))
			w.SetContent(container.NewStack(prop, &doubleLog{Rectangle: log.Rectangle, log: log}))
			repaintWindow(w)

			tap := func(at time.Duration) {
				reportAs(at, 0, 0, func() { w.touchEvent(w.viewport, 1, glfw.TouchBegin, 50, 60) })
				reportAs(at+10*time.Millisecond, 0, 0, func() { w.touchEvent(w.viewport, 1, glfw.TouchEnd, 50, 60) })
			}
			inLoop(func() {
				tap(time.Hour)
				tap(time.Hour + tt.apart)
			})
			pause(delay + 200*time.Millisecond)
			inLoop(func() { assert.Equal(t, tt.want, log.got) })
		})
	}
}
