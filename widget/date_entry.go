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

// DateEntry is an Entry that accepts locale-formatted dates with an optional
// calendar popup triggered by an action button.
//
// Since: 1.0
type DateEntry struct {
	Entry

	// Selected is the currently selected date. Updated when a valid date is
	// typed or chosen from the popup.
	Selected time.Time
	// OnChanged is called when the selected date changes.
	OnChanged func(time.Time) `json:"-"`

	// Min is the earliest date the user can pick, and Max the latest. The
	// calendar treats them as [DatePicker.Min] describes, and a typed date
	// outside them fails validation. A zero Min or Max sets no limit on a
	// typed date; the calendar then offers 1900 to 2100.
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

// NewDateEntry creates a new DateEntry with a calendar action button and
// locale-aware date validation. Use the DateEntry.OnChanged field (not
// Entry.OnChanged) to receive parsed date values.
//
// Since: 1.0
func NewDateEntry() *DateEntry {
	e := &DateEntry{}
	e.PlaceHolder = lang.DatePatternHint()
	e.ValidateWithBorder = true
	e.Validator = e.validate
	e.ExtendBaseWidget(e)
	return e
}

// CreateRenderer returns a new renderer for this date entry.
func (e *DateEntry) CreateRenderer() core.WidgetRenderer {
	e.ExtendBaseWidget(e)
	if e.ActionItem == nil {
		e.ActionItem = e.setupCalendarButton()
	}
	return e.Entry.CreateRenderer()
}

// Enable enables the entry and its action button.
func (e *DateEntry) Enable() {
	if e.ActionItem != nil {
		e.ActionItem.(core.Disableable).Enable()
	}
	e.Entry.Enable()
}

// Disable disables the entry and its action button.
func (e *DateEntry) Disable() {
	if e.ActionItem != nil {
		e.ActionItem.(core.Disableable).Disable()
	}
	e.Entry.Disable()
}

// Move repositions the entry, and any open popup with it.
func (e *DateEntry) Move(pos geo.Position) {
	e.Entry.Move(pos)
	e.placePopUp()
}

// Resize resizes the entry, and moves any open popup that it moved.
func (e *DateEntry) Resize(size geo.Size) {
	e.Entry.Resize(size)
	e.placePopUp()
}

// SetDate selects t and shows it in the locale's date format. When t is not
// the date already selected, it calls OnChanged with t. The pop-up's OK uses
// it too.
func (e *DateEntry) SetDate(t time.Time) {
	old := e.Selected
	e.SetDateSilently(t)
	if !t.Equal(old) && e.OnChanged != nil {
		e.OnChanged(t)
	}
}

// SetDateSilently selects t and shows it, as SetDate does, without calling
// OnChanged.
//
// Since: 1.18
func (e *DateEntry) SetDateSilently(t time.Time) {
	e.Selected = t
	e.SetText(lang.FormatDate(t))
}

// Date parses the current text and returns the date, or an error if invalid.
func (e *DateEntry) Date() (time.Time, error) {
	if e.Text == "" {
		return time.Time{}, fmt.Errorf("empty")
	}
	return lang.ParseDate(e.Text)
}

// MinSize returns the minimum size.
func (e *DateEntry) MinSize() geo.Size {
	e.ExtendBaseWidget(e)
	return e.Entry.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (e *DateEntry) HeightForWidth(width float32) float32 {
	e.ExtendBaseWidget(e)
	return e.Entry.HeightForWidth(width)
}

// TypedRune filters characters that cannot appear in a date string.
func (e *DateEntry) TypedRune(r rune) {
	if unicode.IsDigit(r) || isDateSeparator(r) {
		e.Entry.TypedRune(r)
		return
	}
	// Reject silently.
}

// TypedShortcut intercepts paste to filter invalid characters.
func (e *DateEntry) TypedShortcut(s core.Shortcut) {
	if paste, ok := s.(*bellui.ShortcutPaste); ok {
		content := paste.Clipboard.Content()
		filtered := filterDateChars(content)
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

func (e *DateEntry) validate(s string) error {
	if s == "" {
		return nil
	}
	t, err := lang.ParseDate(s)
	if err != nil {
		return fmt.Errorf("invalid date")
	}
	t = inEntryZone(t, e.Selected)
	if outsideLimits(t, e.Min, e.Max) {
		return fmt.Errorf("date out of range")
	}
	if lang.FormatDate(t) == lang.FormatDate(e.Selected) {
		return nil // the text shows the date already selected (#2000)
	}
	e.Selected = t
	if e.OnChanged != nil {
		e.OnChanged(t)
	}
	return nil
}

// inEntryZone reads the clock time of t, a value lang's parsers returned in
// UTC, in the zone the date entries work in: the zone of the value already
// selected, or the app's (time.Local) when nothing is (#2000).
func inEntryZone(t, selected time.Time) time.Time {
	loc := time.Local
	if !selected.IsZero() {
		loc = selected.Location()
	}
	return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), loc)
}

func (e *DateEntry) setupCalendarButton() *entryActionButton {
	return newEntryActionButton(e.Theme().Icon(theme.IconNameCalendar), lang.L("Choose date"), func() {
		if e.isReadOnly() {
			return
		}
		c := bellui.CurrentApp().Driver().CanvasForObject(e.super())
		if c == nil {
			return
		}
		e.showCalendarPopup(c)
	}) // icon only, named for a screen reader (#1956)
}

func (e *DateEntry) popUpPos() geo.Position {
	return bellui.AbsolutePositionForPoint(e.super(), geo.NewPos(0, e.Size().Height))
}

func (e *DateEntry) showCalendarPopup(c core.Canvas) {
	if e.popUp != nil {
		e.popUp.Hide()
		e.popUp = nil
	}

	sel := e.Selected
	if sel.IsZero() {
		sel = time.Now()
	}

	picker := NewDatePicker(sel, nil)
	picker.Min, picker.Max = e.Min, e.Max

	var popUp *PopUp
	picker.fitToShown(func() { popUp.refitKeepingTop() }) // #2008
	okBtn := &Button{Text: lang.L("OK"), Style: ButtonStyleFilled, OnTapped: func() {
		if !e.isReadOnly() { // it may have become read-only under the open popup
			e.SetDate(picker.Selected)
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
func (e *DateEntry) placePopUp() {
	if e.popUp == nil {
		return
	}
	if pos := e.popUpPos(); pos != e.popUpAt {
		e.popUpAt = pos
		e.popUp.Move(pos)
	}
}

// isDateSeparator returns true for characters commonly used in date formats.
func isDateSeparator(r rune) bool {
	return r == '/' || r == '.' || r == '-' || r == ' '
}

// filterDateChars keeps only digits and date separator characters.
func filterDateChars(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsDigit(r) || isDateSeparator(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}
