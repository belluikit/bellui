package widget

import (
	"testing"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/test"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A tap inside a pop-up that lands on nothing tappable reaches the pop-up
// itself. It must not count as outside: what counts is where the pop-up is
// drawn, not where it was asked to be (#1996).
func TestPopUp_TapInsideWhereItIsDrawnKeepsItOpen(t *testing.T) {
	for _, tc := range []struct {
		name string
		show func(*PopUp)
		// in is inside the drawn pop-up; out is outside it.
		in, out geo.Position
	}{
		{
			// No Resize: drawn at its minimum size, from (20, 20) to (108, 108).
			name: "never resized",
			show: func(p *PopUp) { p.ShowAtPosition(geo.NewPos(20, 20)) },
			in:   geo.NewPos(100, 100), out: geo.NewPos(280, 280),
		},
		{
			// Asked for (250, 280); drawn pulled back inside, at (200, 200).
			name: "pulled back inside the canvas",
			show: func(p *PopUp) { p.Resize(geo.NewSize(100, 100)); p.ShowAtPosition(geo.NewPos(250, 280)) },
			in:   geo.NewPos(250, 250), out: geo.NewPos(20, 20),
		},
		{
			// Never moved: the layout centres it, at (100, 100).
			name: "centred modal that closes on a tap outside",
			show: func(p *PopUp) {
				p.modal, p.modalDismissOnTap = true, true
				p.Resize(geo.NewSize(100, 100))
				p.Show()
			},
			// In the padding, past the content's edge at 196.
			in: geo.NewPos(199, 199), out: geo.NewPos(20, 20),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			w := test.NewTempWindow(t, NewLabel(""))
			w.Resize(geo.NewSize(300, 300))
			c := w.Canvas()
			// A rectangle is not tappable, so a tap on it reaches the
			// pop-up. With the padding, the pop-up's minimum is 88×88.
			content := canvas.NewRectangle(nil)
			content.SetMinSize(geo.NewSquareSize(80))
			p := newPopUp(content, c)
			defer c.Overlays().Remove(p)
			calls := 0
			p.onDismissed = func() { calls++ }
			tc.show(p)

			test.TapCanvas(c, tc.in)
			assert.Zero(t, calls, "a tap inside the drawn pop-up closed it")

			test.TapCanvas(c, tc.out)
			assert.Equal(t, 1, calls, "a tap outside did not close it")
		})
	}
}

// The case that found it: the date-time entry's calendar, opened low on a
// phone-sized window, closed on a tap on its weekday row (#1996).
func TestDateTimeEntry_TapOnTheWeekdayRowKeepsThePopUp(t *testing.T) {
	test.NewTempApp(t)
	lang.SetLocaleForTests(t, "en-US")
	e := NewDateTimeEntry()
	w := test.NewTempWindow(t, e)
	w.Resize(geo.NewSize(443, 986))
	e.showPickerPopup(w.Canvas())
	require.NotNil(t, e.popUp)
	dp := e.popUp.content.(*bellui.Container).Objects()[0].(*DateTimePicker).datePicker
	r := test.TempWidgetRenderer(t, dp).(*datePickerRenderer)
	h := r.dayHeaders[0]
	at := bellui.CurrentApp().Driver().AbsolutePositionForObject(h).Add(geo.NewPos(h.Size().Width/2, h.Size().Height/2))

	test.TapCanvas(w.Canvas(), at)

	assert.True(t, e.popUp != nil && e.popUp.Visible(), "a tap on the weekday row closed the pop-up")
}
