package widget

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/test"
)

// Right-to-left the date picker is its left-to-right layout mirrored, as
// Material's, Flutter's and iOS's are: the previous-month button is on the
// right, the week runs from the right, and the month label stays centred in
// the picker instead of running off its leading edge.
func TestDatePicker_RTLMirrors(t *testing.T) {
	test.NewTempApp(t)
	lang.SetLocaleForTests(t, "en-US")
	t.Cleanup(func() { bellui.SetLayoutDirection(bellui.DirectionAuto) })

	layout := func(dir bellui.Direction) (*DatePicker, *datePickerRenderer) {
		bellui.SetLayoutDirection(dir)
		dp := NewDatePicker(time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC), nil)
		r := test.TempWidgetRenderer(t, dp).(*datePickerRenderer)
		dp.Resize(dp.MinSize())
		return dp, r
	}
	ltrPicker, ltr := layout(bellui.DirectionLTR)
	rtlPicker, rtl := layout(bellui.DirectionRTL)
	width := rtlPicker.Size().Width
	assert.Equal(t, ltrPicker.Size(), rtlPicker.Size())

	mirrored := func(name string, l, r geo.Position, w float32) {
		t.Helper()
		assert.Equal(t, geo.NewPos(width-l.X-w, l.Y), r, name)
	}
	mirrored("previous month", ltr.prevBtn.Position(), rtl.prevBtn.Position(), ltr.prevBtn.Size().Width)
	mirrored("next month", ltr.nextBtn.Position(), rtl.nextBtn.Position(), ltr.nextBtn.Size().Width)
	assert.Greater(t, rtl.prevBtn.Position().X, rtl.nextBtn.Position().X, "previous month is on the right")
	for i := range ltr.dayHeaders {
		mirrored("day header "+ltr.dayHeaders[i].Text(), ltr.dayHeaders[i].Position(), rtl.dayHeaders[i].Position(), ltr.dayHeaders[i].Size().Width)
	}
	for i := range ltr.dayCells {
		mirrored("day cell", ltr.dayCells[i].Position(), rtl.dayCells[i].Position(), ltr.dayCells[i].Size().Width)
	}

	// The label is sized to its text and centred, so its alignment cannot
	// move it: before, a right-to-left label drew leftwards from the
	// centre, out of the picker and under the previous-month button.
	for _, r := range []*datePickerRenderer{ltr, rtl} {
		label := r.monthBtn
		assert.Equal(t, label.MinSize(), label.Size())
		assert.InDelta(t, width/2, label.Position().X+label.Size().Width/2, 0.5)
	}
}

// Right-to-left, Left and Right move the way they point: Left is the next
// day, since the week runs leftwards.
func TestDatePicker_RTLArrowKeys(t *testing.T) {
	test.NewTempApp(t)
	bellui.SetLayoutDirection(bellui.DirectionRTL)
	t.Cleanup(func() { bellui.SetLayoutDirection(bellui.DirectionAuto) })

	dp := NewDatePicker(time.Date(2025, 6, 15, 0, 0, 0, 0, time.UTC), nil)
	dp.Resize(dp.MinSize())
	dp.FocusGained()
	dp.TypedKey(&event.KeyEvent{Name: event.KeyLeft})
	assert.Equal(t, 16, dp.cursor.Day())
	dp.TypedKey(&event.KeyEvent{Name: event.KeyRight})
	dp.TypedKey(&event.KeyEvent{Name: event.KeyRight})
	assert.Equal(t, 14, dp.cursor.Day())
}

// Right-to-left the time picker's title sits at the right edge and its colon
// stays between the hour and the minute. Both were unsized text, which the
// flipped alignment drew leftwards from their position: the title off the
// picker's left edge, the colon over the hour. The time and the dial do not
// mirror, as clocks do not.
func TestTimePicker_RTLTitleAndColon(t *testing.T) {
	test.NewTempApp(t)
	bellui.SetLayoutDirection(bellui.DirectionRTL)
	t.Cleanup(func() { bellui.SetLayoutDirection(bellui.DirectionAuto) })

	tp := NewTimePicker(9, 41, false, nil)
	r := test.TempWidgetRenderer(t, tp).(*timePickerRenderer)
	tp.Resize(tp.MinSize())
	width := tp.Size().Width

	title := r.titleLabel
	assert.Equal(t, title.MinSize(), title.Size())
	assert.GreaterOrEqual(t, title.Position().X, float32(0), "the title starts inside the picker")
	_, padding, _, _, _, _, _, _ := r.sizes()
	assert.Equal(t, width-padding, title.Position().X+title.Size().Width, "the title ends at the right edge's padding")

	colon := r.colonText
	assert.Equal(t, colon.MinSize(), colon.Size())
	hour, minute := r.hourBtn, r.minuteBtn
	assert.Less(t, hour.Position().X, minute.Position().X, "the hour stays left of the minute")
	assert.GreaterOrEqual(t, colon.Position().X, hour.Position().X+hour.Size().Width, "the colon is right of the hour")
	assert.LessOrEqual(t, colon.Position().X+colon.Size().Width, minute.Position().X, "and left of the minute")
}
