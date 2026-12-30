package embedded_test

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/embedded"
	"github.com/belluikit/bellui/v2/driver/software"
	"github.com/belluikit/bellui/v2/geo"
	intNoos "github.com/belluikit/bellui/v2/internal/driver/embedded"
	"github.com/belluikit/bellui/v2/widget"
)

var (
	drawRed  = color.NRGBA{R: 0xff, A: 0xff}
	drawBlue = color.NRGBA{B: 0xff, A: 0xff}
)

// drawRig is a running driver with a window that shows a blue rectangle, a
// label and two labels out of sight, over a window behind it.
type drawRig struct {
	bellui.Driver
	events         chan embedded.Event
	behind, front  bellui.Window
	rect           *canvas.Rectangle
	label          *widget.Label
	hidden, hinder *widget.Label // hinder is in the window behind
	covered        *widget.Label // in a hidden container
	frames         []image.Image
}

func newDrawRig(t *testing.T) *drawRig {
	r := &drawRig{events: make(chan embedded.Event)}
	r.Driver = intNoos.NewNoOSDriver(func(img image.Image) { r.frames = append(r.frames, img) },
		func(f func()) { f() }, r.events, squareSize)
	runOn(t, r.Driver)
	r.rect = canvas.NewRectangle(drawBlue)
	r.label, r.hidden, r.hinder = widget.NewLabel("a"), widget.NewLabel("a"), widget.NewLabel("a")
	r.covered = widget.NewLabel("a")
	r.hidden.Hide()
	box := container.NewStack(r.covered)
	box.Hide()
	r.behind, r.front = r.CreateWindow("behind"), r.CreateWindow("front")
	r.behind.SetContent(r.hinder)
	r.front.SetPadded(false)
	r.front.SetContent(container.NewStack(r.rect, r.label, r.hidden, box))
	runUntilCleanup(t, r.Driver, r.events)
	r.settle()
	return r
}

func (r *drawRig) on(f func()) { r.DoFromGoroutine(f, true) }

// settle returns once the loop has drawn what it is going to. Functions that
// wait run before the frame, so the first one takes longer than they may.
func (r *drawRig) settle() {
	r.on(func() { time.Sleep(20 * time.Millisecond) })
	r.on(func() {})
}

// drawn runs f on the loop, and returns the frames that follow with no input.
func (r *drawRig) drawn(f func()) (frames []image.Image) {
	r.on(func() {
		r.frames = nil
		f()
	})
	r.settle()
	r.on(func() { frames = r.frames })
	return frames
}

// eventually waits until ok, which runs on the loop, reports true.
func (r *drawRig) eventually(t *testing.T, what string, ok func() bool) {
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		var is bool
		r.on(func() { is = ok() })
		if is {
			return
		}
	}
	t.Error("not in 5 s: " + what)
}

func at(img image.Image) color.Color { return color.NRGBAModel.Convert(img.At(90, 90)) }

// What a function in the queue changes is drawn without waiting for input: a
// clock that an app updates with bellui.Do stood still (#2236).
func TestNoOSDriver_DrawsWhatAFunctionChanged(t *testing.T) {
	red := func() core.CanvasObject { return canvas.NewRectangle(drawRed) }
	for name, change := range map[string]func(*drawRig){
		"a refresh": func(r *drawRig) {
			r.rect.FillColor = drawRed
			canvas.Refresh(r.rect)
		},
		"new content": func(r *drawRig) { r.front.SetContent(red()) },
		"an overlay": func(r *drawRig) {
			o := red()
			o.Resize(squareSize())
			r.front.Canvas().Overlays().Add(o)
		},
	} {
		t.Run(name, func(t *testing.T) {
			r := newDrawRig(t)
			frames := r.drawn(func() { change(r) })
			if assert.Len(t, frames, 1) {
				assert.Equal(t, drawRed, at(frames[0]))
			}
		})
	}

	t.Run("a setter", func(t *testing.T) {
		r := newDrawRig(t)
		before := r.drawn(func() { r.label.SetText("b") })
		after := r.drawn(func() { r.label.SetText("c") })
		if assert.Len(t, before, 1) && assert.Len(t, after, 1) {
			assert.NotEqual(t, before[0], after[0])
		}
	})
	t.Run("hidden and shown", func(t *testing.T) {
		r := newDrawRig(t)
		hidden, shown := r.drawn(r.rect.Hide), r.drawn(r.rect.Show)
		if assert.Len(t, hidden, 1) && assert.Len(t, shown, 1) {
			assert.NotEqual(t, drawBlue, at(hidden[0]))
			assert.Equal(t, drawBlue, at(shown[0]))
		}
	})
	t.Run("a widget hidden and shown", func(t *testing.T) {
		r := newDrawRig(t)
		assert.Len(t, r.drawn(r.label.Hide), 1)
		assert.Len(t, r.drawn(r.label.Show), 1)
	})
	t.Run("an overlay removed", func(t *testing.T) {
		r := newDrawRig(t)
		o := red()
		r.drawn(func() {
			o.Resize(squareSize())
			r.front.Canvas().Overlays().Add(o)
		})
		frames := r.drawn(func() { r.front.Canvas().Overlays().Remove(o) })
		if assert.Len(t, frames, 1) {
			assert.Equal(t, drawBlue, at(frames[0]))
		}
	})
	t.Run("no content, another size and scale", func(t *testing.T) {
		r := newDrawRig(t)
		assert.Len(t, r.drawn(func() { r.front.SetContent(nil) }), 1)
		frames := r.drawn(func() { r.front.Resize(geo.NewSize(120, 130)) })
		if assert.Len(t, frames, 1) {
			assert.Equal(t, image.Pt(120, 130), frames[0].Bounds().Size())
		}
		frames = r.drawn(func() { r.front.Canvas().(software.WindowlessCanvas).SetScale(2) })
		if assert.Len(t, frames, 1) {
			assert.Equal(t, image.Pt(240, 260), frames[0].Bounds().Size())
		}
	})
}

// A frame is slow on a small device, so none is drawn when what is on screen
// did not change.
func TestNoOSDriver_DrawsNothingForNothing(t *testing.T) {
	r := newDrawRig(t)
	for name, f := range map[string]func(){
		"nothing":                              func() {},
		"the same value":                       func() { r.label.SetText("a") },
		"a hidden widget":                      func() { r.hidden.SetText("b") },
		"one in a hidden container":            func() { r.covered.SetText("b") },
		"one in a hidden container, refreshed": func() { canvas.Refresh(r.covered) },
		"the window behind":                    func() { canvas.Refresh(r.hinder) },
	} {
		assert.Empty(t, r.drawn(f), name)
	}

	// What it missed meanwhile shows once the window behind comes forward.
	assert.Empty(t, r.drawn(func() { r.hinder.SetText("other") }))
	assert.Len(t, r.drawn(r.behind.RequestFocus), 1)
	assert.Len(t, r.drawn(func() { r.hinder.SetText("again") }), 1)
}

// Input is drawn once, as before, whatever it changed.
func TestNoOSDriver_InputDrawsOnce(t *testing.T) {
	r := newDrawRig(t)
	r.on(func() { r.frames = nil })
	r.events <- &embedded.CharacterEvent{Rune: 'a'}
	r.settle()
	r.on(func() { assert.Len(t, r.frames, 1) })
}

// The timers of a touch have the same queue: a long press shows while the
// finger is still down, and each step of a coasting drag shows.
func TestNoOSDriver_DrawsWhatATouchStarted(t *testing.T) {
	t.Run("long press", func(t *testing.T) {
		r := newDrawRig(t)
		p := newPad(drawBlue)
		p.onHold = p.Hide
		r.drawn(func() { r.front.SetContent(p) })
		r.events <- &embedded.TouchDownEvent{Position: geo.NewSquareOffsetPos(50)}
		r.eventually(t, "it shows while the finger is down", func() bool {
			return at(r.frames[len(r.frames)-1]) != drawBlue
		})
	})
	t.Run("coast", func(t *testing.T) {
		r := newDrawRig(t)
		scroll := container.NewScroll(container.NewGridWrap(geo.NewSize(90, 5000), canvas.NewRectangle(drawBlue)))
		r.drawn(func() { r.front.SetContent(scroll) })
		intNoos.StepTouchClock(r.front)
		for i, y := range []float32{90, 60, 30} {
			if i == 0 {
				r.events <- &embedded.TouchDownEvent{Position: geo.NewPos(50, y)}
				continue
			}
			r.events <- &embedded.TouchMoveEvent{Position: geo.NewPos(50, y)}
		}
		r.events <- &embedded.TouchUpEvent{Position: geo.NewPos(50, 10)}
		var from float32
		r.on(func() { r.frames, from = nil, scroll.Offset.Y })
		r.eventually(t, "the coast shows", func() bool { return len(r.frames) > 2 })
		r.on(func() {
			assert.Greater(t, scroll.Offset.Y, from, "it is not coasting: this test no longer reaches the case")
		})
	})
}

// Functions that wait together get one frame between them, or a slow device
// would fall behind.
func TestNoOSDriver_ABurstIsDrawnTogether(t *testing.T) {
	const burst = 200
	r := newDrawRig(t)
	frames := r.drawn(func() {
		for i := range burst {
			r.DoFromGoroutine(func() {
				r.rect.FillColor = color.NRGBA{R: uint8(i + 1), A: 0xff}
				canvas.Refresh(r.rect)
			}, false)
		}
	})
	if assert.NotEmpty(t, frames) {
		assert.Less(t, len(frames), burst/2)
		assert.Equal(t, color.NRGBA{R: burst, A: 0xff}, at(frames[len(frames)-1]), "the last change shows")
	}
}

// An app whose functions never stop coming still gets its frames.
func TestNoOSDriver_ASteadyStreamIsDrawn(t *testing.T) {
	r := newDrawRig(t)
	stop := false
	var again func()
	again = func() {
		time.Sleep(time.Millisecond)
		canvas.Refresh(r.rect)
		if !stop {
			r.DoFromGoroutine(again, false)
		}
	}
	r.on(func() {
		r.frames = nil
		for range 100 { // so that one always waits
			r.DoFromGoroutine(again, false)
		}
	})
	r.eventually(t, "it is drawn", func() bool { return len(r.frames) > 3 })
	r.on(func() { stop = true })
}

// Closing the last window ends the loop there: a function that waits behind the
// one that closed it doesn't run, and nothing is drawn.
func TestNoOSDriver_NothingRunsAfterTheLastWindow(t *testing.T) {
	events := make(chan embedded.Event)
	frames, ran := 0, false
	d := intNoos.NewNoOSDriver(func(image.Image) { frames++ }, func(f func()) { f() }, events, squareSize)
	runOn(t, d)
	w := d.CreateWindow("only")
	w.SetContent(widget.NewLabel("a"))
	stopped := make(chan any)
	go func() {
		defer func() { stopped <- recover() }()
		d.Run()
	}()
	waitForLoop(d)
	d.DoFromGoroutine(func() {
		d.DoFromGoroutine(func() { ran = true }, false)
		time.Sleep(2 * time.Millisecond) // it is waiting now
		frames = 0
		w.Close()
	}, false)
	assert.Nil(t, <-stopped, "the loop panicked")
	assert.False(t, ran)
	assert.Zero(t, frames)
}
