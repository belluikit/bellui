package widget

import (
	"math"

	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/internal/own"
)

// AllowFloat is whether the number can have decimals.
//
// Since: 2.0
func (e *NumericEntry) AllowFloat() bool {
	own.Check()
	return e.allowFloat
}

// SetAllowFloat sets whether the number can have decimals. A number with some is
// kept, as an error.
//
// Since: 2.0
func (e *NumericEntry) SetAllowFloat(allow bool) {
	own.Check()
	if e.allowFloat == allow {
		return
	}
	e.allowFloat = allow
	e.Validate()
}

// AllowNegative is whether a minus sign can be typed.
//
// Since: 2.0
func (e *NumericEntry) AllowNegative() bool {
	own.Check()
	return e.allowNegative
}

// SetAllowNegative sets whether a minus sign can be typed. A number that has one is
// kept.
//
// Since: 2.0
func (e *NumericEntry) SetAllowNegative(allow bool) {
	own.Check()
	if e.allowNegative == allow {
		return
	}
	e.allowNegative = allow
}

// LocaleFormat is whether the number is written as in the user's language.
//
// Since: 2.0
func (e *NumericEntry) LocaleFormat() bool {
	own.Check()
	return e.localeFormat
}

// SetLocaleFormat sets whether the number is written as in the user's language, such
// as 1.234,5 in German. Otherwise a point is before the decimals and nothing between
// the thousands. A number that is there is written anew, and not reported.
//
// Since: 2.0
func (e *NumericEntry) SetLocaleFormat(locale bool) {
	own.Check()
	if e.localeFormat == locale {
		return
	}
	v, err := e.parse(e.Text())
	e.localeFormat = locale
	if err == nil {
		e.SetTextSilently(e.format(v))
	}
	e.Validate()
}

// Min is the smallest value allowed, or -Inf.
//
// Since: 2.0
func (e *NumericEntry) Min() float64 {
	own.Check()
	if e.min == nil {
		return math.Inf(-1)
	}
	return *e.min
}

// SetMin sets the smallest value allowed. With math.Inf(-1) there is none. A smaller
// number can still be typed, and shows as an error.
//
// Since: 2.0
func (e *NumericEntry) SetMin(value float64) { e.SetBounds(value, e.Max()) }

// Max is the largest value allowed, or +Inf.
//
// Since: 2.0
func (e *NumericEntry) Max() float64 {
	own.Check()
	if e.max == nil {
		return math.Inf(1)
	}
	return *e.max
}

// SetMax sets the largest value allowed. With math.Inf(1) there is none. A larger
// number can still be typed, and shows as an error.
//
// Since: 2.0
func (e *NumericEntry) SetMax(value float64) { e.SetBounds(e.Min(), value) }

// OnValueChanged is the handler [NumericEntry.SetOnValueChanged] set, or nil.
//
// Since: 2.0
func (e *NumericEntry) OnValueChanged() func(float64) {
	own.Check()
	return e.onValueChanged
}

// SetOnValueChanged sets the one function to call with the value when the text changes to
// a valid number, in place of the one it
// had. It belongs to whoever makes the widget; other code uses
// [NumericEntry.AddValueChangedListener].
//
// Since: 2.0
func (e *NumericEntry) SetOnValueChanged(handler func(float64)) {
	own.Check()
	e.onValueChanged = handler
}

// AddValueChangedListener adds a function to call with the value when the text changes to
// a valid number, after the handler
// and the listeners added before. The function it returns removes it.
//
// Since: 2.0
func (e *NumericEntry) AddValueChangedListener(listener func(float64)) (remove func()) {
	own.Check()
	return e.valueChangedListeners.Add(listener)
}

func (e *NumericEntry) fireValueChanged(v float64) {
	if e.onValueChanged != nil {
		e.onValueChanged(v)
	}
	e.valueChangedListeners.Each(func(f func(float64)) { f(v) })
}

// OnTypedKey is the function [NumericEntry.SetOnTypedKey] set, or nil.
//
// Since: 2.0
func (e *NumericEntry) OnTypedKey() func(*event.KeyEvent) bool {
	own.Check()
	return e.onTypedKey
}

// SetOnTypedKey sets the function that gets each key before the entry does. It returns
// whether it used the key, and the entry then doesn't.
//
// Since: 2.0
func (e *NumericEntry) SetOnTypedKey(handler func(*event.KeyEvent) bool) {
	own.Check()
	e.onTypedKey = handler
}
