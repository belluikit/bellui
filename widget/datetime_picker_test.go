package widget

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/test"
)

// The combined picker merges date and time changes so that adjusting one
// component never discards the other (pre-rebrand tracker #291).

func TestDateTimePicker_DateChangePreservesTime(t *testing.T) {
	test.NewTempApp(t)
	base := time.Date(2024, time.March, 15, 9, 30, 0, 0, time.UTC)
	var got time.Time
	dt := NewDateTimePicker(base, true, func(tm time.Time) { got = tm })

	// The date child reports a new day; the time-of-day must be preserved.
	dt.datePicker.onChanged(time.Date(2025, time.July, 20, 0, 0, 0, 0, time.UTC))

	assert.Equal(t, 2025, dt.selected.Year())
	assert.Equal(t, time.July, dt.selected.Month())
	assert.Equal(t, 20, dt.selected.Day())
	assert.Equal(t, 9, dt.selected.Hour(), "hour preserved across a date change")
	assert.Equal(t, 30, dt.selected.Minute(), "minute preserved across a date change")
	assert.Equal(t, dt.selected, got, "OnChanged receives the merged value")
}

func TestDateTimePicker_TimeChangePreservesDate(t *testing.T) {
	test.NewTempApp(t)
	base := time.Date(2024, time.March, 15, 9, 30, 0, 0, time.UTC)
	var got time.Time
	dt := NewDateTimePicker(base, true, func(tm time.Time) { got = tm })

	// The time child reports a new H:M; the calendar date must be preserved.
	dt.timePicker.onChanged(14, 45)

	assert.Equal(t, 2024, dt.selected.Year(), "year preserved across a time change")
	assert.Equal(t, time.March, dt.selected.Month(), "month preserved across a time change")
	assert.Equal(t, 15, dt.selected.Day(), "day preserved across a time change")
	assert.Equal(t, 14, dt.selected.Hour())
	assert.Equal(t, 45, dt.selected.Minute())
	assert.Equal(t, dt.selected, got)
}

func TestDateTimePicker_RendererTabs(t *testing.T) {
	test.NewTempApp(t)
	dt := NewDateTimePicker(time.Now(), true, nil)
	// CreateRenderer wires the Date/Time tab toggle and hides the time pane
	// initially; exercise it so the render path is covered.
	assert.NotPanics(t, func() { test.TempWidgetRenderer(t, dt) })
	assert.True(t, dt.datePicker.Visible())
	assert.False(t, dt.timePicker.Visible(), "time pane starts hidden behind the Date tab")
}
