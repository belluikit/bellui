//go:build (!windows || !ci) && !wasm

package mobile

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/mobile"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/driver/mobile/event/touch"
	"github.com/belluikit/bellui/v2/widget"
)

// spot records where it is touched, tapped and dragged, in canvas
// coordinates.
type spot struct {
	widget.BaseWidget
	downs, taps, drags []geo.Position
}

func (s *spot) TouchDown(e *mobile.TouchEvent) { s.downs = append(s.downs, e.AbsolutePosition) }
func (s *spot) TouchUp(*mobile.TouchEvent)     {}
func (s *spot) TouchCancel(*mobile.TouchEvent) {}

func (s *spot) Tapped(e *event.PointEvent) { s.taps = append(s.taps, e.AbsolutePosition) }
func (s *spot) Dragged(e *event.DragEvent) { s.drags = append(s.drags, e.AbsolutePosition) }
func (s *spot) DragEnd()                   {}
func (s *spot) CreateRenderer() core.WidgetRenderer {
	return widget.NewSimpleRenderer(widget.NewLabel(""))
}

func spotWindow(t *testing.T, d *driver) (*window, *spot) {
	t.Helper()
	s := &spot{}
	s.ExtendBaseWidget(s)
	w := d.CreateWindow("precise").(*window)
	w.SetPadded(false)
	w.SetContent(s)
	w.Show()
	w.canvas.Resize(geo.NewSize(200, 200))
	t.Cleanup(func() { bellui.DoAndWait(w.Close) }) // a pending double tap walks the window there
	return w, s
}

// A finger's touch is moved up by tapYOffset, for where the fingertip covers
// the screen. A mouse's, trackpad's or stylus's lands where its tip is (#1532):
// it used to be moved up too, so a click near a small target's edge could hit
// the widget beside it. tapYOffset is 0 on the desktop builds; the wayland
// build's -4 is what makes the two cases differ under test.
func Test_driver_PreciseTouchIsNotShifted(t *testing.T) {
	d := &driver{}
	w, s := spotWindow(t, d)
	m := middle(w)

	d.handleTouch(w, touch.Event{X: m, Y: m, Sequence: 0, Type: touch.TypeBegin})
	d.handleTouch(w, touch.Event{X: m, Y: m, Sequence: 0, Type: touch.TypeEnd})
	d.handleTouch(w, touch.Event{X: m, Y: m, Sequence: 1, Type: touch.TypeBegin, Precise: true})
	d.handleTouch(w, touch.Event{X: m, Y: m, Sequence: 1, Type: touch.TypeEnd, Precise: true})
	require.Len(t, s.downs, 2)
	assert.Equal(t, geo.NewPos(100, 100+tapYOffset), s.downs[0], "a finger goes down shifted")
	assert.Equal(t, geo.NewPos(100, 100), s.downs[1], "a pointer goes down at its tip")
	require.Len(t, s.taps, 2)
	assert.Equal(t, geo.NewPos(100, 100+tapYOffset), s.taps[0], "a finger keeps its shift")
	assert.Equal(t, geo.NewPos(100, 100), s.taps[1], "a pointer lands at its tip")
}

// A screen reader's passthrough replays a stream from where it began (#1104);
// a precise stream stays precise there too.
func Test_driver_PreciseTouchPassthroughIsNotShifted(t *testing.T) {
	d := &driver{}
	w, s := spotWindow(t, d)
	m := middle(w)
	step := 20 * w.canvas.Scale()

	d.routeTouch(w, touch.Event{X: m, Y: m, Sequence: 0, Type: touch.TypeBegin, Precise: true}, true)
	d.routeTouch(w, touch.Event{X: m, Y: m + step, Sequence: 0, Type: touch.TypeMove, Precise: true}, true)
	d.routeTouch(w, touch.Event{X: m, Y: m + 2*step, Sequence: 0, Type: touch.TypeMove, Precise: true}, true)
	d.routeTouch(w, touch.Event{X: m, Y: m + 2*step, Sequence: 0, Type: touch.TypeEnd, Precise: true}, true)
	require.NotEmpty(t, s.drags, "precondition: the stream qualified as a drag")
	assert.Equal(t, geo.NewPos(100, 140), s.drags[len(s.drags)-1])
}
