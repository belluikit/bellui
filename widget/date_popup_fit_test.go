package widget

import (
	"testing"
	"time"

	"github.com/belluikit/bellui/v2/internal/tree"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
)

// The date pop-ups take the size of what they show (#2008): the Date tab the
// calendar's height and the Time tab the clock's, and the year list is
// shorter than the days. Pickers in a layout keep their size.

// dateTimePopUp opens a DateTimeEntry's pop-up in a window of the given
// height, with the entry at the bottom so the pop-up is pushed up from the
// window's bottom edge, as on a phone.
func dateTimePopUp(t *testing.T, height float32) (*DateTimeEntry, *DateTimePicker) {
	t.Helper()
	test.NewTempApp(t)
	lang.SetLocaleForTests(t, "en-US")
	e := NewDateTimeEntry()
	w := test.NewTempWindow(t, bellui.NewContainer(layout.NewBorderLayout(nil, e, nil, nil), e))
	w.Resize(geo.NewSize(500, height))
	e.Selected = time.Date(2026, time.December, 15, 9, 30, 0, 0, time.Local)
	e.showPickerPopup(w.Canvas())
	require.NotNil(t, e.popUp)
	picker := e.popUp.content.(*bellui.Container).Objects()[0].(*DateTimePicker)
	return e, picker
}

// popUpDrawn is where the next frame draws p.
func popUpDrawn(p *PopUp) geo.Rectangle {
	tree.CatchUpAll()
	return geo.Rectangle{Pos: p.drawnPos, Size: p.drawnSize}
}

func switchTab(dt *DateTimePicker, i int) {
	dt.tabs.selected = i
	dt.tabs.onChanged(i)
}

func TestDateTimeEntry_PopUpTakesTheShownTabsHeight(t *testing.T) {
	e, dt := dateTimePopUp(t, 1200)
	dateH := popUpDrawn(e.popUp).Size.Height
	dateMin, timeMin := dt.datePicker.MinSize(), dt.timePicker.MinSize()
	require.Greater(t, timeMin.Height, dateMin.Height, "the clock is the taller page")

	switchTab(dt, 1)
	timeH := popUpDrawn(e.popUp).Size.Height
	assert.Equal(t, timeMin.Height-dateMin.Height, timeH-dateH, "the Time tab adds the clock's extra height, no more")

	switchTab(dt, 0)
	assert.Equal(t, dateH, popUpDrawn(e.popUp).Size.Height, "back on the Date tab")
}

func TestDateTimeEntry_YearListShrinksThePopUpAndKeepsItsTop(t *testing.T) {
	e, dt := dateTimePopUp(t, 700) // short: the pop-up is pushed up from the bottom
	top, h := popUpDrawn(e.popUp).Pos.Y, popUpDrawn(e.popUp).Size.Height
	require.Less(t, top, e.Position().Y, "the pop-up was not pushed up over the entry, so the test proves nothing")

	dt.datePicker.showYears()
	assert.Less(t, popUpDrawn(e.popUp).Size.Height, h, "the year list did not make the pop-up shorter")
	assert.Equal(t, top, popUpDrawn(e.popUp).Pos.Y, "the top edge moved when the year list opened")
	// A real driver lays the window out again after a size changes, which
	// moves and resizes the entry where it already is. That is no reason to
	// put the pop-up back under it; the test driver doesn't do it on its own.
	e.Resize(e.Size())
	e.Move(e.Position())
	assert.Equal(t, top, popUpDrawn(e.popUp).Pos.Y, "laying the entry out where it was moved the pop-up's top edge")

	dt.datePicker.pickYear(1986)
	assert.Equal(t, h, popUpDrawn(e.popUp).Size.Height, "picking a year did not restore the height")
	assert.Equal(t, top, popUpDrawn(e.popUp).Pos.Y, "the top edge moved when the days came back")
}

// The year list shows four rows of years in a pop-up, in place of the
// weekday names (0.7 of a row) and six weeks of days.
func TestDateEntry_YearListShrinksThePopUp(t *testing.T) {
	test.NewTempApp(t)
	lang.SetLocaleForTests(t, "en-US")
	e := NewDateEntry()
	w := test.NewTempWindow(t, bellui.NewContainer(layout.NewVBoxLayout(), e))
	w.Resize(geo.NewSize(500, 1200))
	e.showCalendarPopup(w.Canvas())
	require.NotNil(t, e.popUp)
	dp := e.popUp.content.(*bellui.Container).Objects()[0].(*DatePicker)
	h := popUpDrawn(e.popUp).Size.Height
	cell := dp.Theme().Size(theme.SizeNameIconButtonSize)

	dp.showYears()
	assert.Equal(t, (0.7+6-4)*cell, h-popUpDrawn(e.popUp).Size.Height, "the year list should be 2.7 rows of days shorter")
	dp.hideYears()
	assert.Equal(t, h, popUpDrawn(e.popUp).Size.Height)
}

func TestShowDatePicker_YearListShrinksThePopUp(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, NewLabel(""))
	w.Resize(geo.NewSize(600, 900))
	ShowDatePicker(time.Date(2026, time.June, 1, 0, 0, 0, 0, time.Local), nil, w.Canvas())
	popUp, ok := w.Canvas().Overlays().Top().(*PopUp)
	require.True(t, ok)
	dp := popUp.content.(*bellui.Container).Objects()[0].(*DatePicker)
	h := popUpDrawn(popUp).Size.Height

	dp.showYears()
	assert.Less(t, popUpDrawn(popUp).Size.Height, h)
}

func TestShowDateTimePicker_PopUpTakesTheShownTabsHeight(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, NewLabel(""))
	w.Resize(geo.NewSize(600, 1200))
	ShowDateTimePicker(time.Date(2026, time.June, 1, 9, 0, 0, 0, time.Local), true, nil, w.Canvas())
	popUp, ok := w.Canvas().Overlays().Top().(*PopUp)
	require.True(t, ok)
	dt := popUp.content.(*bellui.Container).Objects()[0].(*DateTimePicker)
	h := popUpDrawn(popUp).Size.Height

	switchTab(dt, 1)
	assert.Greater(t, popUpDrawn(popUp).Size.Height, h, "the Time tab should be taller")
	switchTab(dt, 0)
	dt.datePicker.showYears()
	assert.Less(t, popUpDrawn(popUp).Size.Height, h, "the year list should be shorter")
}

// A picker placed in a layout keeps its size whatever it shows, so the
// widgets around it don't move.
func TestDatePickers_InALayoutKeepTheirSize(t *testing.T) {
	test.NewTempApp(t)
	dp := NewDatePicker(time.Date(2026, time.June, 1, 0, 0, 0, 0, time.Local), nil)
	dt := NewDateTimePicker(time.Date(2026, time.June, 1, 9, 0, 0, 0, time.Local), true, nil)
	w := test.NewTempWindow(t, bellui.NewContainer(layout.NewVBoxLayout(), dp, dt))
	w.Resize(geo.NewSize(500, 1400))
	dpMin, dtMin := dp.MinSize(), dt.MinSize()

	dp.showYears()
	assert.Equal(t, dpMin, dp.MinSize(), "an inline DatePicker changed size with the year list")
	switchTab(dt, 1)
	assert.Equal(t, dtMin, dt.MinSize(), "an inline DateTimePicker changed size with the tab")
	switchTab(dt, 0)
	dt.datePicker.showYears()
	assert.Equal(t, dtMin, dt.MinSize(), "an inline DateTimePicker changed size with the year list")
}

// A pop-up that grows below a kept top edge moves up rather than run past
// the window's bottom: the centred one has nothing else that keeps it in.
func TestShowDateTimePicker_GrowingKeepsTheBottomEdgeInTheWindow(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, NewLabel(""))
	w.Resize(geo.NewSize(600, 500))
	ShowDateTimePicker(time.Date(2026, time.June, 1, 9, 0, 0, 0, time.Local), true, nil, w.Canvas())
	popUp, ok := w.Canvas().Overlays().Top().(*PopUp)
	require.True(t, ok)
	dt := popUp.content.(*bellui.Container).Objects()[0].(*DateTimePicker)
	require.LessOrEqual(t, popUpDrawn(popUp).Size.Height, float32(500))

	switchTab(dt, 1)
	assert.LessOrEqual(t, popUpDrawn(popUp).Pos.Y+popUpDrawn(popUp).Size.Height, w.Canvas().Size().Height,
		"the Time tab ran past the bottom of the window")
}

// When the entry itself moves, its pop-up follows it, as before.
func TestDateTimeEntry_PopUpFollowsTheEntryWhenItMoves(t *testing.T) {
	e, _ := dateTimePopUp(t, 700)
	e.Move(geo.NewPos(0, 0)) // room below it now
	assert.Equal(t, e.popUpPos(), popUpDrawn(e.popUp).Pos, "the pop-up did not follow the entry")
}

func TestDateEntry_LayingOutInPlaceKeepsThePopUpsTop(t *testing.T) {
	test.NewTempApp(t)
	lang.SetLocaleForTests(t, "en-US")
	e := NewDateEntry()
	w := test.NewTempWindow(t, bellui.NewContainer(layout.NewBorderLayout(nil, e, nil, nil), e))
	w.Resize(geo.NewSize(500, 600))
	e.showCalendarPopup(w.Canvas())
	require.NotNil(t, e.popUp)
	top := popUpDrawn(e.popUp).Pos.Y
	require.Less(t, top, e.Position().Y, "the pop-up was not pushed up over the entry, so the test proves nothing")
	dp := e.popUp.content.(*bellui.Container).Objects()[0].(*DatePicker)

	dp.showYears()
	e.Resize(e.Size())
	e.Move(e.Position())
	assert.Equal(t, top, popUpDrawn(e.popUp).Pos.Y)
	e.Move(geo.NewPos(0, 0)) // room below it now
	assert.Equal(t, e.popUpPos(), popUpDrawn(e.popUp).Pos, "the pop-up did not follow the entry")
}

// In a pop-up the buttons follow what the picker shows 8 dp below it: the
// picker's own bottom padding drew nothing there, as its background is the
// pop-up's (#2008).
func TestDatePopUps_ButtonsSit8dpBelowWhatIsShown(t *testing.T) {
	jan2027 := time.Date(2027, time.January, 15, 21, 22, 0, 0, time.Local) // six weeks
	d := func() bellui.Driver { return bellui.CurrentApp().Driver() }
	bottom := func(o core.CanvasObject) float32 { return d().AbsolutePositionForObject(o).Y + o.Size().Height }
	okTop := func(p *PopUp) float32 {
		return d().AbsolutePositionForObject(p.content.(*bellui.Container).Objects()[1].(*bellui.Container).Objects()[2]).Y
	}

	t.Run("DateTimeEntry", func(t *testing.T) {
		e, _ := dateTimePopUp(t, 1200)
		e.popUp.Hide()
		e.Selected = jan2027
		e.showPickerPopup(e.popUp.canvas)
		dt := e.popUp.content.(*bellui.Container).Objects()[0].(*DateTimePicker)
		dr := test.TempWidgetRenderer(t, dt.datePicker).(*datePickerRenderer)
		require.True(t, dr.dayCells[35].Visible(), "January 2027 should use its sixth week")
		assert.Equal(t, float32(8), okTop(e.popUp)-bottom(dr.dayCells[35]), "days")

		dt.datePicker.showYears()
		assert.Equal(t, float32(8), okTop(e.popUp)-bottom(dr.yearScroll), "years")
		dt.datePicker.hideYears()

		switchTab(dt, 1)
		tr := test.TempWidgetRenderer(t, dt.timePicker).(*timePickerRenderer)
		assert.Equal(t, float32(8), okTop(e.popUp)-bottom(tr.clockFace), "dial")
	})
	t.Run("DateEntry", func(t *testing.T) {
		test.NewTempApp(t)
		e := NewDateEntry()
		e.Selected = jan2027
		w := test.NewTempWindow(t, bellui.NewContainer(layout.NewVBoxLayout(), e))
		w.Resize(geo.NewSize(500, 1000))
		e.showCalendarPopup(w.Canvas())
		dp := e.popUp.content.(*bellui.Container).Objects()[0].(*DatePicker)
		dr := test.TempWidgetRenderer(t, dp).(*datePickerRenderer)
		assert.Equal(t, float32(8), okTop(e.popUp)-bottom(dr.dayCells[35]), "days")
		dp.showYears()
		assert.Equal(t, float32(8), okTop(e.popUp)-bottom(dr.yearScroll), "years")
	})
}

// A picker in a layout keeps its bottom padding, which shows there: its
// background is not the window's.
func TestDatePickers_InALayoutKeepTheirBottomPadding(t *testing.T) {
	test.NewTempApp(t)
	dp := NewDatePicker(time.Date(2027, time.January, 15, 0, 0, 0, 0, time.Local), nil)
	tp := NewTimePicker(9, 30, true, nil)
	w := test.NewTempWindow(t, bellui.NewContainer(layout.NewVBoxLayout(), dp, tp))
	w.Resize(geo.NewSize(500, 1400))
	dr := test.TempWidgetRenderer(t, dp).(*datePickerRenderer)
	_, padding := dr.sizes()
	last := dr.dayCells[35]
	assert.Equal(t, padding, dp.Size().Height-(last.Position().Y+last.Size().Height))
	tr := test.TempWidgetRenderer(t, tp).(*timePickerRenderer)
	_, tpad, _, _, _, _, _, _ := tr.sizes()
	assert.Equal(t, tpad, tp.MinSize().Height-(tr.clockFace.Position().Y+tr.clockFace.Size().Height))
}
