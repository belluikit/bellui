package widget

import (
	"testing"
	"time"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/test"
	"github.com/stretchr/testify/assert"
)

func TestDatePicker_Create(t *testing.T) {
	test.NewTempApp(t)
	sel := time.Date(2025, 6, 15, 0, 0, 0, 0, time.UTC)
	dp := NewDatePicker(sel, nil)
	assert.Equal(t, sel, dp.selected)
	assert.False(t, dp.viewing.IsZero())
}

func TestDatePicker_ZeroTime(t *testing.T) {
	test.NewTempApp(t)
	dp := NewDatePicker(time.Time{}, nil)
	assert.False(t, dp.viewing.IsZero(), "viewing should default to now when zero time given")
}

func TestDatePicker_MinSize(t *testing.T) {
	test.NewTempApp(t)
	dp := NewDatePicker(time.Now(), nil)
	min := dp.MinSize()
	assert.Greater(t, min.Width, float32(0))
	assert.Greater(t, min.Height, float32(0))
}

func TestDatePicker_Renderer(t *testing.T) {
	test.NewTempApp(t)
	dp := NewDatePicker(time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), nil)
	r := test.TempWidgetRenderer(t, dp)
	assert.NotNil(t, r)
	assert.Greater(t, len(r.Objects()), 0)
}

func TestDatePicker_MonthNavigation(t *testing.T) {
	test.NewTempApp(t)
	dp := NewDatePicker(time.Date(2025, 6, 15, 0, 0, 0, 0, time.UTC), nil)
	r := test.TempWidgetRenderer(t, dp).(*datePickerRenderer)
	assert.Equal(t, time.June, dp.viewing.Month())

	test.Tap(r.nextBtn)
	assert.Equal(t, time.July, dp.viewing.Month())

	test.Tap(r.prevBtn)
	test.Tap(r.prevBtn)
	assert.Equal(t, time.May, dp.viewing.Month())
}

// From every day of three years, one of them a leap year, the month buttons and
// Page Up/Down go one month, never zero or two (#1964).
func TestDatePicker_MonthStepFromEveryDay(t *testing.T) {
	test.NewTempApp(t)
	dp := NewDatePicker(time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC), nil)
	r := test.TempWidgetRenderer(t, dp).(*datePickerRenderer)
	dp.FocusGained()

	steps := []struct {
		name   string
		months int
		step   func()
	}{
		{"previous button", -1, func() { test.Tap(r.prevBtn) }},
		{"next button", 1, func() { test.Tap(r.nextBtn) }},
		{"Page Up", -1, func() { dp.TypedKey(&event.KeyEvent{Name: event.KeyPageUp}) }},
		{"Page Down", 1, func() { dp.TypedKey(&event.KeyEvent{Name: event.KeyPageDown}) }},
	}
	days := 0
	for day := dp.selected; day.Year() < 2026; day = day.AddDate(0, 0, 1) {
		days++
		first := time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, time.UTC)
		for _, s := range steps {
			dp.viewing, dp.cursor = day, day
			s.step()
			want := first.AddDate(0, s.months, 0) // the 1st is in every month
			if dp.viewing.Year() != want.Year() || dp.viewing.Month() != want.Month() {
				t.Fatalf("%s from %s shows %s, want %s", s.name,
					day.Format(time.DateOnly), dp.viewing.Format("2006-01"), want.Format("2006-01"))
			}
			assert.Equal(t, lang.FormatMonthYear(want), r.monthBtn.text)
		}
	}
	assert.Equal(t, 365+366+365, days)
}

// Page Up and Page Down keep the day, or take the last one of a shorter month.
func TestDatePicker_PageKeysKeepTheDay(t *testing.T) {
	test.NewTempApp(t)
	date := func(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }
	for _, tt := range []struct {
		from time.Time
		key  event.KeyName
		want time.Time
	}{
		{date(2025, 3, 31), event.KeyPageUp, date(2025, 2, 28)},
		{date(2024, 3, 31), event.KeyPageUp, date(2024, 2, 29)}, // leap year
		{date(2025, 1, 29), event.KeyPageDown, date(2025, 2, 28)},
		{date(2024, 1, 29), event.KeyPageDown, date(2024, 2, 29)},
		{date(2025, 5, 31), event.KeyPageDown, date(2025, 6, 30)},
		{date(2025, 1, 31), event.KeyPageUp, date(2024, 12, 31)},
		{date(2025, 12, 31), event.KeyPageDown, date(2026, 1, 31)},
		{date(2025, 6, 15), event.KeyPageDown, date(2025, 7, 15)},
	} {
		var picked time.Time
		dp := NewDatePicker(tt.from, func(d time.Time) { picked = d })
		dp.FocusGained()
		dp.TypedKey(&event.KeyEvent{Name: tt.key})
		dp.TypedKey(&event.KeyEvent{Name: event.KeyReturn})
		assert.Equal(t, tt.want, picked, "%s from %s", tt.key, tt.from.Format(time.DateOnly))
	}
}

// dayCellFor returns the realized cell widget for the given day of the
// picker's viewing month.
func dayCellFor(t *testing.T, dp *DatePicker, day int) *dateDayCell {
	t.Helper()
	r, ok := test.TempWidgetRenderer(t, dp).(*datePickerRenderer)
	if !ok {
		t.Fatal("unexpected renderer type")
	}
	dp.Refresh()

	firstOfMonth := time.Date(dp.viewing.Year(), dp.viewing.Month(), 1, 0, 0, 0, 0, dp.viewing.Location())
	idx := lang.WeekdayOffset(firstOfMonth) + day - 1
	if idx < 0 || idx >= len(r.dayCells) {
		t.Fatalf("day %d out of grid range", day)
	}
	return r.dayCells[idx]
}

func TestDatePicker_DaySelection(t *testing.T) {
	test.NewTempApp(t)
	var received time.Time
	dp := NewDatePicker(time.Date(2025, 6, 15, 0, 0, 0, 0, time.UTC), func(d time.Time) {
		received = d
	})
	dp.Resize(dp.MinSize())

	// Day cells are real tappable widgets (pre-rebrand tracker #521); tap June 20 directly.
	cell := dayCellFor(t, dp, 20)
	assert.Equal(t, 20, cell.day)
	cell.Tapped(&event.PointEvent{})

	assert.Equal(t, 20, received.Day())
	assert.Equal(t, time.June, received.Month())
	assert.Equal(t, 2025, received.Year())
}

func TestDatePicker_BlankCellsInert(t *testing.T) {
	test.NewTempApp(t)
	called := false
	dp := NewDatePicker(time.Date(2025, 6, 15, 0, 0, 0, 0, time.UTC), func(d time.Time) {
		called = true
	})
	dp.Resize(dp.MinSize())

	r, _ := test.TempWidgetRenderer(t, dp).(*datePickerRenderer)
	dp.Refresh()

	// The last grid cell is past June's end: hidden and inert.
	blank := r.dayCells[len(r.dayCells)-1]
	assert.Equal(t, 0, blank.day)
	assert.False(t, blank.Visible())
	blank.Tapped(&event.PointEvent{})
	assert.False(t, called)
}

func TestDateDayCell_Accessible(t *testing.T) {
	test.NewTempApp(t)
	dp := NewDatePicker(time.Date(2025, 6, 15, 0, 0, 0, 0, time.UTC), nil)
	dp.Resize(dp.MinSize())

	sel := dayCellFor(t, dp, 15)
	assert.Equal(t, core.RoleButton, sel.AccessibleRole())
	assert.NotEmpty(t, sel.AccessibleLabel())
	assert.True(t, sel.AccessibleState().Has(core.StateSelected))

	other := dayCellFor(t, dp, 20)
	assert.False(t, other.AccessibleState().Has(core.StateSelected))

	// Activating via the accessibility action selects the day.
	other.PerformAccessibleAction(core.ActionPress)
	assert.Equal(t, 20, dp.selected.Day())
	assert.True(t, other.AccessibleState().Has(core.StateSelected))
	assert.False(t, sel.AccessibleState().Has(core.StateSelected))
}

func TestDatePicker_KeyboardNavigation(t *testing.T) {
	test.NewTempApp(t)
	var received time.Time
	dp := NewDatePicker(time.Date(2025, 6, 15, 0, 0, 0, 0, time.UTC), func(d time.Time) {
		received = d
	})
	dp.Resize(dp.MinSize())

	dp.FocusGained()
	assert.True(t, dp.focused)
	assert.Equal(t, 15, dp.cursor.Day(), "cursor starts on the selected day")

	dp.TypedKey(&event.KeyEvent{Name: event.KeyRight})
	assert.Equal(t, 16, dp.cursor.Day())

	dp.TypedKey(&event.KeyEvent{Name: event.KeyDown})
	assert.Equal(t, 23, dp.cursor.Day())

	dp.TypedKey(&event.KeyEvent{Name: event.KeyUp})
	dp.TypedKey(&event.KeyEvent{Name: event.KeyLeft})
	assert.Equal(t, 15, dp.cursor.Day())

	// Crossing the month boundary flips the viewing month.
	dp.TypedKey(&event.KeyEvent{Name: event.KeyDown})
	dp.TypedKey(&event.KeyEvent{Name: event.KeyDown})
	dp.TypedKey(&event.KeyEvent{Name: event.KeyDown})
	assert.Equal(t, time.July, dp.cursor.Month())
	assert.Equal(t, time.July, dp.viewing.Month())

	// PageUp returns to June; Enter selects the cursor day.
	dp.TypedKey(&event.KeyEvent{Name: event.KeyPageUp})
	assert.Equal(t, time.June, dp.viewing.Month())
	dp.TypedKey(&event.KeyEvent{Name: event.KeyReturn})
	assert.Equal(t, dp.cursor.Day(), received.Day())
	assert.Equal(t, time.June, received.Month())
	assert.Equal(t, dp.selected.Day(), received.Day())
}

func TestDatePicker_KeyboardHomeEnd(t *testing.T) {
	test.NewTempApp(t)
	lang.SetLocaleForTests(t, "en-US")
	dp := NewDatePicker(time.Date(2025, 6, 18, 0, 0, 0, 0, time.UTC), nil) // a Wednesday
	dp.FocusGained()

	dp.TypedKey(&event.KeyEvent{Name: event.KeyHome})
	assert.Equal(t, 0, lang.WeekdayOffset(dp.cursor), "Home moves to the first day of the week")

	dp.TypedKey(&event.KeyEvent{Name: event.KeyEnd})
	assert.Equal(t, 6, lang.WeekdayOffset(dp.cursor), "End moves to the last day of the week")
}

func TestDatePicker_FocusStateOnCell(t *testing.T) {
	test.NewTempApp(t)
	dp := NewDatePicker(time.Date(2025, 6, 15, 0, 0, 0, 0, time.UTC), nil)
	dp.Resize(dp.MinSize())

	dp.FocusGained()
	cell := dayCellFor(t, dp, 15)
	assert.True(t, cell.focused)
	assert.True(t, cell.AccessibleState().Has(core.StateFocused))

	dp.TypedKey(&event.KeyEvent{Name: event.KeyRight})
	assert.False(t, dayCellFor(t, dp, 15).focused)
	assert.True(t, dayCellFor(t, dp, 16).AccessibleState().Has(core.StateFocused))

	dp.FocusLost()
	assert.False(t, dayCellFor(t, dp, 16).focused)
}

func TestDatePicker_DaysInMonth(t *testing.T) {
	assert.Equal(t, 28, daysIn(time.February, 2025))
	assert.Equal(t, 29, daysIn(time.February, 2024)) // leap year
	assert.Equal(t, 31, daysIn(time.January, 2025))
	assert.Equal(t, 30, daysIn(time.April, 2025))
}
