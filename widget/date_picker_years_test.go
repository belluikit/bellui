package widget

import (
	"testing"
	"time"

	"github.com/belluikit/bellui/v2/internal/tree"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
)

// The month and year above a calendar's days open a list of years, so a date
// decades away takes a few taps instead of a page per month (#1963).

func yearPicker(t *testing.T, sel time.Time) (*DatePicker, *datePickerRenderer, bellui.Window) {
	t.Helper()
	test.NewTempApp(t)
	lang.SetLocaleForTests(t, "en-US")
	dp := NewDatePicker(sel, nil)
	w := test.NewTempWindow(t, dp)
	w.Resize(dp.MinSize().Add(geo.NewSize(20, 20)))
	return dp, test.TempWidgetRenderer(t, dp).(*datePickerRenderer), w
}

func yearCellFor(t *testing.T, r *datePickerRenderer, year int) *dateYearCell {
	t.Helper()
	cache.Renderer(r.picker) // which brings it up to date
	for _, c := range r.yearCells {
		if c.year == year {
			return c
		}
	}
	t.Fatalf("the year list has no %d", year)
	return nil
}

func day(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.Local) }

func TestDatePicker_YearPickByTap(t *testing.T) {
	dp, r, _ := yearPicker(t, day(2026, time.June, 15))
	var picked time.Time
	dp.OnChanged = func(t time.Time) { picked = t }

	require.False(t, dp.years)
	test.Tap(r.monthBtn)
	require.True(t, dp.years, "tapping the month and year did not open the year list")
	assert.True(t, r.yearScroll.Visible())
	assert.False(t, r.dayCells[10].Visible(), "the days stayed under the year list")
	assert.False(t, r.prevBtn.Visible(), "the month buttons stayed over the year list")
	require.Len(t, r.yearCells, 201)
	assert.Equal(t, 1900, r.yearCells[0].year)
	assert.Equal(t, 2100, r.yearCells[200].year)
	assert.True(t, yearCellFor(t, r, 2026).selected, "the year shown is not marked")

	// The year list opens at the year shown: it is inside the list's view.
	cell := yearCellFor(t, r, 2026)
	y := cell.Position().Y - r.yearScroll.Offset.Y
	assert.True(t, y >= 0 && y+cell.Size().Height <= r.yearScroll.Size().Height,
		"2026 at %v is outside the list's view of height %v", y, r.yearScroll.Size().Height)

	// Forty years back: the month and year, the year, the day.
	test.Tap(yearCellFor(t, r, 1986))
	assert.False(t, dp.years, "picking a year did not go back to the days")
	assert.Equal(t, 1986, dp.viewing.Year())
	assert.Equal(t, time.June, dp.viewing.Month())
	assert.Equal(t, lang.FormatMonthYear(dp.viewing), r.monthBtn.text)
	assert.True(t, r.dayCells[10].Visible())
	assert.True(t, r.prevBtn.Visible())
	test.Tap(dayCellFor(t, dp, 3))
	assert.Equal(t, day(1986, time.June, 3), picked)

	// Tapping the month and year again closes the list without a change.
	test.Tap(r.monthBtn)
	test.Tap(r.monthBtn)
	assert.False(t, dp.years)
	assert.Equal(t, 1986, dp.viewing.Year())
}

func TestDatePicker_YearPickByKeyboard(t *testing.T) {
	dp, r, w := yearPicker(t, day(2026, time.June, 15))
	c := w.Canvas()

	// Tab reaches the month and year.
	for i := 0; i < 6 && c.Focused() != r.monthBtn; i++ {
		c.FocusNext()
	}
	require.Equal(t, r.monthBtn, c.Focused(), "Tab never reached the month and year")
	press := func(name event.KeyName) {
		t.Helper()
		f := c.Focused()
		require.NotNil(t, f)
		f.TypedKey(&event.KeyEvent{Name: name})
	}
	press(event.KeySpace)
	require.True(t, dp.years, "Space on the month and year did not open the year list")
	require.Equal(t, dp, c.Focused(), "the year list does not take the keys")
	assert.Equal(t, 2026, dp.yearCursor)
	assert.True(t, yearCellFor(t, r, 2026).focused, "the year cursor is not drawn")
	assert.True(t, dp.HandlesEscape(), "Escape would close the pop-up, not the year list")

	// 39 years up in rows of three, one more to the left.
	for range 13 {
		press(event.KeyUp)
	}
	press(event.KeyLeft)
	assert.Equal(t, 1986, dp.yearCursor)
	press(event.KeyReturn)
	assert.False(t, dp.years)
	assert.False(t, dp.HandlesEscape())
	assert.Equal(t, day(1986, time.June, 15), dp.viewing)
	press(event.KeyReturn)
	assert.Equal(t, day(1986, time.June, 15), dp.Selected, "the day cursor did not move with the year")

	// Shift with Page Up and Page Down moves a year.
	dp.TypedKey(&event.KeyEvent{Name: event.KeyPageUp, Modifier: event.KeyModifierShift})
	assert.Equal(t, day(1985, time.June, 15), dp.cursor)
	assert.Equal(t, 1985, dp.viewing.Year())
	dp.TypedKey(&event.KeyEvent{Name: event.KeyPageDown, Modifier: event.KeyModifierShift})
	assert.Equal(t, day(1986, time.June, 15), dp.cursor)

	// Space on the month and year closes the list too, and keeps the focus.
	c.Focus(r.monthBtn)
	press(event.KeySpace)
	require.True(t, dp.years)
	c.Focus(r.monthBtn)
	press(event.KeySpace)
	assert.False(t, dp.years)
	assert.Equal(t, r.monthBtn, c.Focused(), "closing the list lost the focus")

	// Escape closes the list and keeps the month; Home and End reach the ends.
	dp.showYears()
	c.Focus(dp)
	press(event.KeyHome)
	assert.Equal(t, 1900, dp.yearCursor)
	press(event.KeyEnd)
	assert.Equal(t, 2100, dp.yearCursor)
	press(event.KeyEscape)
	assert.False(t, dp.years)
	assert.Equal(t, 1986, dp.viewing.Year())
}

func TestDatePicker_YearPickRTLKeys(t *testing.T) {
	t.Cleanup(func() { bellui.SetLayoutDirection(bellui.DirectionAuto) })
	dp, _, _ := yearPicker(t, day(2026, time.June, 15))
	bellui.SetLayoutDirection(bellui.DirectionRTL)
	dp.showYears()
	dp.TypedKey(&event.KeyEvent{Name: event.KeyLeft})
	assert.Equal(t, 2027, dp.yearCursor, "right to left, Left is the next year")
}

func TestDatePicker_YearListMirrors(t *testing.T) {
	t.Cleanup(func() { bellui.SetLayoutDirection(bellui.DirectionAuto) })
	positions := func(dir bellui.Direction) []geo.Position {
		bellui.SetLayoutDirection(dir)
		dp, r, w := yearPicker(t, day(2026, time.June, 15))
		dp.showYears()
		test.Frame(w.Canvas())
		var ps []geo.Position
		for _, c := range r.yearCells[:3] {
			ps = append(ps, c.Position())
		}
		return append(ps, geo.NewPos(r.yearGrid.Size().Width, r.yearCells[0].Size().Width))
	}
	ltr := positions(bellui.DirectionLTR)
	rtl := positions(bellui.DirectionRTL)
	width, cellW := ltr[3].X, ltr[3].Y
	require.Greater(t, cellW, float32(0))
	for i := range 3 {
		assert.Equal(t, geo.NewPos(width-ltr[i].X-cellW, ltr[i].Y), rtl[i], "year %d", 1900+i)
	}
	assert.Greater(t, rtl[0].X, rtl[1].X, "right to left, 1900 is not on the right")
}

func TestDatePicker_YearPickKeeps29February(t *testing.T) {
	dp, r, w := yearPicker(t, day(2024, time.February, 29))
	w.Canvas().Focus(dp) // the day cursor is on the 29th too
	require.Equal(t, day(2024, time.February, 29), dp.cursor)

	dp.showYears()
	test.Tap(yearCellFor(t, r, 2023))
	assert.Equal(t, day(2023, time.February, 28), dp.viewing)
	assert.Equal(t, day(2023, time.February, 28), dp.cursor)

	dp.showYears()
	test.Tap(yearCellFor(t, r, 2028))
	assert.Equal(t, time.February, dp.viewing.Month(), "a leap year moved the month")
	assert.Equal(t, 2028, dp.viewing.Year())
}

func TestDatePicker_YearPickDisabled(t *testing.T) {
	dp, r, _ := yearPicker(t, day(2026, time.June, 15))

	dp.showYears()
	require.True(t, dp.years)
	dp.Disable()
	tree.CatchUpAll()
	assert.False(t, dp.years, "disabling the picker left the year list open")

	assert.True(t, r.monthBtn.Disabled())
	test.Tap(r.monthBtn)
	r.monthBtn.TypedKey(&event.KeyEvent{Name: event.KeySpace})
	r.monthBtn.PerformAccessibleAction(core.ActionPress)
	dp.showYears()
	tree.CatchUpAll()
	assert.False(t, dp.years, "a disabled picker opened the year list")

	dp.pickYear(1986)
	assert.Equal(t, 2026, dp.viewing.Year(), "a disabled picker changed the year")

	dp.Enable()
	test.Tap(r.monthBtn)
	assert.True(t, dp.years, "the enabled picker did not open the year list")
}

func TestDatePicker_YearPickAccessibility(t *testing.T) {
	dp, r, _ := yearPicker(t, day(2026, time.June, 15))

	assert.Equal(t, core.RoleButton, r.monthBtn.AccessibleRole())
	assert.Equal(t, "June 2026", r.monthBtn.AccessibleLabel())
	assert.Zero(t, r.monthBtn.AccessibleState()&core.StateExpanded)

	actions := func() (names []string) {
		for _, a := range r.monthBtn.AccessibleActions() {
			names = append(names, a.Name)
		}
		return names
	}
	assert.Equal(t, []string{core.ActionPress, core.ActionExpand}, actions(), "the closed list is not reported collapsed")
	r.monthBtn.PerformAccessibleAction(core.ActionCollapse)
	assert.False(t, dp.years, "collapse opened the closed list")
	r.monthBtn.PerformAccessibleAction(core.ActionExpand)
	require.True(t, dp.years, "a screen reader's expand did not open the year list")
	r.monthBtn.PerformAccessibleAction(core.ActionExpand)
	assert.True(t, dp.years, "expand closed the open list")
	assert.Equal(t, []string{core.ActionPress, core.ActionCollapse}, actions())
	r.monthBtn.PerformAccessibleAction(core.ActionCollapse)
	assert.False(t, dp.years, "a screen reader's collapse did not close the year list")

	r.monthBtn.PerformAccessibleAction(core.ActionPress)
	require.True(t, dp.years, "a screen reader's press did not open the year list")
	assert.NotZero(t, r.monthBtn.AccessibleState()&core.StateExpanded, "the open list is not reported")

	cell := yearCellFor(t, r, 1986)
	assert.Equal(t, core.RoleButton, cell.AccessibleRole())
	assert.Equal(t, "1986", cell.AccessibleLabel())
	assert.NotZero(t, yearCellFor(t, r, 2026).AccessibleState()&core.StateSelected)
	assert.Zero(t, cell.AccessibleState()&core.StateSelected)
	cell.PerformAccessibleAction(core.ActionPress)
	assert.False(t, dp.years)
	assert.Equal(t, 1986, dp.viewing.Year())
	assert.Equal(t, "June 1986", r.monthBtn.AccessibleLabel())
}

func TestDatePicker_Limits(t *testing.T) {
	test.NewTempApp(t)
	lang.SetLocaleForTests(t, "en-US")
	changed := 0
	dp := NewDatePicker(day(2020, time.March, 5), func(time.Time) { changed++ })
	dp.Min = time.Date(2020, time.March, 10, 15, 30, 0, 0, time.Local) // the time of day does not count
	dp.Max = day(2021, time.May, 20)
	w := test.NewTempWindow(t, dp)
	r := test.TempWidgetRenderer(t, dp).(*datePickerRenderer)

	// The selected day is outside the limits, and still shown.
	before := dayCellFor(t, dp, 5)
	assert.True(t, before.outside)
	assert.True(t, before.selected)
	assert.Equal(t, pickerColor(theme.ColorNameDisabled), before.label.Color, "a day outside the limits is not drawn disabled")
	assert.NotZero(t, before.AccessibleState()&core.StateDisabled)
	test.Tap(before)
	before.PerformAccessibleAction(core.ActionPress)
	assert.Zero(t, changed, "a day outside the limits took a tap")

	first := dayCellFor(t, dp, 10)
	assert.False(t, first.outside, "the earliest day is outside the limits")
	test.Tap(first)
	assert.Equal(t, 1, changed)
	assert.Equal(t, day(2020, time.March, 10), dp.Selected)

	// Nor does Enter take it.
	w.Canvas().Unfocus()
	dp.cursor = time.Time{} // the tap put it on the 10th
	dp.Selected = day(2020, time.March, 5)
	w.Canvas().Focus(dp)
	require.Equal(t, day(2020, time.March, 5), dp.cursor)
	dp.TypedKey(&event.KeyEvent{Name: event.KeyReturn})
	assert.Equal(t, 1, changed, "Enter took a day outside the limits")
	assert.Equal(t, day(2020, time.March, 5), dp.Selected)
	w.Canvas().Unfocus()
	dp.cursor = time.Time{}
	dp.Selected = day(2020, time.March, 10)

	// The month buttons stop at the limits.
	assert.True(t, r.prevBtn.Disabled(), "the month button goes before the earliest month")
	assert.False(t, r.nextBtn.Disabled())
	r.prevBtn.OnTapped()
	assert.Equal(t, time.March, dp.viewing.Month())

	// So do the keys.
	w.Canvas().Focus(dp)
	require.Equal(t, day(2020, time.March, 10), dp.cursor)
	for _, k := range []event.KeyName{event.KeyLeft, event.KeyUp, event.KeyPageUp, event.KeyHome} {
		dp.TypedKey(&event.KeyEvent{Name: k})
		assert.Equal(t, day(2020, time.March, 10), dp.cursor, "%s moved before the earliest day", k)
	}

	// The year list offers only the years between them.
	dp.showYears()
	tree.CatchUpAll()
	require.Len(t, r.yearCells, 2)
	assert.Equal(t, []int{2020, 2021}, []int{r.yearCells[0].year, r.yearCells[1].year})
	dp.TypedKey(&event.KeyEvent{Name: event.KeyUp})
	assert.Equal(t, 2020, dp.yearCursor)

	// A year whose month is past the latest day shows the latest month.
	dp.hideYears()
	dp.viewing = day(2020, time.December, 1)
	dp.pickYear(2021)
	assert.Equal(t, day(2021, time.May, 20), dp.viewing)
	assert.True(t, r.nextBtn.Disabled(), "the month button goes past the latest month")
	assert.True(t, dayCellFor(t, dp, 21).outside)
	assert.False(t, dayCellFor(t, dp, 20).outside)
}

func TestDatePicker_LimitsDefault(t *testing.T) {
	dp, r, _ := yearPicker(t, day(1900, time.January, 15))
	assert.True(t, r.prevBtn.Disabled(), "the calendar goes before 1900")
	dp.viewing = day(2100, time.December, 1)
	dp.Refresh()
	tree.CatchUpAll()
	assert.True(t, r.nextBtn.Disabled(), "the calendar goes past 2100")
	assert.False(t, dayCellFor(t, dp, 31).outside)
}

func TestDatePicker_LimitsMaxBeforeMin(t *testing.T) {
	lo, hi := dateLimits(day(2020, time.May, 1), day(2019, time.May, 1), time.Local)
	assert.Equal(t, lo, hi, "a Max before Min leaves more than Min")
}

func TestDateEntry_Limits(t *testing.T) {
	test.NewTempApp(t)
	lang.SetLocaleForTests(t, "en-US")
	e := NewDateEntry()
	w := test.NewTempWindow(t, e)

	e.SetText(lang.FormatDate(day(1850, time.March, 1)))
	assert.NoError(t, e.Validate(), "with no limits set, a typed date before 1900 is refused")

	e.Min, e.Max = day(2020, time.January, 1), day(2020, time.December, 31)
	e.SetText(lang.FormatDate(day(2021, time.January, 1)))
	assert.Error(t, e.Validate(), "a typed date after Max is taken")
	e.SetText(lang.FormatDate(day(2019, time.December, 31)))
	assert.Error(t, e.Validate(), "a typed date before Min is taken")
	e.SetText(lang.FormatDate(day(2020, time.June, 1)))
	require.NoError(t, e.Validate())
	assert.Equal(t, "2020-06-01", e.Selected.Format(time.DateOnly))

	e.showCalendarPopup(w.Canvas())
	require.NotNil(t, e.popUp)
	picker := e.popUp.Content.(*bellui.Container).Objects()[0].(*DatePicker)
	assert.Equal(t, e.Min, picker.Min)
	assert.Equal(t, e.Max, picker.Max)
}

func TestDateTimeEntry_Limits(t *testing.T) {
	test.NewTempApp(t)
	lang.SetLocaleForTests(t, "en-US")
	e := NewDateTimeEntry()
	w := test.NewTempWindow(t, e)
	e.Min, e.Max = day(2020, time.January, 1), day(2020, time.December, 31)

	e.SetText(lang.FormatDateTime(time.Date(2021, time.January, 1, 9, 0, 0, 0, time.Local)))
	assert.Error(t, e.Validate(), "a typed date after Max is taken")
	e.SetText(lang.FormatDateTime(time.Date(2020, time.December, 31, 23, 0, 0, 0, time.Local)))
	assert.NoError(t, e.Validate(), "the time of day on the latest date counted")

	e.showPickerPopup(w.Canvas())
	tree.CatchUpAll()
	require.NotNil(t, e.popUp)
	picker := e.popUp.Content.(*bellui.Container).Objects()[0].(*DateTimePicker)
	assert.Equal(t, e.Min, picker.Min)
	assert.Equal(t, e.Min, picker.datePicker.Min)
	assert.Equal(t, e.Max, picker.datePicker.Max)
}

func TestDateTimePicker_Limits(t *testing.T) {
	test.NewTempApp(t)
	dt := NewDateTimePicker(day(2020, time.June, 1), true, nil)
	dt.Min, dt.Max = day(2020, time.January, 1), day(2020, time.December, 31)
	test.NewTempWindow(t, dt)
	assert.Equal(t, dt.Min, dt.datePicker.Min)
	assert.Equal(t, dt.Max, dt.datePicker.Max)

	dt.Max = day(2022, time.December, 31)
	dt.Refresh()
	tree.CatchUpAll()
	assert.Equal(t, dt.Max, dt.datePicker.Max, "Refresh did not pass a changed Max on")
}

func TestShowDatePickerWithLimits(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, NewLabel(""))
	w.Resize(geo.NewSize(600, 600))
	min, max := day(2020, time.January, 1), day(2020, time.December, 31)
	ShowDatePickerWithLimits(day(2020, time.June, 1), min, max, nil, w.Canvas())
	popUp, ok := w.Canvas().Overlays().Top().(*PopUp)
	require.True(t, ok, "no pop-up shown")
	picker := popUp.Content.(*bellui.Container).Objects()[0].(*DatePicker)
	assert.Equal(t, min, picker.Min)
	assert.Equal(t, max, picker.Max)
}

func TestDatePicker_LimitsFocusInFirstMonth(t *testing.T) {
	dp, _, w := yearPicker(t, day(2020, time.June, 1))
	dp.Min = day(2020, time.March, 10)
	dp.viewing = day(2020, time.March, 1) // the user went back to the earliest month
	dp.Refresh()
	w.Canvas().Focus(dp)
	assert.Equal(t, day(2020, time.March, 10), dp.cursor, "the cursor starts before the earliest day")
}

func TestDatePicker_YearListKeepsTheUsersScroll(t *testing.T) {
	dp, r, _ := yearPicker(t, day(2026, time.June, 15))
	dp.showYears()
	tree.CatchUpAll()
	opened := r.yearScroll.Offset
	require.Greater(t, opened.Y, float32(0), "the list did not open at the year shown")

	// The user scrolls up, and the picker is redrawn, as a touch's focus
	// change redraws it: the list stays where the user put it.
	r.yearScroll.ScrollToOffset(geo.NewPos(0, opened.Y/2))
	dp.Refresh()
	assert.Equal(t, opened.Y/2, r.yearScroll.Offset.Y, "a redraw scrolled the list back to the year cursor")

	// A key that moves the cursor still brings it into view.
	dp.TypedKey(&event.KeyEvent{Name: event.KeyDown})
	cell := yearCellFor(t, r, 2029)
	y := cell.Position().Y - r.yearScroll.Offset.Y
	assert.True(t, y >= 0 && y+cell.Size().Height <= r.yearScroll.Size().Height, "the cursor's year is outside the view")
}

func TestDatePicker_YearListReopensAtTheYearShown(t *testing.T) {
	dp, r, _ := yearPicker(t, day(2026, time.June, 15))
	dp.showYears()
	opened := r.yearScroll.Offset
	r.yearScroll.ScrollToOffset(geo.NewPos(0, 0))
	dp.hideYears()
	dp.showYears()
	assert.Equal(t, opened, r.yearScroll.Offset, "the list reopened where it was scrolled, not at the year shown")
}

func TestDatePicker_YearCutOffAtTheTopTakesATap(t *testing.T) {
	test.NewTempApp(t)
	lang.SetLocaleForTests(t, "en-US")
	e := NewDateTimeEntry()
	e.Min, e.Max = day(1950, time.January, 1), day(2030, time.December, 31)
	e.Selected = day(2015, time.December, 15)
	// The probe's layout on a 443×986 phone: the entry sits low enough that
	// its pop-up runs past the bottom of the window.
	above := NewDatePicker(day(2026, time.June, 15), nil)
	w := test.NewTempWindow(t, bellui.NewContainer(layout.NewVBoxLayout(), above, NewDateEntry(), e))
	w.Resize(geo.NewSize(443, 986))
	e.showPickerPopup(w.Canvas())
	require.NotNil(t, e.popUp)
	dp := e.popUp.Content.(*bellui.Container).Objects()[0].(*DateTimePicker).datePicker
	r := test.TempWidgetRenderer(t, dp).(*datePickerRenderer)
	dp.showYears()
	// Scroll to half way through a row, so that the top row is cut off by
	// the list's edge whatever the layout's own scroll left there.
	rowH := r.yearCells[0].Size().Height
	rows := float32(int(r.yearScroll.Offset.Y / rowH))
	r.yearScroll.ScrollToOffset(geo.NewPos(0, rows*rowH+rowH/2))

	// The first row the list shows, cut off by its top edge.
	off := r.yearScroll.Offset.Y
	var top *dateYearCell
	for _, c := range r.yearCells {
		if c.Position().Y+c.Size().Height > off {
			top = c
			break
		}
	}
	require.NotNil(t, top)
	require.Less(t, top.Position().Y, off, "the top row is not cut off; the test needs a different scroll")
	list := bellui.CurrentApp().Driver().AbsolutePositionForObject(r.yearScroll)
	cell := bellui.CurrentApp().Driver().AbsolutePositionForObject(top)
	test.TapCanvas(w.Canvas(), geo.NewPos(cell.X+top.Size().Width/2, list.Y+3))

	assert.True(t, e.popUp != nil && e.popUp.Visible(), "a tap on a year cut off at the top closed the pop-up")
	assert.Equal(t, top.year, dp.viewing.Year(), "the tap did not pick the year it landed on")
}

// Picking a year removes the year from the screen, so a screen reader that was
// on it needs a place to go: the picker takes the focus, and names the day its
// cursor is on (#2036).
func TestDatePicker_YearPickFocusesTheDay(t *testing.T) {
	for name, tt := range map[string]struct {
		sel  time.Time
		year int
		want time.Time
	}{
		"same day":            {day(2026, time.June, 15), 2027, day(2027, time.June, 15)},
		"29 February":         {day(2024, time.February, 29), 2023, day(2023, time.February, 28)},
		"day before the Min":  {day(2026, time.March, 1), 2020, day(2020, time.March, 5)},
		"month after the Max": {day(2026, time.December, 9), 2030, day(2030, time.November, 20)},
	} {
		t.Run(name, func(t *testing.T) {
			dp, r, w := yearPicker(t, tt.sel)
			dp.Min, dp.Max = day(2020, time.March, 5), day(2030, time.November, 20)
			assert.Nil(t, dp.AccessibleActiveDescendant(), "an unfocused picker names a day")

			r.monthBtn.PerformAccessibleAction(core.ActionPress)
			w.Canvas().Unfocus() // as the driver does for a click on a year
			yearCellFor(t, r, tt.year).PerformAccessibleAction(core.ActionPress)

			assert.Equal(t, event.Focusable(dp), w.Canvas().Focused())
			cell, ok := dp.AccessibleActiveDescendant().(*dateDayCell)
			require.True(t, ok, "the picker names no day")
			assert.Equal(t, tt.want.Format(time.DateOnly), cell.date().Format(time.DateOnly))
			assert.True(t, cell.Visible())
			assert.True(t, cell.AccessibleState().Has(core.StateFocused), "the day named does not report the focus")

			w.Canvas().Unfocus()
			assert.Nil(t, dp.AccessibleActiveDescendant(), "an unfocused picker names a day")
		})
	}
}

// In the year list the picker names the year its cursor is on, until the user
// scrolls it out of sight.
func TestDatePicker_NamesTheYearUnderTheCursor(t *testing.T) {
	dp, r, w := yearPicker(t, day(2026, time.June, 15))
	w.Canvas().Focus(dp)
	test.Tap(r.monthBtn)
	w.Canvas().Focus(dp)
	assert.Same(t, yearCellFor(t, r, 2026), dp.AccessibleActiveDescendant())
	dp.TypedKey(&event.KeyEvent{Name: event.KeyRight})
	assert.Same(t, yearCellFor(t, r, 2027), dp.AccessibleActiveDescendant())

	r.yearScroll.ScrollToTop()
	assert.Nil(t, dp.AccessibleActiveDescendant(), "a year out of sight is named")

	dp.TypedKey(&event.KeyEvent{Name: event.KeyEscape})
	assert.Same(t, dayCellFor(t, dp, 15), dp.AccessibleActiveDescendant())
}

// The list opens with its cursor on the year shown, whichever way it is opened:
// the arrows move through the years at once, and a screen reader moves to a
// year instead of staying where a day was. Closing it with the same button
// goes back to a day (#2036).
func TestDatePicker_YearListTakesTheFocus(t *testing.T) {
	for name, open := range map[string]func(*dateMonthButton){
		"tap":    func(b *dateMonthButton) { test.Tap(b) },
		"press":  func(b *dateMonthButton) { b.PerformAccessibleAction(core.ActionPress) },
		"expand": func(b *dateMonthButton) { b.PerformAccessibleAction(core.ActionExpand) },
	} {
		t.Run(name, func(t *testing.T) {
			dp, r, w := yearPicker(t, day(2026, time.June, 15))
			open(r.monthBtn)
			require.True(t, dp.years)
			require.Equal(t, event.Focusable(dp), w.Canvas().Focused(), "the arrows do not reach the list")
			assert.Same(t, yearCellFor(t, r, 2026), dp.AccessibleActiveDescendant())

			w.Canvas().Focused().TypedKey(&event.KeyEvent{Name: event.KeyRight})
			w.Canvas().Focused().TypedKey(&event.KeyEvent{Name: event.KeyDown})
			cell := yearCellFor(t, r, 2030)
			assert.Same(t, cell, dp.AccessibleActiveDescendant())
			assert.True(t, cell.AccessibleState().Has(core.StateFocused))

			test.Tap(r.monthBtn)
			require.False(t, dp.years)
			assert.Equal(t, event.Focusable(dp), w.Canvas().Focused())
			assert.Same(t, dayCellFor(t, dp, 15), dp.AccessibleActiveDescendant())
		})
	}
}

// A month button takes the days the keyboard cursor was on off the screen. The
// picker gives the focus up, so a screen reader stays on the button; when it
// comes back the cursor is in the month shown (#2036).
func TestDatePicker_MonthButtonGivesUpTheFocus(t *testing.T) {
	dp, r, w := yearPicker(t, day(2026, time.June, 15))
	for _, tt := range []struct {
		btn  *IconButton
		want time.Month
	}{{r.nextBtn, time.July}, {r.prevBtn, time.June}} {
		w.Canvas().Focus(dp)
		tt.btn.PerformAccessibleAction(core.ActionPress)
		assert.Equal(t, tt.want, dp.viewing.Month())
		assert.Nil(t, w.Canvas().Focused(), "the picker keeps a focus that names no day")
		assert.Nil(t, dp.AccessibleActiveDescendant())

		w.Canvas().Focus(dp)
		assert.Equal(t, tt.want, dp.cursor.Month())
	}

	// Another widget's focus is left alone.
	w.Canvas().Focus(r.monthBtn)
	r.nextBtn.PerformAccessibleAction(core.ActionPress)
	assert.Equal(t, event.Focusable(r.monthBtn), w.Canvas().Focused())
}

// A click on a day drops the focus, so the picker takes it back with its cursor
// on that day: a screen reader says the day, and the arrows go on from it. An
// OnChanged that moves the focus itself has the last word (#2036).
func TestDatePicker_DayPickFocusesTheDay(t *testing.T) {
	dp, _, w := yearPicker(t, day(2026, time.June, 15))
	for name, pick := range map[string]func(*dateDayCell){
		"tap":   func(c *dateDayCell) { test.Tap(c) },
		"press": func(c *dateDayCell) { c.PerformAccessibleAction(core.ActionPress) },
	} {
		t.Run(name, func(t *testing.T) {
			dp.cursor = day(2026, time.June, 3) // where the keys left it
			w.Canvas().Unfocus()                // as the driver does for a click on a day
			cell := dayCellFor(t, dp, 20)
			pick(cell)
			assert.Equal(t, day(2026, time.June, 20), dp.Selected)
			require.Equal(t, event.Focusable(dp), w.Canvas().Focused())
			assert.Same(t, cell, dp.AccessibleActiveDescendant())
			assert.True(t, cell.AccessibleState().Has(core.StateFocused|core.StateSelected))

			dp.TypedKey(&event.KeyEvent{Name: event.KeyRight})
			assert.Same(t, dayCellFor(t, dp, 21), dp.AccessibleActiveDescendant())
		})
	}

	dp.OnChanged = func(time.Time) { w.Canvas().Unfocus() }
	test.Tap(dayCellFor(t, dp, 22))
	assert.Nil(t, w.Canvas().Focused(), "the picker took the focus back from OnChanged")
}

// A phone shows an on-screen keyboard for a focused widget unless it says that
// it takes no text. The month and year has the focus after Space (#2121).
func TestDatePicker_NoSoftKeyboard(t *testing.T) {
	dp, r, w := yearPicker(t, day(2026, time.June, 15))
	// The list opens with the focus on the picker, and closes with it on the
	// button.
	for _, focus := range []event.Focusable{dp, r.monthBtn} {
		open := focus == event.Focusable(dp)
		w.Canvas().Focus(r.monthBtn)
		w.Canvas().Focused().TypedKey(&event.KeyEvent{Name: event.KeySpace})
		require.Equal(t, open, dp.years)
		require.Equal(t, focus, w.Canvas().Focused())
		k, ok := w.Canvas().Focused().(interface{ NoSoftKeyboard() bool })
		require.True(t, ok, "%T", w.Canvas().Focused())
		assert.True(t, k.NoSoftKeyboard())
	}
}
