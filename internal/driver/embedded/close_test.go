package embedded_test

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/embedded"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/driver/common"
	intNoos "github.com/belluikit/bellui/v2/internal/driver/embedded"
	"github.com/belluikit/bellui/v2/widget"
)

// pad fills a window with one colour and logs the input it gets.
type pad struct {
	widget.BaseWidget
	fill  color.NRGBA
	log   []string
	onTap func()
	// onHold runs on a long press.
	onHold func()
}

func newPad(fill color.NRGBA) *pad {
	p := &pad{fill: fill}
	p.ExtendBaseWidget(p)
	return p
}

func (p *pad) CreateRenderer() core.WidgetRenderer {
	return widget.NewSimpleRenderer(canvas.NewRectangle(p.fill))
}

func (p *pad) note(s string, f func()) {
	p.log = append(p.log, s)
	if f != nil {
		f()
	}
}

func (p *pad) Tapped(*event.PointEvent)      { p.note("tap", p.onTap) }
func (p *pad) LongPressed(*event.PointEvent) { p.note("hold", p.onHold) }
func (p *pad) Dragged(*event.DragEvent)      { p.note("drag", nil) }
func (p *pad) DragEnd()                      { p.note("end", nil) }

// closeRig is a running driver with windows A, B and C, C the current one.
type closeRig struct {
	bellui.Driver
	events  chan embedded.Event
	wins    []bellui.Window
	pads    []*pad
	stopped chan struct{} // closed when Run returns
	shown   []string      // the window in each frame drawn, by its colour
}

func newCloseRig(t *testing.T) *closeRig {
	fills := []color.NRGBA{{R: 0xff, A: 0xff}, {G: 0xff, A: 0xff}, {B: 0xff, A: 0xff}}
	r := &closeRig{events: make(chan embedded.Event), stopped: make(chan struct{})}
	render := func(img image.Image) {
		at := color.NRGBAModel.Convert(img.At(50, 50))
		for i, fill := range fills {
			if at == fill {
				r.shown = append(r.shown, string(rune('A'+i)))
				return
			}
		}
		r.shown = append(r.shown, "?")
	}
	r.Driver = intNoos.NewNoOSDriver(render, func(f func()) { f() }, r.events,
		func() geo.Size { return geo.NewSquareSize(100) })
	runOn(t, r.Driver)
	for i, fill := range fills {
		p := newPad(fill)
		w := r.CreateWindow(string(rune('A' + i)))
		w.SetTitle(string(rune('A' + i)))
		w.SetContent(p)
		r.wins, r.pads = append(r.wins, w), append(r.pads, p)
	}

	go func() {
		r.Run()
		close(r.stopped)
	}()
	t.Cleanup(func() {
		close(r.events)
		<-r.stopped
	})
	waitForLoop(r.Driver)
	r.on(func() { r.shown = nil })
	return r
}

// on runs f on the driver's loop, after the events sent before it.
func (r *closeRig) on(f func()) { r.DoFromGoroutine(f, true) }

func (r *closeRig) tap() {
	r.events <- &embedded.TouchDownEvent{Position: geo.NewSquareOffsetPos(50)}
	r.events <- &embedded.TouchUpEvent{Position: geo.NewSquareOffsetPos(50)}
}

func (r *closeRig) open() (titles string) {
	for _, w := range r.AllWindows() {
		titles += w.Title()
	}
	return titles
}

// Closing a window removes it and no other. The current window stays current,
// for frames and for input, unless it is the one closed: then the window that
// takes its place is drawn at once (#2061).
func TestNoOSWindow_Close(t *testing.T) {
	for _, tt := range []struct {
		current, closed int
		open            string
		next            int
	}{
		{0, 0, "BC", 1},
		{0, 1, "AC", 0},
		{0, 2, "AB", 0},
		{1, 0, "BC", 1},
		{1, 1, "AC", 0},
		{1, 2, "AB", 1},
		{2, 0, "BC", 2},
		{2, 1, "AC", 2},
		{2, 2, "AB", 1},
	} {
		t.Run(string(rune('A'+tt.closed))+" with current "+string(rune('A'+tt.current)), func(t *testing.T) {
			r := newCloseRig(t)
			closed := 0
			r.wins[tt.closed].SetOnClosed(func() { closed++ })
			next := string(rune('A' + tt.next))

			r.on(func() {
				r.wins[tt.current].RequestFocus()
				r.shown = nil
				r.wins[tt.closed].Close()

				assert.Equal(t, tt.open, r.open())
				if tt.closed == tt.current {
					assert.Equal(t, []string{next}, r.shown)
				} else {
					assert.Empty(t, r.shown, "the current window has not changed")
				}

				r.wins[tt.closed].Close()
				assert.Equal(t, tt.open, r.open(), "a second close does nothing")
				assert.Equal(t, 1, closed)
				r.shown = nil
			})

			r.tap()
			r.on(func() {
				assert.Equal(t, []string{next, next}, r.shown)
				for i, p := range r.pads {
					if i == tt.next {
						assert.Equal(t, []string{"tap"}, p.log)
					} else {
						assert.Empty(t, p.log)
					}
				}
				// Or the tap's timer runs in the next test.
				r.wins[tt.next].Canvas().(interface{ CancelPendingTap() }).CancelPendingTap()
			})
		})
	}
}

// A window closed by its own button does not come back when the loop draws
// after the tap.
func TestNoOSWindow_CloseFromItsOwnTap(t *testing.T) {
	r := newCloseRig(t)
	r.on(func() { r.pads[2].onTap = r.wins[2].Close })
	r.tap()
	r.on(func() {
		assert.Equal(t, "AB", r.open())
		if assert.NotEmpty(t, r.shown) { // require would stop the loop's goroutine, and hang
			assert.Equal(t, "B", r.shown[len(r.shown)-1])
		}
	})
}

// The rest of a touch whose window closed under it reaches no other window,
// and a drag it was making ends.
func TestNoOSWindow_CloseUnderATouch(t *testing.T) {
	t.Run("held", func(t *testing.T) {
		r := newCloseRig(t)
		held := make(chan struct{})
		r.on(func() {
			r.pads[2].onHold = func() {
				r.wins[2].Close()
				close(held)
			}
		})
		r.events <- &embedded.TouchDownEvent{Position: geo.NewSquareOffsetPos(50)}
		<-held
		r.events <- &embedded.TouchMoveEvent{Position: geo.NewSquareOffsetPos(90)}
		r.events <- &embedded.TouchUpEvent{Position: geo.NewSquareOffsetPos(90)}
		r.on(func() {
			assert.Equal(t, []string{"hold"}, r.pads[2].log)
			assert.Empty(t, r.pads[1].log)
		})

		r.tap() // the same finger, down again
		r.on(func() { assert.Equal(t, []string{"tap"}, r.pads[1].log) })
	})

	t.Run("dragging", func(t *testing.T) {
		r := newCloseRig(t)
		r.events <- &embedded.TouchDownEvent{Position: geo.NewSquareOffsetPos(20)}
		r.events <- &embedded.TouchMoveEvent{Position: geo.NewSquareOffsetPos(60)}
		r.on(r.wins[2].Close)
		r.events <- &embedded.TouchMoveEvent{Position: geo.NewSquareOffsetPos(80)}
		r.events <- &embedded.TouchUpEvent{Position: geo.NewSquareOffsetPos(80)}
		r.on(func() {
			assert.Equal(t, []string{"drag", "end"}, r.pads[2].log)
			assert.Empty(t, r.pads[1].log)
		})
	})
}

// App.Quit closes every window while it ranges over the driver's list.
func TestNoOSWindow_CloseAllInARange(t *testing.T) {
	r := newCloseRig(t)
	closed := ""
	r.on(func() {
		for _, w := range r.wins {
			w.SetOnClosed(func() { closed += w.Title() })
		}
		for _, w := range r.AllWindows() {
			w.Close()
		}
	})
	assert.Equal(t, "ABC", closed)
	assert.Empty(t, r.open())
}

// Run returns when the last window closes, whether input or the app closed
// it, and nothing is drawn after that.
func TestNoOSWindow_CloseLastEndsRun(t *testing.T) {
	for name, closeLast := range map[string]func(*closeRig){
		"from the app":     func(r *closeRig) { r.on(r.wins[0].Close) },
		"from its own tap": func(r *closeRig) { r.on(func() { r.pads[0].onTap = r.wins[0].Close }); r.tap() },
		"from a key press": func(r *closeRig) {
			r.on(func() { r.wins[0].Canvas().SetOnTypedKey(func(*event.KeyEvent) { r.wins[0].Close() }) })
			r.events <- &embedded.KeyEvent{Name: event.KeyReturn}
		},
	} {
		t.Run(name, func(t *testing.T) {
			r := newCloseRig(t)
			r.on(func() {
				r.wins[2].Close()
				r.wins[1].Close()
				r.shown = nil
			})
			closeLast(r)
			select {
			case <-r.stopped:
			case <-time.After(5 * time.Second):
				t.Fatal("Run did not return")
			}
			assert.Empty(t, r.open())
			assert.NotContains(t, r.shown, "?")
		})
	}
}

// A handler that closes the only window and opens another keeps the app
// running, and the new window takes the input.
func TestNoOSWindow_CloseLastAndOpenAnother(t *testing.T) {
	r := newCloseRig(t)
	next := newPad(color.NRGBA{R: 0xff, A: 0xff})
	r.on(func() {
		for _, w := range r.wins {
			w.Close()
		}
		w := r.CreateWindow("next")
		w.SetContent(next)
		w.Show()
	})
	r.tap()
	r.on(func() { assert.Equal(t, []string{"tap"}, next.log) })
}

// Input before the first window is open is dropped.
func TestNoOSDriver_InputWithoutWindows(t *testing.T) {
	events := make(chan embedded.Event, 3)
	events <- &embedded.TouchDownEvent{}
	events <- &embedded.TouchUpEvent{}
	events <- &embedded.CharacterEvent{Rune: 'a'}
	close(events)
	d := intNoos.NewNoOSDriver(func(image.Image) { t.Error("drew a frame") },
		func(f func()) { f() }, events, func() geo.Size { return geo.NewSquareSize(100) })
	runOn(t, d)
	assert.NotPanics(t, d.Run)
}

// doublePad is a pad that waits for a second tap, and coasts after a flick.
type doublePad struct{ pad }

func (p *doublePad) DoubleTapped(*event.PointEvent) { p.note("double", nil) }
func (p *doublePad) DragMomentum() bool             { return true }

// What a closed window's last touch left running stops with it: a tap waiting
// for a second one never lands, and a coasting drag ends.
func TestNoOSWindow_CloseStopsWhatATouchStarted(t *testing.T) {
	set := func(r *closeRig) *doublePad {
		p := &doublePad{}
		p.ExtendBaseWidget(p)
		r.on(func() { r.wins[2].SetContent(p) })
		return p
	}

	t.Run("tap", func(t *testing.T) {
		r := newCloseRig(t)
		p := set(r)
		r.tap()
		r.on(r.wins[2].Close)
		time.Sleep(common.TapDoubleDelay + 200*time.Millisecond)
		r.on(func() { assert.Empty(t, p.log) })
	})

	t.Run("coast", func(t *testing.T) {
		r := newCloseRig(t)
		intNoos.StepTouchClock(r.wins[2])
		p := set(r)
		for i, x := range []float32{10, 40, 70} {
			if i == 0 {
				r.events <- &embedded.TouchDownEvent{Position: geo.NewPos(x, 50)}
				continue
			}
			r.events <- &embedded.TouchMoveEvent{Position: geo.NewPos(x, 50)}
		}
		r.events <- &embedded.TouchUpEvent{Position: geo.NewPos(90, 50)}
		r.on(func() {
			assert.NotContains(t, p.log, "end", "the drag is not coasting: this test no longer reaches the case")
			r.wins[2].Close()
			if assert.NotEmpty(t, p.log) {
				assert.Equal(t, "end", p.log[len(p.log)-1])
			}
		})
	})
}
