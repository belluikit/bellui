//go:build gl && !wasm && (!windows || !ci)

package mobile

import (
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	belluicanvas "github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/internal/driver/mobile/app"
	"github.com/belluikit/bellui/v2/internal/driver/mobile/event/lifecycle"
	"github.com/belluikit/bellui/v2/internal/driver/mobile/event/paint"
	"github.com/belluikit/bellui/v2/internal/driver/mobile/event/size"
	"github.com/belluikit/bellui/v2/internal/driver/mobile/gl"
	"github.com/belluikit/bellui/v2/widget"
)

// framesApp counts the frames handlePaint publishes.
type framesApp struct {
	quietApp
	frames int
}

func (a *framesApp) Publish() app.PublishResult {
	a.frames++
	return app.PublishResult{}
}

// One refresh paints one frame (#1699). Canvas.Refresh queues its object and
// marks the canvas dirty; handlePaint tested the queue first in an ||, so the
// dirty flag was never cleared on that frame and the next tick painted the
// same picture again. On a phone that doubled the cost of every change: a
// player's paused progress bar, refreshed 10 times a second, presented 20
// frames a second (bfrancojr/daysong#1268).
//
// GL backend, as Test_mobileDriver_HiddenAppTicksNoAnimation: its gate is the
// draw context, and Publish is where it presents.
func Test_mobileDriver_OneRefreshPaintsOneFrame(t *testing.T) {
	a := &framesApp{}
	d := &driver{app: a}
	w := d.CreateWindow("main").(*window)
	rect := belluicanvas.NewRectangle(color.Black)
	w.SetContent(rect)
	w.Show()
	c := w.canvas
	c.SetPainter(&clipRecordingPainter{})
	c.initialized = true
	glctx := &clearingGL{}
	d.handleLifecycle(lifecycle.Event{From: lifecycle.StageAlive, To: lifecycle.StageVisible, DrawContext: glctx}, w)

	paintFrames := func(n int) int {
		before := a.frames
		for range n {
			d.handlePaint(paint.Event{}, w)
		}
		return a.frames - before
	}

	require.Positive(t, paintFrames(5), "the first frames paint the new window (the test's own control)")
	require.Zero(t, paintFrames(5), "an unchanged canvas paints nothing")

	// Refreshes come through bellui.Do, as an app's do (Player's position
	// follower among them): on the UI goroutine, where SetDirty runs.
	refresh := func(n int) {
		bellui.DoAndWait(func() {
			for range n {
				c.Refresh(rect)
			}
		})
	}
	for i := range 3 {
		rect.SetFillColor(color.White)
		refresh(1)
		assert.Equal(t, 1, paintFrames(5), "refresh %d: one refresh, one frame", i)
	}

	// Two refreshes before a tick are still one frame.
	refresh(2)
	assert.Equal(t, 1, paintFrames(5), "two refreshes in one tick, one frame")

	// A dirty canvas with nothing queued (a resize, a theme change) paints too.
	bellui.DoAndWait(c.SetDirty)
	assert.Equal(t, 1, paintFrames(5), "SetDirty alone, one frame")

	// A change made while a frame paints (a renderer refreshing as it is
	// laid out) is not lost with the flag cleared for that frame: it gets the
	// next one, and then the canvas is quiet.
	glctx.onClear = c.SetDirty
	bellui.DoAndWait(c.SetDirty)
	assert.Equal(t, 2, paintFrames(5), "a change made while painting, one frame more")
	t.Logf("%d frames published", a.frames)
}

// A widget shown gets a frame although it was hidden at every walk so far, and
// a widget in no window gets none (#1703). Player shows widgets so from bindings
// (visible = "${...}") as data arrives, with nothing else refreshing.
func Test_mobileDriver_ShownWidgetGetsAFrame(t *testing.T) {
	a := &framesApp{}
	d := &driver{app: a}
	w := d.CreateWindow("main").(*window)
	later := widget.NewLabel("later")
	later.Hide()
	w.SetContent(container.NewVBox(belluicanvas.NewRectangle(color.Black), later))
	w.Show()
	c := w.canvas
	c.SetPainter(&clipRecordingPainter{})
	c.initialized = true
	d.currentSize = size.Event{WidthPx: 400, HeightPx: 400, PixelsPerPt: 1}
	d.handleLifecycle(lifecycle.Event{From: lifecycle.StageAlive, To: lifecycle.StageVisible, DrawContext: &clearingGL{}}, w)
	paintFrames := func(n int) int {
		before := a.frames
		for range n {
			d.handlePaint(paint.Event{}, w)
		}
		return a.frames - before
	}
	require.Positive(t, paintFrames(5), "the first frames paint the new window (the test's own control)")
	require.Zero(t, paintFrames(5), "an unchanged canvas paints nothing")

	// a widget kept up to date in no window: its refreshes reach this canvas
	// as one from an app that has the canvas at hand
	detached := widget.NewSlider(0, 3)
	for i := range 3 {
		bellui.DoAndWait(func() {
			detached.SetValueSilently(float64(i + 1))
			c.Refresh(detached)
		})
		assert.Zero(t, paintFrames(5), "a refresh of a widget in no window painted a frame")
	}

	bellui.DoAndWait(func() {
		later.Show()
		c.Refresh(later)
	})
	// The frame that shows it lays it out for the first time, which refreshes
	// it: its text may want another height at that width. One more measures it.
	assert.Equal(t, 2, paintFrames(5), "a widget shown for the first time: its frame, and one to measure it at its size")
	bellui.DoAndWait(later.Hide)
	require.Positive(t, paintFrames(5))
	bellui.DoAndWait(later.Show)
	assert.Equal(t, 1, paintFrames(5), "shown again at the size it has, one frame")
	t.Logf("%d frames published", a.frames)
}

// clearingGL is a current draw context that takes the clear every full frame
// starts with, and runs onClear once from it, as a change made while a frame
// paints. Anything else hits the nil gl.Context and panics.
type clearingGL struct {
	currentGL
	onClear func()
}

func (*clearingGL) ClearColor(_, _, _, _ float32) {}

func (g *clearingGL) Clear(gl.Enum) {
	if f := g.onClear; f != nil {
		g.onClear = nil
		f()
	}
}

// A widget's setter waits for the frame, and is drawn in that one: what brings
// it up to date marks the canvas dirty, and must not ask for a second (#2162).
func Test_mobileDriver_OneSetterPaintsOneFrame(t *testing.T) {
	a := &framesApp{}
	d := &driver{app: a}
	w := d.CreateWindow("main").(*window)
	label := widget.NewLabel("a")
	w.SetContent(container.NewVBox(label))
	w.Show()
	c := w.canvas
	c.SetPainter(&clipRecordingPainter{})
	c.initialized = true
	d.currentSize = size.Event{WidthPx: 400, HeightPx: 400, PixelsPerPt: 1}
	d.handleLifecycle(lifecycle.Event{From: lifecycle.StageAlive, To: lifecycle.StageVisible, DrawContext: &clearingGL{}}, w)
	paintFrames := func(n int) int {
		before := a.frames
		for range n {
			d.handlePaint(paint.Event{}, w)
		}
		return a.frames - before
	}
	require.Positive(t, paintFrames(5), "the first frames paint the new window (the test's own control)")
	require.Zero(t, paintFrames(5), "an unchanged canvas paints nothing")

	bellui.DoAndWait(func() {
		for _, text := range []string{"b", "c", "d"} {
			label.SetText(text)
		}
	})
	assert.Equal(t, 1, paintFrames(5), "three setters, one frame")
}
