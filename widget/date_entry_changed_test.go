package widget

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/test"
)

// pacific stands in for the app's zone in the #2000 tests, so they do not
// depend on the zone of the machine that runs them.
var pacific = time.FixedZone("PST", -8*60*60)

// inZone makes loc the app's zone (time.Local) for the test.
func inZone(t *testing.T, loc *time.Location) {
	t.Helper()
	old := time.Local
	time.Local = loc
	t.Cleanup(func() { time.Local = old })
}

// changes records each value an entry reports through OnChanged.
type changes []time.Time

func (c *changes) add(t time.Time) { *c = append(*c, t) }

// assertOnly asserts that exactly one change was reported, at the moment want
// and in want's zone (Equal alone would accept the same moment in UTC).
func (c changes) assertOnly(t *testing.T, want time.Time, msg string) {
	t.Helper()
	require.Len(t, c, 1, msg)
	assert.True(t, c[0].Equal(want), "%s: got %v, want %v", msg, c[0], want)
	assert.Equal(t, want.Location(), c[0].Location(), msg)
}

// pickInDatePopUp opens the entry's calendar, picks sel and presses OK.
func pickInDatePopUp(t *testing.T, e *DateEntry, sel time.Time) {
	t.Helper()
	w := test.NewTempWindow(t, e)
	e.showCalendarPopup(w.Canvas())
	require.NotNil(t, e.popUp)
	objs := e.popUp.content.(*bellui.Container).Objects()
	objs[0].(*DatePicker).selected = sel
	test.Tap(objs[1].(*bellui.Container).Objects()[2].(*Button)) // OK
}

// pickInDateTimePopUp opens the entry's picker, picks sel and presses OK.
func pickInDateTimePopUp(t *testing.T, e *DateTimeEntry, sel time.Time) {
	t.Helper()
	w := test.NewTempWindow(t, e)
	e.showPickerPopup(w.Canvas())
	require.NotNil(t, e.popUp)
	objs := e.popUp.content.(*bellui.Container).Objects()
	objs[0].(*DateTimePicker).selected = sel
	test.Tap(objs[1].(*bellui.Container).Objects()[2].(*Button)) // OK
}

func TestDateEntry_TypedDateIsInTheAppsZone(t *testing.T) {
	test.NewTempApp(t)
	lang.SetLocaleForTests(t, "en-US")
	inZone(t, pacific)
	var got changes
	e := NewDateEntry()
	e.OnChanged = got.add

	e.SetText("12/03/1986")
	got.assertOnly(t, time.Date(1986, time.December, 3, 0, 0, 0, 0, pacific), "typed date")
	assert.Equal(t, pacific, e.Selected.Location())
}

func TestDateTimeEntry_TypedTimeIsInTheAppsZone(t *testing.T) {
	test.NewTempApp(t)
	lang.SetLocaleForTests(t, "en-US")
	inZone(t, pacific)
	var got changes
	e := NewDateTimeEntry()
	e.OnChanged = got.add

	e.SetText("12/03/1986 4:06 PM")
	got.assertOnly(t, time.Date(1986, time.December, 3, 16, 6, 0, 0, pacific), "typed date and time")
}

// An app that keeps its dates in a zone of its own gets typed text back in
// that zone, not in the machine's.
func TestDateTimeEntry_TypedTimeKeepsTheSelectedZone(t *testing.T) {
	test.NewTempApp(t)
	lang.SetLocaleForTests(t, "en-US")
	inZone(t, pacific)
	tokyo := time.FixedZone("JST", 9*60*60)
	var got changes
	e := NewDateTimeEntry()
	e.SetDateTimeSilently(time.Date(2020, time.May, 1, 9, 0, 0, 0, tokyo))
	e.OnChanged = got.add

	e.SetText("12/03/1986 4:06 PM")
	got.assertOnly(t, time.Date(1986, time.December, 3, 16, 6, 0, 0, tokyo), "typed date and time")
}

func TestDateTimeEntry_PopUpReportsThePickedMoment(t *testing.T) {
	for name, sel := range map[string]time.Time{
		"app's zone, whole minute": time.Date(1986, time.December, 3, 16, 6, 0, 0, pacific),
		"app's zone, with seconds": time.Date(1986, time.December, 3, 16, 6, 27, 123456789, pacific),
		// This one parses back from the field's text unchanged, which used to
		// skip OnChanged altogether.
		"UTC, whole minute": time.Date(1986, time.December, 3, 16, 6, 0, 0, time.UTC),
	} {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			lang.SetLocaleForTests(t, "en-US")
			inZone(t, pacific)
			var got changes
			e := NewDateTimeEntry()
			e.Min, e.Max = day(1950, time.January, 1), day(2030, time.December, 31)
			e.OnChanged = got.add

			pickInDateTimePopUp(t, e, sel)
			assert.Equal(t, "12/03/1986 4:06 PM", e.Text)
			got.assertOnly(t, sel, "OK in the pop-up")
			assert.True(t, e.Selected.Equal(sel), "Selected: got %v, want %v", e.Selected, sel)
		})
	}
}

func TestDateEntry_PopUpReportsThePickedDay(t *testing.T) {
	for name, sel := range map[string]time.Time{
		"app's zone":         time.Date(1986, time.December, 3, 0, 0, 0, 0, pacific),
		"UTC, parses back":   time.Date(1986, time.December, 3, 0, 0, 0, 0, time.UTC),
		"with a time of day": time.Date(1986, time.December, 3, 16, 6, 27, 0, pacific),
	} {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			lang.SetLocaleForTests(t, "en-US")
			inZone(t, pacific)
			var got changes
			e := NewDateEntry()
			e.OnChanged = got.add

			pickInDatePopUp(t, e, sel)
			assert.Equal(t, "12/03/1986", e.Text)
			got.assertOnly(t, sel, "OK in the pop-up")
		})
	}
}

func TestDateEntry_PopUpOKWithoutAChangeReportsNothing(t *testing.T) {
	test.NewTempApp(t)
	lang.SetLocaleForTests(t, "en-US")
	inZone(t, pacific)
	var got changes
	e := NewDateEntry()
	sel := time.Date(1986, time.December, 3, 0, 0, 0, 0, pacific)
	e.SetDateSilently(sel)
	e.OnChanged = got.add

	pickInDatePopUp(t, e, sel)
	assert.Empty(t, got, "OK on the date already chosen")
}

func TestDateTimeEntry_PopUpOKWithoutAChangeReportsNothing(t *testing.T) {
	test.NewTempApp(t)
	lang.SetLocaleForTests(t, "en-US")
	inZone(t, pacific)
	var got changes
	e := NewDateTimeEntry()
	sel := time.Date(1986, time.December, 3, 16, 6, 27, 0, pacific)
	e.SetDateTimeSilently(sel)
	e.OnChanged = got.add

	pickInDateTimePopUp(t, e, sel)
	assert.Empty(t, got, "OK on the moment already chosen")
	assert.True(t, e.Selected.Equal(sel), "Selected lost its seconds: %v", e.Selected)
}

// SetDate reports a change and SetDateSilently does not, as every other
// plain setter in the toolkit does.
func TestDateEntry_SetDateReportsAndSilentlyDoesNot(t *testing.T) {
	test.NewTempApp(t)
	lang.SetLocaleForTests(t, "en-US")
	inZone(t, pacific)
	var got changes
	e := NewDateEntry()
	e.OnChanged = got.add

	first := time.Date(1986, time.December, 3, 0, 0, 0, 0, time.UTC)
	e.SetDateSilently(first)
	assert.Empty(t, got, "SetDateSilently")
	assert.Equal(t, first, e.Selected)

	second := time.Date(1986, time.December, 4, 0, 0, 0, 0, time.UTC)
	e.SetDate(second)
	got.assertOnly(t, second, "SetDate")

	e.SetDate(second)
	assert.Len(t, got, 1, "SetDate to the same date")
}

func TestDateTimeEntry_SetDateTimeReportsAndSilentlyDoesNot(t *testing.T) {
	test.NewTempApp(t)
	lang.SetLocaleForTests(t, "en-US")
	inZone(t, pacific)
	var got changes
	e := NewDateTimeEntry()
	e.OnChanged = got.add

	first := time.Date(1986, time.December, 3, 16, 6, 0, 0, time.UTC)
	e.SetDateTimeSilently(first)
	assert.Empty(t, got, "SetDateTimeSilently")
	assert.Equal(t, first, e.Selected)

	second := time.Date(1986, time.December, 3, 16, 6, 30, 0, pacific)
	e.SetDateTime(second)
	got.assertOnly(t, second, "SetDateTime")
	assert.Equal(t, second, e.Selected, "the text dropped the seconds from Selected")
}

// The limits are dates in the app's zone; a typed date on the earliest or the
// latest one is in range, a day past either is not.
func TestDateTimeEntry_LimitsCompareInTheAppsZone(t *testing.T) {
	test.NewTempApp(t)
	lang.SetLocaleForTests(t, "en-US")
	inZone(t, pacific)
	var got changes
	e := NewDateTimeEntry()
	e.Min = time.Date(1950, time.January, 1, 0, 0, 0, 0, pacific)
	e.Max = time.Date(2030, time.December, 31, 0, 0, 0, 0, pacific)
	e.OnChanged = got.add

	for text, ok := range map[string]bool{
		"12/31/1949 11:59 PM": false,
		"01/01/1950 12:00 AM": true,
		"12/31/2030 11:59 PM": true,
		"01/01/2031 12:00 AM": false,
	} {
		e.SetText(text)
		if ok {
			assert.NoError(t, e.Validate(), text)
		} else {
			assert.Error(t, e.Validate(), text)
		}
	}
	assert.Len(t, got, 2, "one report per date in range")
}

// A pick that changes the value but not the text still reports. The field
// already shows "12/03/1986 4:06 PM" for 4:06 PM UTC; picking 4:06 PM Pacific
// leaves the text as it is, so no validation runs to report it.
func TestDateTimeEntry_PopUpReportsAChangeTheTextDoesNotShow(t *testing.T) {
	test.NewTempApp(t)
	lang.SetLocaleForTests(t, "en-US")
	inZone(t, pacific)
	var got changes
	e := NewDateTimeEntry()
	e.SetDateTimeSilently(time.Date(1986, time.December, 3, 16, 6, 0, 0, time.UTC))
	e.OnChanged = got.add

	sel := time.Date(1986, time.December, 3, 16, 6, 0, 0, pacific)
	pickInDateTimePopUp(t, e, sel)
	assert.Equal(t, "12/03/1986 4:06 PM", e.Text)
	got.assertOnly(t, sel, "OK in the pop-up")
}
