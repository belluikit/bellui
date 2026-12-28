package widget

import (
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/theme"
)

// DateTimeEntry is an Entry that accepts locale-formatted date+time values
// with an optional picker popup triggered by an action button.
//
// Since: 1.0
type DateTimeEntry struct {
	Entry

	// Selected is the currently selected date and time.
	Selected time.Time
	// OnChanged is called when the selected datetime changes.
	OnChanged func(time.Time) `json:"-"`
	// Use24Hour controls 12h/24h mode for the time picker popup.
	// Set automatically from the locale by NewDateTimeEntry.
	Use24Hour bool

	// Min is the earliest date the user can pick, and Max the latest, as
	// [DateEntry.Min] describes them. Only the date counts, not the time of
	// day.
	//
	// Since: 1.18
	Min time.Time
	// Max is the latest date the user can pick; see Min.
	//
	// Since: 1.18
	Max time.Time

	popUp   *PopUp
	popUpAt geo.Position // where the entry last placed it; see placePopUp
}

// NewDateTimeEntry creates a new DateTimeEntry with a picker action button.
// The 12h/24h mode is auto-detected from the current locale. Use the
// DateTimeEntry.OnChanged field (not Entry.OnChanged) to receive parsed values.
//
// Since: 1.0
func NewDateTimeEntry() *DateTimeEntry {
	e := &DateTimeEntry{
		Use24Hour: lang.Prefers24HourClock(),
	}
	e.PlaceHolder = lang.DateTimePatternHint()
	e.ValidateWithBorder = true
	e.Validator = e.validate
	e.ExtendBaseWidget(e)
	return e
}

// CreateRenderer returns a new renderer for this datetime entry.
func (e *DateTimeEntry) CreateRenderer() core.WidgetRenderer {
	e.ExtendBaseWidget(e)
	if e.ActionItem == nil {
		e.ActionItem = e.setupPickerButton()
	}
	return e.Entry.CreateRenderer()
}

// Enable enables the entry and its action button.
func (e *DateTimeEntry) Enable() {
	if e.ActionItem != nil {
		e.ActionItem.(core.Disableable).Enable()
	}
	e.Entry.Enable()
}

// Disable disables the entry and its action button.
func (e *DateTimeEntry) Disable() {
	if e.ActionItem != nil {
		e.ActionItem.(core.Disableable).Disable()
	}
	e.Entry.Disable()
}

// Move repositions the entry, and any open popup with it.
func (e *DateTimeEntry) Move(pos geo.Position) {
	e.Entry.Move(pos)
	e.placePopUp()
}

// Resize resizes the entry, and moves any open popup that it moved.
func (e *DateTimeEntry) Resize(size geo.Size) {
	e.Entry.Resize(size)
	e.placePopUp()
}

// SetDateTime selects t and shows it in the locale's date and time format.
// When t is not the moment already selected, it calls OnChanged with t. The
// pop-up's OK uses it too.
func (e *DateTimeEntry) SetDateTime(t time.Time) {
	old := e.Selected
	e.SetDateTimeSilently(t)
	if !t.Equal(old) && e.OnChanged != nil {
		e.OnChanged(t)
	}
}

// SetDateTimeSilently selects t and shows it, as SetDateTime does, without
// calling OnChanged.
//
// Since: 1.18
func (e *DateTimeEntry) SetDateTimeSilently(t time.Time) {
	e.Selected = t
	e.SetText(lang.FormatDateTime(t))
}

// DateTime parses the current text and returns the datetime, or an error.
func (e *DateTimeEntry) DateTime() (time.Time, error) {
	if e.Text == "" {
		return time.Time{}, fmt.Errorf("empty")
	}
	return lang.ParseDateTime(e.Text)
}

// MinSize returns the minimum size.
func (e *DateTimeEntry) MinSize() geo.Size {
	e.ExtendBaseWidget(e)
	return e.Entry.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (e *DateTimeEntry) HeightForWidth(width float32) float32 {
	e.ExtendBaseWidget(e)
	return e.Entry.HeightForWidth(width)
}

// TypedRune filters characters that cannot appear in a datetime string.
// Lowercase AM/PM letters are accepted and uppercased during validation.
func (e *DateTimeEntry) TypedRune(r rune) {
	if unicode.IsDigit(r) || isDateTimeSeparator(r) {
		e.Entry.TypedRune(r)
		return
	}
	// Accept AM/PM letters — uppercase them for Go's time.Parse.
	if r == 'A' || r == 'P' || r == 'M' || r == 'a' || r == 'p' || r == 'm' {
		e.Entry.TypedRune(unicode.ToUpper(r))
		return
	}
}

// TypedShortcut intercepts paste to filter invalid characters.
func (e *DateTimeEntry) TypedShortcut(s core.Shortcut) {
	if paste, ok := s.(*bellui.ShortcutPaste); ok {
		content := paste.Clipboard.Content()
		filtered := filterDateTimeChars(content)
		if filtered == "" {
			return
		}
		paste.Clipboard.SetContent(filtered)
		e.Entry.TypedShortcut(paste)
		paste.Clipboard.SetContent(content)
		return
	}
	e.Entry.TypedShortcut(s)
}

func (e *DateTimeEntry) validate(s string) error {
	if s == "" {
		return nil
	}
	t, err := lang.ParseDateTime(s)
	if err != nil {
		return fmt.Errorf("invalid date/time")
	}
	t = inEntryZone(t, e.Selected)
	if outsideLimits(t, e.Min, e.Max) {
		return fmt.Errorf("date out of range")
	}
	if lang.FormatDateTime(t) == lang.FormatDateTime(e.Selected) {
		// The text shows the moment already selected, which keeps the
		// seconds the text leaves out (#2000).
		return nil
	}
	e.Selected = t
	if e.OnChanged != nil {
		e.OnChanged(t)
	}
	return nil
}

func (e *DateTimeEntry) setupPickerButton() *entryActionButton {
	return newEntryActionButton(e.Theme().Icon(theme.IconNameCalendar), lang.L("Choose date and time"), func() {
		if e.isReadOnly() {
			return
		}
		c := bellui.CurrentApp().Driver().CanvasForObject(e.super())
		if c == nil {
			return
		}
		e.showPickerPopup(c)
	}) // icon only, named for a screen reader (#1956)
}

func (e *DateTimeEntry) popUpPos() geo.Position {
	return bellui.AbsolutePositionForPoint(e.super(), geo.NewPos(0, e.Size().Height))
}

func (e *DateTimeEntry) showPickerPopup(c core.Canvas) {
	if e.popUp != nil {
		e.popUp.Hide()
		e.popUp = nil
	}

	sel := e.Selected
	if sel.IsZero() {
		sel = time.Now()
	}

	picker := NewDateTimePicker(sel, e.Use24Hour, nil)
	picker.Min, picker.Max = e.Min, e.Max

	var popUp *PopUp
	picker.fitToShown(func() { popUp.refitKeepingTop() }) // #2008
	okBtn := &Button{Text: lang.L("OK"), Style: ButtonStyleFilled, OnTapped: func() {
		if !e.isReadOnly() { // it may have become read-only under the open popup
			e.SetDateTime(picker.Selected)
		}
		if popUp != nil {
			popUp.Hide()
		}
		e.popUp = nil
	}}
	cancelBtn := &Button{Text: lang.L("Cancel"), Style: ButtonStyleText, OnTapped: func() {
		if popUp != nil {
			popUp.Hide()
		}
		e.popUp = nil
	}}

	buttons := bellui.NewContainer(layout.NewHBoxLayout(), layout.NewSpacer(), cancelBtn, okBtn)
	content := bellui.NewContainer(layout.NewVBoxLayout(), picker, buttons)

	th := theme.Current()
	v := bellui.CurrentApp().Settings().ThemeVariant()
	bgColor := th.Color(theme.ColorNameSurfaceContainerHigh, v)

	popUp = NewPopUp(content, c)
	popUp.bgColor = bgColor
	InheritDirection(popUp, e.super()) // #749
	e.popUpAt = e.popUpPos()
	popUp.ShowAtPosition(e.popUpAt)
	e.popUp = popUp
}

// placePopUp moves an open pop-up to the entry when the entry has moved. A
// layout pass that leaves the entry where it was leaves the pop-up where it
// is too: the pop-up keeps its top edge as its content changes height, and
// a driver lays the window out again after each such change (#2008).
func (e *DateTimeEntry) placePopUp() {
	if e.popUp == nil {
		return
	}
	if pos := e.popUpPos(); pos != e.popUpAt {
		e.popUpAt = pos
		e.popUp.Move(pos)
	}
}

// isDateTimeSeparator returns true for characters used in date/time formats.
func isDateTimeSeparator(r rune) bool {
	return r == '/' || r == '.' || r == '-' || r == ':' || r == ' '
}

// filterDateTimeChars keeps digits, date/time separators, and AM/PM letters
// (uppercased for compatibility with Go's time.Parse).
func filterDateTimeChars(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsDigit(r) || isDateTimeSeparator(r) {
			b.WriteRune(r)
		} else if r == 'A' || r == 'P' || r == 'M' || r == 'a' || r == 'p' || r == 'm' {
			b.WriteRune(unicode.ToUpper(r))
		}
	}
	return b.String()
}
