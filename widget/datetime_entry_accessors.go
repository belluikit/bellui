package widget

import (
	"time"

	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/lang"
)

// Selected is the moment that is selected, or the zero time. While the text is not a
// moment within the limits it stays the last one that was.
//
// Since: 2.0
func (e *DateTimeEntry) Selected() time.Time {
	own.Check()
	return e.selected
}

// SetSelected selects a moment, shows it in the user's format and reports it when it is
// another one. The zero time selects none and empties the entry.
//
// Since: 2.0
func (e *DateTimeEntry) SetSelected(t time.Time) {
	own.Check()
	old := e.selected
	e.setSelected(t, false)
	if !t.Equal(old) {
		e.fireChanged()
	}
}

// SetSelectedSilently selects a moment as [DateTimeEntry.SetSelected] does, and reports
// nothing.
//
// Since: 2.0
func (e *DateTimeEntry) SetSelectedSilently(t time.Time) {
	own.Check()
	e.setSelected(t, true)
}

func (e *DateTimeEntry) setSelected(t time.Time, silent bool) {
	text := ""
	if !t.IsZero() {
		text = lang.FormatDateTime(t)
	}
	e.selected = t // before the text, which otherwise selects what it says
	e.setText(text, silent, silent)
}

// SetDateTime is [DateTimeEntry.SetSelected].
func (e *DateTimeEntry) SetDateTime(t time.Time) { e.SetSelected(t) }

// SetDateTimeSilently is [DateTimeEntry.SetSelectedSilently].
//
// Since: 1.18
func (e *DateTimeEntry) SetDateTimeSilently(t time.Time) { e.SetSelectedSilently(t) }

// OnChanged is the handler [DateTimeEntry.SetOnChanged] set, or nil.
//
// Since: 2.0
func (e *DateTimeEntry) OnChanged() func(time.Time) {
	own.Check()
	return e.onChanged
}

// SetOnChanged sets the one function to call with the moment when another one is
// selected, in place of the one it
// had. It belongs to whoever makes the widget; other code uses
// [DateTimeEntry.AddChangedListener]. For the text, use those of
// the Entry in it.
//
// Since: 2.0
func (e *DateTimeEntry) SetOnChanged(handler func(time.Time)) {
	own.Check()
	e.onChanged = handler
}

// AddChangedListener adds a function to call with the moment when another one is
// selected, after the handler
// and the listeners added before. The function it returns removes it.
//
// Since: 2.0
func (e *DateTimeEntry) AddChangedListener(listener func(time.Time)) (remove func()) {
	own.Check()
	return e.changedListeners.Add(listener)
}

func (e *DateTimeEntry) fireChanged() {
	if e.onChanged != nil {
		e.onChanged(e.selected)
	}
	e.changedListeners.Each(func(f func(time.Time)) { f(e.selected) })
}

// Min is the earliest date the user can pick, or the zero time for no limit.
//
// Since: 2.0
func (e *DateTimeEntry) Min() time.Time {
	own.Check()
	return e.min
}

// SetMin sets the earliest date the user can pick, as [DatePicker.SetMin] describes. Only
// the date counts, not the time of day. A typed date past it is an error. The zero time
// sets no limit on a typed date; the calendar then offers 1900 to 2100. A calendar that
// is open keeps the limits it has.
//
// Since: 2.0
func (e *DateTimeEntry) SetMin(date time.Time) {
	own.Check()
	if sameTime(e.min, date) {
		return
	}
	e.min = date
	e.limitsChanged()
}

// Max is the latest date the user can pick, or the zero time for no limit.
//
// Since: 2.0
func (e *DateTimeEntry) Max() time.Time {
	own.Check()
	return e.max
}

// SetMax sets the latest date the user can pick, as [DatePicker.SetMax] describes. Only
// the date counts, not the time of day. A typed date past it is an error. The zero time
// sets no limit on a typed date; the calendar then offers 1900 to 2100. A calendar that
// is open keeps the limits it has.
//
// Since: 2.0
func (e *DateTimeEntry) SetMax(date time.Time) {
	own.Check()
	if sameTime(e.max, date) {
		return
	}
	e.max = date
	e.limitsChanged()
}

// Use24Hour is whether the picker has a 24-hour clock.
//
// Since: 2.0
func (e *DateTimeEntry) Use24Hour() bool {
	own.Check()
	return e.use24Hour
}

// SetUse24Hour sets whether the picker has a 24-hour clock. It starts as the user's
// language has it. The text always has that form. A picker that is open stays as it is.
//
// Since: 2.0
func (e *DateTimeEntry) SetUse24Hour(use bool) {
	own.Check()
	if e.use24Hour == use {
		return
	}
	e.use24Hour = use
}
