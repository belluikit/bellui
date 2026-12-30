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

// DateTimeEntry is an Entry that accepts locale-formatted date+time values
// with an optional picker popup triggered by an action button.
//
// Since: 1.0
type DateTimeEntry struct {
	Entry

	selected         time.Time // zero for none
	onChanged        func(time.Time)
	changedListeners listen.List[func(time.Time)]
	use24Hour        bool
	min, max         time.Time // zero for no limit

	popUp   *PopUp
	popUpAt geo.Position // where the entry last placed it; see placePopUp
}

// NewDateTimeEntry creates a new DateTimeEntry with a picker action button.
// The 12h/24h mode is auto-detected from the current locale.
// [DateTimeEntry.SetOnChanged] gets the moments, and SetOnChanged of the Entry in it the text.
//
// Since: 1.0
func NewDateTimeEntry() *DateTimeEntry {
	e := &DateTimeEntry{
		use24Hour: lang.Prefers24HourClock(),
	}
	e.placeHolder = lang.DateTimePatternHint()
	e.validateWithBorder = true
	e.setUp()
	e.ExtendBaseWidget(e)
	return e
}

// CreateRenderer returns a new renderer for this datetime entry.
func (e *DateTimeEntry) CreateRenderer() core.WidgetRenderer {
	e.ExtendBaseWidget(e)
	e.setUp()
	return e.Entry.CreateRenderer()
}

// setUp hooks into the Entry, leaving its handlers and its validator to the app.
func (e *DateTimeEntry) setUp() {
	e.validatorOwn = e.checkText
	e.textHook = e.textChanged
	e.makeAction = func() core.CanvasObject { return e.setupPickerButton() }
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

// DateTime parses the current text and returns the datetime, or an error.
func (e *DateTimeEntry) DateTime() (time.Time, error) {
	text := e.Text()
	if text == "" {
		return time.Time{}, fmt.Errorf("empty")
	}
	return lang.ParseDateTime(text)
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
		// Not through the system clipboard, which other apps read.
		e.Entry.TypedShortcut(&bellui.ShortcutPaste{Clipboard: &memoryClipboard{content: filtered}})
		return
	}
	e.Entry.TypedShortcut(s)
}

// read reads a text as a moment within the limits.
func (e *DateTimeEntry) read(s string) (time.Time, error) {
	t, err := lang.ParseDateTime(s)
	if err != nil {
		return t, fmt.Errorf("invalid date/time")
	}
	t = inEntryZone(t, e.selected)
	if outsideLimits(t, e.min, e.max) {
		return t, fmt.Errorf("date out of range")
	}
	return t, nil
}

// checkText says what is wrong with a text. Nothing is, with none.
func (e *DateTimeEntry) checkText(s string) error {
	if s == "" {
		return nil
	}
	_, err := e.read(s)
	return err
}

// textChanged selects the moment the text says. One that is selected already keeps
// what the text leaves out, such as its seconds (#2000).
func (e *DateTimeEntry) textChanged(silent bool) {
	t, err := e.read(e.text)
	if err != nil || lang.FormatDateTime(t) == lang.FormatDateTime(e.selected) {
		return
	}
	e.selected = t
	if !silent {
		e.fireChanged()
	}
}

// limitsChanged checks the text against new limits. A typed moment they let in is
// selected now, and like every effect of a setting not reported.
func (e *DateTimeEntry) limitsChanged() {
	e.Validate()
	e.textChanged(true)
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

	sel := e.selected
	if sel.IsZero() {
		sel = time.Now()
	}

	picker := NewDateTimePicker(sel, e.use24Hour, nil)
	picker.SetMin(e.min)
	picker.SetMax(e.max)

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
