package widget

import (
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/listen"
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

	selected         time.Time // zero for none
	onChanged        func(time.Time)
	changedListeners listen.List[func(time.Time)]

	min, max time.Time // zero for no limit

	popUp   *PopUp
	popUpAt geo.Position // where the entry last placed it; see placePopUp
}

// NewDateEntry creates a new DateEntry with a calendar action button and
// locale-aware date validation. [DateEntry.SetOnChanged]
// gets the dates, and SetOnChanged of the Entry in it the text.
//
// Since: 1.0
func NewDateEntry() *DateEntry {
	e := &DateEntry{}
	e.placeHolder = lang.DatePatternHint()
	e.validateWithBorder = true
	e.setUp()
	e.ExtendBaseWidget(e)
	return e
}

// CreateRenderer returns a new renderer for this date entry.
func (e *DateEntry) CreateRenderer() core.WidgetRenderer {
	e.ExtendBaseWidget(e)
	e.setUp()
	return e.Entry.CreateRenderer()
}

// setUp hooks into the Entry, leaving its handlers and its validator to the app.
func (e *DateEntry) setUp() {
	e.validatorOwn = e.checkText
	e.textHook = e.textChanged
	e.makeAction = func() core.CanvasObject { return e.setupCalendarButton() }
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

// Date parses the current text and returns the date, or an error if invalid.
func (e *DateEntry) Date() (time.Time, error) {
	text := e.Text()
	if text == "" {
		return time.Time{}, fmt.Errorf("empty")
	}
	return lang.ParseDate(text)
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
		// Not through the system clipboard, which other apps read.
		e.Entry.TypedShortcut(&bellui.ShortcutPaste{Clipboard: &memoryClipboard{content: filtered}})
		return
	}
	e.Entry.TypedShortcut(s)
}

// read reads a text as a date within the limits.
func (e *DateEntry) read(s string) (time.Time, error) {
	t, err := lang.ParseDate(s)
	if err != nil {
		return t, fmt.Errorf("invalid date")
	}
	t = inEntryZone(t, e.selected)
	if outsideLimits(t, e.min, e.max) {
		return t, fmt.Errorf("date out of range")
	}
	return t, nil
}

// checkText says what is wrong with a text. Nothing is, with none.
func (e *DateEntry) checkText(s string) error {
	if s == "" {
		return nil
	}
	_, err := e.read(s)
	return err
}

// textChanged selects the date the text says. One that is selected already keeps
// what the text leaves out, such as its seconds (#2000).
func (e *DateEntry) textChanged(silent bool) {
	t, err := e.read(e.text)
	if err != nil || lang.FormatDate(t) == lang.FormatDate(e.selected) {
		return
	}
	e.selected = t
	if !silent {
		e.fireChanged()
	}
}

// limitsChanged checks the text against new limits. A typed date they let in is
// selected now, and like every effect of a setting not reported.
func (e *DateEntry) limitsChanged() {
	e.Validate()
	e.textChanged(true)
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

	sel := e.selected
	if sel.IsZero() {
		sel = time.Now()
	}

	picker := NewDatePicker(sel, nil)
	picker.min, picker.max = e.min, e.max

	var popUp *PopUp
	picker.fitToShown(func() { popUp.refitKeepingTop() }) // #2008
	okBtn := &Button{text: lang.L("OK"), style: ButtonStyleFilled, onTapped: func() {
		if !e.isReadOnly() { // it may have become read-only under the open popup
			e.SetSelected(picker.selected)
		}
		if popUp != nil {
			popUp.Hide()
		}
		e.popUp = nil
	}}
	cancelBtn := &Button{text: lang.L("Cancel"), style: ButtonStyleText, onTapped: func() {
		if popUp != nil {
			popUp.Hide()
		}
		e.popUp = nil
	}}

	buttons := bellui.NewContainer(layout.NewHBoxLayout(), layout.NewSpacer(), cancelBtn, okBtn)
	content := bellui.NewContainer(layout.NewVBoxLayout(), picker, buttons)

	th := e.Theme()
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
