package widget

import (
	"fmt"
	"image/color"
	"time"

	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/internal/own"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/kids"
	"github.com/belluikit/bellui/v2/internal/tree"
	internalWidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/theme"
)

// DatePicker is an MD3-compliant date picker with a calendar grid.
//
// A disabled picker keeps showing its month and selection in the disabled
// colours and takes no input: no month navigation, no day selection, no keys,
// no focus (#1213).
//
// The month and year above the days is a button that shows a list of years
// instead of the days, opened at the year shown. Picking a year shows the
// same month in it and goes back to the days (#1963).
//
// Given more room than it needs, the picker draws its card at its own size,
// centred across the width and at the top, rather than stretching it (#1998).
//
// Since: 1.0
type DatePicker struct {
	DisableableWidget
	selected time.Time
	min, max time.Time

	onChanged        func(time.Time)
	changedListeners listen.List[func(time.Time)]

	viewing time.Time // month being displayed

	focused bool
	cursor  time.Time // keyboard focus within the day grid (pre-rebrand tracker #534)

	years bool // the year list is shown instead of the days (#1963)
	// In a pop-up the picker is as tall as what it shows: the year list is
	// shorter than the days, and onShownResized tells the pop-up (#2008). In
	// a layout it keeps one size, so the widgets around it don't move.
	fitShown       bool
	onShownResized func()
	yearCursor     int // the year the keyboard cursor is on in the year list

	// cursorCell is the renderer's: the day or year cell the keyboard cursor
	// is on, nil while the picker isn't focused or the cell can't be seen.
	cursorCell func() core.CanvasObject
}

var (
	_ event.Focusable     = (*DatePicker)(nil)
	_ event.EscapeHandler = (*DatePicker)(nil)
	_ core.Disableable    = (*DatePicker)(nil)

	_ core.AccessibleActiveDescendant = (*DatePicker)(nil)
)

// limits returns the earliest and latest day the user can pick.
func (d *DatePicker) limits() (lo, hi time.Time) {
	loc := d.viewing.Location()
	if d.viewing.IsZero() {
		loc = time.Local
	}
	return dateLimits(d.min, d.max, loc)
}

// inLimits reports whether t's date is one the user can pick.
func (d *DatePicker) inLimits(t time.Time) bool {
	lo, hi := d.limits()
	day := dayOf(t, lo.Location())
	return !day.Before(lo) && !day.After(hi)
}

// HandlesEscape reports whether Escape closes the year list, rather than the
// pop-up around the picker.
func (d *DatePicker) HandlesEscape() bool { return d.years }

// showYears shows the year list, its cursor on the year shown. A disabled
// picker's Refresh closes it again.
func (d *DatePicker) showYears() {
	lo, hi := d.limits()
	d.years = true
	d.yearCursor = min(max(d.viewing.Year(), lo.Year()), hi.Year())
	d.Refresh()
}

// hideYears goes back to the days without changing the month shown.
func (d *DatePicker) hideYears() {
	d.years = false
	d.Refresh()
}

// pickYear shows the viewing month in year y, and goes back to the days. A
// month outside the limits in that year gives way to the nearest one inside
// them; a day past the end of the month, 29 February, to its last day.
//
// The picker takes the keyboard focus, its cursor on that day: the year picked
// is gone from the screen, and a screen reader that was on it moves to the day
// instead of staying where the year was (#2036).
func (d *DatePicker) pickYear(y int) {
	if d.Disabled() {
		return
	}
	lo, hi := d.limits()
	d.viewing = clampDate(withYear(d.viewing, y), lo, hi)
	if !d.cursor.IsZero() {
		d.cursor = clampDate(withYear(d.cursor, y), lo, hi)
		if monthIndex(d.cursor) != monthIndex(d.viewing) {
			d.cursor = d.viewing
		}
	} else {
		d.cursor = d.viewing
	}
	d.years = false
	d.Refresh()
	d.takeFocus()
}

// takeFocus gives the picker the keyboard focus, for the keys to move its
// cursor and a screen reader to follow it.
func (d *DatePicker) takeFocus() {
	if c := bellui.CurrentApp().Driver().CanvasForObject(d); c != nil {
		c.Focus(d)
	}
}

// showMonth shows the month n away, for the month buttons. The keyboard cursor
// is not in that month, so a picker that holds the focus gives it up, as a
// click beside the days makes it do: it would otherwise name no day, and pull
// a screen reader off the button it is on (#2036).
func (d *DatePicker) showMonth(n int) {
	d.viewing = addMonths(d.viewing, n)
	d.Refresh()
	if !d.focused {
		return
	}
	if c := bellui.CurrentApp().Driver().CanvasForObject(d); c != nil {
		c.Focus(nil)
	}
}

// NoSoftKeyboard reports true: the picker takes keys but never text, so a
// phone or tablet shows no on-screen keyboard while it has the focus. A
// hardware keyboard still works. The drivers ask; apps have no need to.
//
// Since: 1.20
func (d *DatePicker) NoSoftKeyboard() bool { return true }

// FocusGained is called when the picker gains keyboard focus; the day
// cursor starts on the selected date (or today) in the viewing month.
func (d *DatePicker) FocusGained() {
	d.focused = true
	if d.cursor.IsZero() {
		d.cursor = d.selected
		if d.cursor.IsZero() {
			d.cursor = time.Now()
		}
	}
	if d.cursor.Month() != d.viewing.Month() || d.cursor.Year() != d.viewing.Year() {
		d.cursor = time.Date(d.viewing.Year(), d.viewing.Month(), 1, 0, 0, 0, 0, d.viewing.Location())
		// The first of the month may be before the earliest day, when that
		// is in this month.
		if lo, _ := d.limits(); monthIndex(lo) == monthIndex(d.viewing) && d.cursor.Before(lo) {
			d.cursor = lo
		}
	}
	d.Refresh()
}

// FocusLost is called when the picker loses keyboard focus.
func (d *DatePicker) FocusLost() {
	d.focused = false
	d.Refresh()
}

// TypedRune is called if a text event happens while the picker is focused.
func (d *DatePicker) TypedRune(rune) {}

// TypedKey navigates the day grid (ARIA grid pattern): arrows move the day
// cursor (crossing a month boundary flips the viewing month), Home/End jump
// to the week edges, PageUp/PageDown move a month, and with Shift a year,
// Enter/Space select. The cursor stays between Min and Max.
//
// While the year list is shown, the arrows move through the years,
// Enter/Space show the year, and Escape goes back to the days.
func (d *DatePicker) TypedKey(ev *event.KeyEvent) {
	if d.Disabled() {
		return
	}
	// Left and Right move the way they point: right-to-left the week runs
	// leftwards, so Left is the next day.
	day := 1
	if isRTLAt(d) {
		day = -1
	}
	if d.years {
		d.typedYearKey(ev, day)
		return
	}
	months := 1
	if ev.Modifier&event.KeyModifierShift != 0 {
		months = 12
	}
	switch ev.Name {
	case event.KeyLeft:
		d.moveCursor(d.cursor.AddDate(0, 0, -day))
	case event.KeyRight:
		d.moveCursor(d.cursor.AddDate(0, 0, day))
	case event.KeyUp:
		d.moveCursor(d.cursor.AddDate(0, 0, -7))
	case event.KeyDown:
		d.moveCursor(d.cursor.AddDate(0, 0, 7))
	case event.KeyHome:
		d.moveCursor(d.cursor.AddDate(0, 0, -lang.WeekdayOffset(d.cursor)))
	case event.KeyEnd:
		d.moveCursor(d.cursor.AddDate(0, 0, 6-lang.WeekdayOffset(d.cursor)))
	case event.KeyPageUp:
		d.moveCursor(addMonths(d.cursor, -months))
	case event.KeyPageDown:
		d.moveCursor(addMonths(d.cursor, months))
	case event.KeyReturn, event.KeyEnter, event.KeySpace:
		if d.cursor.IsZero() || !d.inLimits(d.cursor) {
			return
		}
		d.selected = time.Date(d.cursor.Year(), d.cursor.Month(), d.cursor.Day(), 0, 0, 0, 0, d.viewing.Location())
		d.fireChanged()
		d.Refresh()
	}
}

// typedYearKey moves the year list's cursor, shows its year, or closes the
// list. step is the year the Right arrow moves.
func (d *DatePicker) typedYearKey(ev *event.KeyEvent, step int) {
	lo, hi := d.limits()
	move := func(n int) {
		d.yearCursor = min(max(d.yearCursor+n, lo.Year()), hi.Year())
		d.Refresh()
	}
	switch ev.Name {
	case event.KeyLeft:
		move(-step)
	case event.KeyRight:
		move(step)
	case event.KeyUp:
		move(-yearCols)
	case event.KeyDown:
		move(yearCols)
	case event.KeyHome:
		move(lo.Year() - d.yearCursor)
	case event.KeyEnd:
		move(hi.Year() - d.yearCursor)
	case event.KeyReturn, event.KeyEnter, event.KeySpace:
		d.pickYear(d.yearCursor)
	case event.KeyEscape:
		d.hideYears()
	}
}

// moveCursor moves the keyboard day cursor, flipping the viewing month when
// the cursor crosses a month boundary. The cursor stops at Min and Max.
func (d *DatePicker) moveCursor(to time.Time) {
	lo, hi := d.limits()
	to = clampDate(to, lo, hi)
	d.cursor = to
	if to.Month() != d.viewing.Month() || to.Year() != d.viewing.Year() {
		d.viewing = to
	}
	d.Refresh()
}

// NewDatePicker creates a new MD3 date picker.
//
// Since: 1.0
func NewDatePicker(selected time.Time, changed func(time.Time)) *DatePicker {
	d := &DatePicker{selected: selected, onChanged: changed}
	d.startViewing()
	d.ExtendBaseWidget(d)
	return d
}

// Selected is the date picked last, or the zero time.
//
// Since: 2.0
func (d *DatePicker) Selected() time.Time {
	own.Check()
	return d.selected
}

// SetSelected picks a date, or none with the zero time, and shows its month. One
// outside the limits is shown too. It reports the change as the user's own does.
// [DatePicker.SetSelectedSilently] doesn't.
//
// Since: 2.0
func (d *DatePicker) SetSelected(date time.Time) {
	if d.setSelected(date) {
		d.fireChanged()
	}
}

// SetSelectedSilently is SetSelected without a report: no handler or listener is called.
//
// Since: 2.0
func (d *DatePicker) SetSelectedSilently(date time.Time) {
	d.setSelected(date)
}

func (d *DatePicker) setSelected(date time.Time) (changed bool) {
	own.Check()
	if sameTime(d.selected, date) {
		return false
	}
	d.selected = date
	c := tree.Paint
	if !date.IsZero() {
		d.viewing = date
		// The keyboard cursor goes there too, now or when the focus comes.
		d.cursor = time.Time{}
		if d.focused {
			d.cursor = date
		}
		if d.years {
			d.years = false
			c = tree.Layout
		}
	}
	d.stateChanged(c)
	return true
}

// startViewing shows the month of the selected date, or this month, at first.
func (d *DatePicker) startViewing() {
	if !d.viewing.IsZero() {
		return
	}
	d.viewing = d.selected
	if d.viewing.IsZero() {
		d.viewing = time.Now()
	}
}

// Min is the earliest date the user can pick, zero for 1 January 1900.
//
// Since: 2.0
func (d *DatePicker) Min() time.Time {
	own.Check()
	return d.min
}

// SetMin sets the earliest date the user can pick. Days before it are drawn in
// the disabled colour and refuse a tap, a key and a screen reader's press. The
// month buttons stop at it, and the list of years begins with its year. Zero is 1
// January 1900. Only the date counts, not the time of day. A selected date
// outside the limits is still shown.
//
// Since: 2.0
func (d *DatePicker) SetMin(date time.Time) {
	own.Check()
	if sameTime(d.min, date) {
		return
	}
	d.min = date
	d.stateChanged(tree.Paint)
}

// Max is the latest date the user can pick, zero for 31 December 2100.
//
// Since: 2.0
func (d *DatePicker) Max() time.Time {
	own.Check()
	return d.max
}

// SetMax sets the latest date the user can pick, as [DatePicker.SetMin] sets the
// earliest. Zero is 31 December 2100.
//
// Since: 2.0
func (d *DatePicker) SetMax(date time.Time) {
	own.Check()
	if sameTime(d.max, date) {
		return
	}
	d.max = date
	d.stateChanged(tree.Paint)
}

// OnChanged is the handler [DatePicker.SetOnChanged] set, or nil.
//
// Since: 2.0
func (d *DatePicker) OnChanged() func(time.Time) {
	own.Check()
	return d.onChanged
}

// SetOnChanged sets the one function to call with the date that is picked, in
// place of the one it had. It belongs to whoever makes the widget; other code
// uses [DatePicker.AddChangedListener].
//
// Since: 2.0
func (d *DatePicker) SetOnChanged(changed func(time.Time)) {
	own.Check()
	d.onChanged = changed
}

// AddChangedListener adds a function to call with the date that is picked, after
// the handler and the listeners added before. The function it returns removes it.
//
// Since: 2.0
func (d *DatePicker) AddChangedListener(changed func(time.Time)) (remove func()) {
	own.Check()
	return d.changedListeners.Add(changed)
}

// fireChanged tells the handler and then the listeners.
func (d *DatePicker) fireChanged() {
	if f := d.onChanged; f != nil {
		f(d.selected)
	}
	d.changedListeners.Each(func(changed func(time.Time)) { changed(d.selected) })
}

// AccessibleRole returns [core.RoleGroup]; the month navigation buttons
// inside provide their own semantics.
func (d *DatePicker) AccessibleRole() core.AccessibleRole { return core.RoleGroup }

// AccessibleLabel returns a localized "Select date".
func (d *DatePicker) AccessibleLabel() string { return lang.L("Select date") }

// AccessibleValue returns the selected date in the locale's format.
func (d *DatePicker) AccessibleValue() string {
	if d.selected.IsZero() {
		return ""
	}
	return lang.FormatDate(d.selected)
}

// AccessibleActiveDescendant returns the day the keyboard cursor is on, or the
// year while the year list is shown, so a screen reader follows the cursor
// rather than staying on the picker as a whole (#2036).
func (d *DatePicker) AccessibleActiveDescendant() any {
	if d.cursorCell == nil {
		return nil
	}
	tree.CatchUp(d.super()) // a key may have moved the cursor just now
	if cell := d.cursorCell(); cell != nil {
		return cell
	}
	return nil
}

// AccessibleRange is not applicable to date pickers; it returns zeros.
func (d *DatePicker) AccessibleRange() (min, max, current float64) { return 0, 0, 0 }

// MinSize returns the minimum size for the date picker.
func (d *DatePicker) MinSize() geo.Size {
	d.ExtendBaseWidget(d)
	return d.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (d *DatePicker) HeightForWidth(width float32) float32 {
	d.ExtendBaseWidget(d)
	return d.BaseWidget.HeightForWidth(width)
}

// CreateRenderer returns a new renderer for the date picker.
func (d *DatePicker) CreateRenderer() core.WidgetRenderer {
	d.ExtendBaseWidget(d)
	d.startViewing()

	bg := canvas.NewRectangle(color.Transparent)

	// The month and year shown, as a button that opens the year list (#1963).
	monthBtn := &dateMonthButton{open: func() bool { return d.years }}
	monthBtn.icon, monthBtn.iconPlacement, monthBtn.style = theme.MenuDropDownIcon(), ButtonIconTrailingText, ButtonStyleText
	monthBtn.onTapped = func() {
		if d.years {
			d.hideYears()
		} else {
			d.showYears()
		}
		// What the keyboard cursor and a screen reader were on is gone from
		// the screen, and a tap has dropped the focus: without this the
		// arrows did nothing in the list, and a screen reader's ring stayed
		// where a day had been (#2036).
		if !d.Disabled() {
			d.takeFocus()
		}
	}
	monthBtn.picker = d
	monthBtn.ExtendBaseWidget(monthBtn)

	prevBtn := newPartIconButton(theme.NavigateBackIcon(), func() {
		if d.Disabled() {
			return
		}
		if lo, _ := d.limits(); monthIndex(d.viewing) <= monthIndex(lo) {
			return
		}
		d.showMonth(-1)
	})
	prevBtn.SetAccessibilityLabel(lang.L("Previous month"))
	nextBtn := newPartIconButton(theme.NavigateNextIcon(), func() {
		if d.Disabled() {
			return
		}
		if _, hi := d.limits(); monthIndex(d.viewing) >= monthIndex(hi) {
			return
		}
		d.showMonth(1)
	})
	nextBtn.SetAccessibilityLabel(lang.L("Next month"))

	// The year list, filled when it is first shown.
	yearGrid := bellui.NewContainer(&yearGridLayout{
		cellHeight: func() float32 { return d.Theme().Size(theme.SizeNameIconButtonSize) },
		rtl:        func() bool { return isRTLAt(d) },
	})
	yearScroll := internalWidget.NewVScroll(yearGrid)
	yearScroll.SetHideShadows(true) // drawn as bars across the picker's surface
	yearScroll.Hide()

	// Day of week headers.
	dayHeaders := make([]*canvas.Text, 7)
	days := lang.DayHeaders()
	for i, dayName := range days {
		t := canvas.NewText(dayName, color.White)
		t.SetAlignment(bellui.TextAlignCenter)
		dayHeaders[i] = t
	}

	// Day cells: 6 rows × 7 columns = 42 cells.
	dayCells := make([]*dateDayCell, 42)
	for i := range dayCells {
		dayCells[i] = newDateDayCell(d.selectDay)
		dayCells[i].disabled = d.Disabled
	}

	r := &datePickerRenderer{
		bg:         bg,
		monthBtn:   monthBtn,
		prevBtn:    prevBtn,
		nextBtn:    nextBtn,
		dayHeaders: dayHeaders,
		dayCells:   dayCells,
		yearScroll: yearScroll,
		yearGrid:   yearGrid,
		picker:     d,
	}

	d.cursorCell = r.cursorCell

	// Build objects list.
	var objects []core.CanvasObject
	objects = append(objects, bg, monthBtn, prevBtn, nextBtn, yearScroll)
	for _, h := range dayHeaders {
		objects = append(objects, h)
	}
	for _, c := range dayCells {
		objects = append(objects, c)
	}

	r.BaseRenderer = internalWidget.NewBaseRenderer(objects)
	r.Refresh()
	return r
}

// ShowDatePicker shows the date picker as a modal dialog.
//
// Since: 1.0
func ShowDatePicker(selected time.Time, changed func(time.Time), c core.Canvas) {
	ShowDatePickerWithDirection(selected, changed, bellui.DirectionAuto, c)
}

// ShowDatePickerWithLimits is [ShowDatePicker] with the earliest and latest
// date the user can pick, as [DatePicker.SetMin] and [DatePicker.SetMax]
// describe them. A zero min or max is the default, 1900 or 2100.
//
// Since: 1.18
func ShowDatePickerWithLimits(selected, min, max time.Time, changed func(time.Time), c core.Canvas) {
	showDatePicker(selected, min, max, changed, bellui.DirectionAuto, c)
}

// ShowDatePickerWithDirection is [ShowDatePicker] with the direction the
// picker takes, as [NavigationDrawer.Direction] describes it: the picker is
// shown on a canvas, outside any direction scope around the widget that opens
// it, so a scope does not reach it.
//
// Since: 1.11
func ShowDatePickerWithDirection(selected time.Time, changed func(time.Time), dir bellui.Direction, c core.Canvas) {
	showDatePicker(selected, time.Time{}, time.Time{}, changed, dir, c)
}

func showDatePicker(selected, min, max time.Time, changed func(time.Time), dir bellui.Direction, c core.Canvas) {
	picker := NewDatePicker(selected, nil)
	picker.min, picker.max = min, max

	var popUp *PopUp
	picker.fitToShown(func() { popUp.refitKeepingTop() }) // #2008
	okBtn := &Button{text: lang.L("OK"), style: ButtonStyleFilled, onTapped: func() {
		if changed != nil {
			changed(picker.selected)
		}
		if popUp != nil {
			popUp.Hide()
		}
	}}
	cancelBtn := &Button{text: lang.L("Cancel"), style: ButtonStyleText, onTapped: func() {
		if popUp != nil {
			popUp.Hide()
		}
	}}

	buttons := bellui.NewContainer(layout.NewHBoxLayout(), layout.NewSpacer(), cancelBtn, okBtn)

	content := bellui.NewContainer(layout.NewVBoxLayout(), picker, buttons)

	popUp = showPickerPopUp(content, dir, c)
}

// showPickerPopUp shows a picker and its buttons as a modal pop-up on c, in
// dir: shown on a canvas, a picker has no opener a direction scope could
// reach it through (#1746). DirectionAuto leaves it in the canvas' direction.
func showPickerPopUp(content core.CanvasObject, dir bellui.Direction, c core.Canvas) *PopUp {
	th := themeOn(c)
	v := bellui.CurrentApp().Settings().ThemeVariant()

	popUp := NewModalPopUp(content, c)
	popUp.bgColor = th.Color(theme.ColorNameSurfaceContainerHigh, v)
	driver.ApplyDirection(popUp, dir) // the canvas forgets it when the pop-up closes
	popUp.Show()
	return popUp
}

// --- internal types ---

// dateDayCell is one day in the calendar grid: a tappable, accessible
// widget so screen readers can reach and activate individual days (pre-rebrand tracker #521).
type dateDayCell struct {
	BaseWidget
	pressTarget
	bg    *canvas.Circle
	label *canvas.Text

	day, month, year int
	selected         bool
	focused          bool // the picker's keyboard day cursor is on this cell
	outside          bool // before the picker's Min or after its Max: takes no tap (#1963)
	onTap            func(*dateDayCell)
	disabled         func() bool // the picker's Disabled: a day of a disabled picker takes no tap
}

func newDateDayCell(onTap func(*dateDayCell)) *dateDayCell {
	c := &dateDayCell{onTap: onTap}
	c.bg = &canvas.Circle{}
	c.label = canvas.NewText("", color.White)
	c.label.SetAlignment(bellui.TextAlignCenter)
	c.ExtendBaseWidget(c)
	return c
}

func (c *dateDayCell) CreateRenderer() core.WidgetRenderer {
	c.ExtendBaseWidget(c)
	return &dateDayCellRenderer{
		BaseRenderer: internalWidget.NewBaseRenderer([]core.CanvasObject{c.bg, internalWidget.AttachPress(&c.pressTarget, c.pressShape), c.label}),
		cell:         c,
	}
}

func (c *dateDayCell) Tapped(ev *event.PointEvent) {
	if !c.active() {
		return
	}
	internalWidget.TapPress(&c.pressTarget, ev)
	c.onTap(c)
}

// HoverIn does nothing: the day is Hoverable for HoverOut.
func (c *dateDayCell) HoverIn(*event.HoverEvent) {}

// HoverMoved does nothing.
func (c *dateDayCell) HoverMoved(*event.HoverEvent) {}

// HoverOut ends a press the pointer took off the day: it gets no MouseUp
// for a release elsewhere.
func (c *dateDayCell) HoverOut() {
	internalWidget.CancelPress(&c.pressTarget)
}

// active reports whether the cell takes a tap: it holds a day inside the
// picker's limits, has a handler, and its picker is not disabled.
func (c *dateDayCell) active() bool {
	return c.day != 0 && !c.outside && c.onTap != nil && (c.disabled == nil || !c.disabled())
}

// pressShape is the day's circle, in its number's colour, while the cell
// holds a day of an enabled picker (#1091).
func (c *dateDayCell) pressShape() (internalWidget.PressShape, bool) {
	if !c.active() {
		return internalWidget.PressShape{}, false
	}
	size := c.bg.Size()
	return internalWidget.PressShape{
		Pos:          c.bg.Position(),
		Size:         size,
		CornerRadius: size.Width / 2,
		Content:      c.label.Color(),
		FromCenter:   true,
	}, true
}

// date returns the cell's day as a time; only meaningful when day != 0.
func (c *dateDayCell) date() time.Time {
	return time.Date(c.year, time.Month(c.month), c.day, 0, 0, 0, 0, time.Local)
}

// AccessibleRole returns [core.RoleButton].
func (c *dateDayCell) AccessibleRole() core.AccessibleRole { return core.RoleButton }

// AccessibleLabel returns the cell's full date in the locale's format.
func (c *dateDayCell) AccessibleLabel() string {
	if c.day == 0 {
		return ""
	}
	return lang.FormatDate(c.date())
}

// AccessibleState reports whether this day is the selected date.
func (c *dateDayCell) AccessibleState() core.AccessibleState {
	var state core.AccessibleState
	if c.selected {
		state |= core.StateSelected
	}
	if c.focused {
		state |= core.StateFocused
	}
	if c.outside || (c.disabled != nil && c.disabled()) {
		state |= core.StateDisabled
	}
	return state
}

// AccessibleActions returns the "press" action.
func (c *dateDayCell) AccessibleActions() []core.AccessibleAction {
	return []core.AccessibleAction{{Name: core.ActionPress, Description: "Select this day"}}
}

// PerformAccessibleAction selects the day like a tap would.
func (c *dateDayCell) PerformAccessibleAction(name string) {
	if name == core.ActionPress {
		c.Tapped(nil)
	}
}

type dateDayCellRenderer struct {
	internalWidget.BaseRenderer
	cell *dateDayCell
}

func (r *dateDayCellRenderer) MinSize() geo.Size { return geo.Size{} }

func (r *dateDayCellRenderer) Layout(size geo.Size) {
	circleSize := size.Height - 8
	r.cell.bg.Move(geo.NewPos((size.Width-circleSize)/2, (size.Height-circleSize)/2))
	r.cell.bg.Resize(geo.NewSize(circleSize, circleSize))

	labelH := r.cell.label.MinSize().Height
	r.cell.label.Move(geo.NewPos(0, (size.Height-labelH)/2))
	r.cell.label.Resize(geo.NewSize(size.Width, labelH))
}

func (r *dateDayCellRenderer) Refresh() {
	r.cell.bg.Refresh()
	r.cell.label.Refresh()
}

type datePickerRenderer struct {
	internalWidget.BaseRenderer
	bg         *canvas.Rectangle
	monthBtn   *dateMonthButton
	prevBtn    *IconButton
	nextBtn    *IconButton
	dayHeaders []*canvas.Text
	dayCells   []*dateDayCell
	yearScroll *internalWidget.Scroll
	yearGrid   *bellui.Container
	yearCells  []*dateYearCell // one per year between the limits
	yearFirst  int             // the year of yearCells[0]
	yearsShown bool            // the year list was open at the last Refresh
	scrolledTo int             // the year cursor the list was last scrolled to
	picker     *DatePicker
}

const (
	dpGridCols = 7
	dpGridRows = 6
)

// sizes returns theme-derived layout dimensions for the date picker.
func (r *datePickerRenderer) sizes() (cellSize, padding float32) {
	th := r.picker.Theme()
	cellSize = th.Size(theme.SizeNameIconButtonSize)
	padding = th.Size(theme.SizeNamePadding) * 4
	return
}

func (r *datePickerRenderer) MinSize() geo.Size {
	cellSize, padding := r.sizes()
	w := dpGridCols*cellSize + padding*2
	// The day names take 0.7 of a row, as Layout places them; a whole row
	// left 12 dp empty under the days (#2008).
	h := padding + cellSize + 8 + cellSize*0.7 + dpGridRows*cellSize + r.bottomPadding(padding)
	if r.picker.fitShown && r.picker.years {
		h = padding + cellSize + 8 + dpPopUpYearRows*cellSize + r.bottomPadding(padding)
	}
	return geo.NewSize(w, h)
}

// bottomPadding is the space under the days or the years. In a pop-up the
// picker's background is the pop-up's, so its padding there drew only a gap
// above the buttons (#2008).
func (r *datePickerRenderer) bottomPadding(padding float32) float32 {
	if r.picker.fitShown {
		return popUpPickerBottom
	}
	return padding
}

// popUpPickerBottom is a picker's bottom padding in a pop-up: with the 4 dp
// above the buttons, they sit 8 dp below what the picker shows (#2008).
const popUpPickerBottom = 4

// dpPopUpYearRows is how many rows of years the year list shows in a pop-up,
// where the pop-up takes the size of what it shows (#2008). The list
// scrolls, so this is only how much of it is in view.
const dpPopUpYearRows = 4

// fitToShown makes the picker as tall as what it shows, and has it call
// resized when that changes, for a pop-up to follow (#2008).
func (d *DatePicker) fitToShown(resized func()) {
	d.fitShown = true
	d.onShownResized = resized
}

func (r *datePickerRenderer) Layout(size geo.Size) {
	cellSize, padding := r.sizes()

	// The card keeps the picker's own size: given more width, it is centred
	// in it, and given more height, it keeps to the top. The days are never
	// stretched apart from the header above them (#1998).
	natural := r.MinSize()
	cardW, cardH := geo.Min(size.Width, natural.Width), geo.Min(size.Height, natural.Height)
	ox := (size.Width - cardW) / 2
	r.bg.Move(geo.NewPos(ox, 0))
	r.bg.Resize(geo.NewSize(cardW, cardH))

	// Right-to-left the picker is its left-to-right layout mirrored, as
	// Material's, Flutter's and iOS's are: the previous-month button is on
	// the right and the week runs from the right. at gives the x of a box of
	// width w that sits x from the card's leading edge.
	rtl := isRTLAt(r.picker)
	at := func(x, w float32) float32 {
		if rtl {
			return ox + cardW - x - w
		}
		return ox + x
	}

	// Header: prev | month label | next
	headerY := padding
	r.prevBtn.Move(geo.NewPos(at(padding, cellSize), headerY))
	r.prevBtn.Resize(geo.NewSize(cellSize, cellSize))

	// The button is sized to its text, centred between the month buttons.
	btnSize := r.monthBtn.MinSize()
	btnSize.Width = geo.Min(btnSize.Width, cardW-2*(padding+cellSize))
	cx := ox + cardW/2
	r.monthBtn.Move(geo.NewPos(cx-btnSize.Width/2, headerY+(cellSize-btnSize.Height)/2))
	r.monthBtn.Resize(btnSize)

	r.nextBtn.Move(geo.NewPos(at(cardW-padding-cellSize, cellSize), headerY))
	r.nextBtn.Resize(geo.NewSize(cellSize, cellSize))

	// The year list takes the place of the day headers and the days.
	y := headerY + cellSize + 8
	r.yearScroll.Move(geo.NewPos(ox+padding, y))
	r.yearScroll.Resize(geo.NewSize(cardW-2*padding, cardH-y-r.bottomPadding(padding)))
	r.yearGrid.Resize(geo.NewSize(cardW-2*padding, r.yearGrid.MinSize().Height))

	// Day headers.
	for i, h := range r.dayHeaders {
		x := at(padding+float32(i)*cellSize, cellSize)
		h.Move(geo.NewPos(x, y))
		h.Resize(geo.NewSize(cellSize, cellSize*0.6))
	}

	// Day cells.
	y += cellSize * 0.7
	for row := 0; row < dpGridRows; row++ {
		for col := 0; col < dpGridCols; col++ {
			idx := row*dpGridCols + col
			cell := r.dayCells[idx]
			cell.Move(geo.NewPos(at(padding+float32(col)*cellSize, cellSize), y+float32(row)*cellSize))
			cell.Resize(geo.NewSize(cellSize, cellSize))
		}
	}
}

func (r *datePickerRenderer) Refresh() {
	th := r.picker.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	r.bg.SetFillColor(th.Color(theme.ColorNameSurfaceContainerHigh, v))
	r.bg.SetCornerRadius(28)
	r.bg.Refresh()

	// A disabled picker draws its text in the disabled colour and its
	// selection in the disabled container colour, as Button does (#1213).
	disabled := r.picker.Disabled()
	if disabled {
		r.picker.years = false
	}
	viewing := r.picker.viewing
	lo, hi := r.picker.limits()
	// A month button turns off at the limit it would cross.
	setEnabled(r.prevBtn, !disabled && monthIndex(viewing) > monthIndex(lo))
	setEnabled(r.nextBtn, !disabled && monthIndex(viewing) < monthIndex(hi))
	setEnabled(r.monthBtn, !disabled)
	textColor := func(name bellui.ThemeColorName) color.Color {
		if disabled {
			name = theme.ColorNameDisabled
		}
		return th.Color(name, v)
	}

	r.monthBtn.text = lang.FormatMonthYear(viewing)
	r.monthBtn.Refresh()

	years := r.picker.years
	for _, o := range []core.CanvasObject{r.prevBtn, r.nextBtn} {
		internalWidget.ShowIf(o, !years)
	}
	for _, h := range r.dayHeaders {
		internalWidget.ShowIf(h, !years)
	}
	internalWidget.ShowIf(r.yearScroll, years)

	// Day headers (refresh text in case locale changed).
	headerTextSize := th.Size(theme.SizeNameBodySmall)
	days := lang.DayHeaders()
	for i, h := range r.dayHeaders {
		h.SetText(days[i])
		h.SetTextSize(headerTextSize)
		h.SetColor(textColor(theme.ColorNameOnSurfaceVariant))
		h.Refresh()
	}

	// Calculate calendar grid.
	firstOfMonth := time.Date(viewing.Year(), viewing.Month(), 1, 0, 0, 0, 0, viewing.Location())
	startDay := lang.WeekdayOffset(firstOfMonth)
	daysInMonth := daysIn(viewing.Month(), viewing.Year())

	today := time.Now()
	sel := r.picker.selected

	cellTextSize := th.Size(theme.SizeNameBodyMedium)
	for i := 0; i < 42; i++ {
		cell := r.dayCells[i]
		cell.label.SetTextSize(cellTextSize)
		dayNum := i - startDay + 1

		if dayNum < 1 || dayNum > daysInMonth {
			cell.day = 0
			cell.selected = false
			cell.focused = false
			cell.Hide()
			cell.label.SetText("")
			cell.bg.SetFillColor(color.Transparent)
			cell.bg.SetStrokeWidth(0)
			cell.bg.SetStrokeColor(color.Transparent)
		} else {
			cell.Show()
			cell.label.SetText(fmt.Sprintf("%d", dayNum))
			cell.day = dayNum
			cell.month = int(viewing.Month())
			cell.year = viewing.Year()

			cell.outside = !r.picker.inLimits(time.Date(viewing.Year(), viewing.Month(), dayNum, 0, 0, 0, 0, viewing.Location()))
			isToday := dayNum == today.Day() && viewing.Month() == today.Month() && viewing.Year() == today.Year()
			isSelected := dayNum == sel.Day() && viewing.Month() == sel.Month() && viewing.Year() == sel.Year()
			cursor := r.picker.cursor
			isFocused := r.picker.focused && dayNum == cursor.Day() &&
				viewing.Month() == cursor.Month() && viewing.Year() == cursor.Year()
			cell.selected = isSelected
			cell.focused = isFocused

			switch {
			case isSelected && (disabled || cell.outside):
				cell.bg.SetFillColor(th.Color(theme.ColorNameDisabledButton, v))
				cell.bg.SetStrokeWidth(0)
				cell.label.SetColor(th.Color(theme.ColorNameDisabled, v))
			case isSelected:
				cell.bg.SetFillColor(th.Color(theme.ColorNamePrimary, v))
				cell.bg.SetStrokeWidth(0)
				cell.label.SetColor(th.Color(theme.ColorNameForegroundOnPrimary, v))
			case cell.outside:
				cell.bg.SetFillColor(color.Transparent)
				cell.bg.SetStrokeWidth(0)
				cell.label.SetColor(th.Color(theme.ColorNameDisabled, v))
			case isToday:
				cell.bg.SetFillColor(color.Transparent)
				cell.bg.SetStrokeWidth(2)
				cell.bg.SetStrokeColor(textColor(theme.ColorNamePrimary))
				cell.label.SetColor(textColor(theme.ColorNamePrimary))
			default:
				cell.bg.SetFillColor(color.Transparent)
				cell.bg.SetStrokeWidth(0)
				cell.label.SetColor(textColor(theme.ColorNameOnSurface))
			}
			// The keyboard cursor draws a focus ring on top of any of the
			// three looks above (pre-rebrand tracker #534).
			if isFocused {
				cell.bg.SetStrokeWidth(2)
				cell.bg.SetStrokeColor(th.Color(theme.ColorNameFocus, v))
			}
		}
		cell.bg.Refresh()
		cell.label.Refresh()
		if years {
			cell.Hide()
		}
	}

	r.Layout(r.picker.Size())
	if years { // after Layout, which sizes the list it scrolls
		r.refreshYears(lo.Year(), hi.Year())
	}
	changed := years != r.yearsShown
	r.yearsShown = years
	canvas.Refresh(r.picker.super())
	if changed && r.picker.fitShown && r.picker.onShownResized != nil {
		r.picker.onShownResized()
	}
}

// refreshYears fills the year list with first to last and marks the year
// shown and the keyboard cursor. It scrolls the cursor into view when the
// list opens and when the cursor moves, and not on any other Refresh: a
// touch redraws the picker as it changes the focus, and scrolling then would
// undo the user's own scroll (#1963).
func (r *datePickerRenderer) refreshYears(first, last int) {
	n := last - first + 1
	rebuilt := len(r.yearCells) != n || r.yearFirst != first
	if rebuilt {
		r.yearCells = make([]*dateYearCell, n)
		objects := make([]core.CanvasObject, n)
		for i := range r.yearCells {
			c := newDateYearCell(r.picker.pickYear)
			c.setYear(first + i)
			r.yearCells[i] = c
			objects[i] = c
		}
		r.yearFirst = first
		kids.Set(r.yearGrid, objects)
	}

	th := r.picker.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()
	thisYear := time.Now().Year()
	size := th.Size(theme.SizeNameBodyLarge)
	for _, c := range r.yearCells {
		c.selected = c.year == r.picker.viewing.Year()
		c.focused = r.picker.focused && c.year == r.picker.yearCursor
		c.label.SetTextSize(size)
		styleYearCell(c, th, v, c.year == thisYear)
		c.Refresh()
	}

	gridH := r.yearGrid.MinSize().Height
	r.yearGrid.Resize(geo.NewSize(r.yearScroll.Size().Width, gridH))
	r.yearGrid.Layout().Layout(kids.Of(r.yearGrid), r.yearGrid.Size()) // the cells may be new
	if r.yearsShown && !rebuilt && r.scrolledTo == r.picker.yearCursor {
		return
	}

	// Scroll the cursor's row to the middle of the list.
	cellH := th.Size(theme.SizeNameIconButtonSize)
	row := float32((r.picker.yearCursor - first) / yearCols)
	viewH := r.yearScroll.Size().Height
	off := row*cellH - (viewH-cellH)/2
	off = geo.Max(0, geo.Min(off, gridH-viewH))
	r.yearScroll.ScrollToOffset(geo.NewPos(0, off))
	r.scrolledTo = r.picker.yearCursor
}

// cursorCell returns the day or year cell the keyboard cursor is on, or nil.
func (r *datePickerRenderer) cursorCell() core.CanvasObject {
	if !r.picker.years {
		for _, c := range r.dayCells {
			if c.focused {
				return c
			}
		}
		return nil
	}
	top := r.yearScroll.Offset().Y
	for _, c := range r.yearCells {
		if c.focused && c.Position().Y+c.Size().Height > top && c.Position().Y < top+r.yearScroll.Size().Height {
			return c
		}
	}
	return nil
}

// setEnabled enables or disables d.
func setEnabled(d core.Disableable, on bool) {
	if on {
		d.Enable()
	} else {
		d.Disable()
	}
}

// selectDay commits a tapped day cell as the picker's selection, and moves the
// keyboard cursor to it.
func (d *DatePicker) selectDay(c *dateDayCell) {
	if d.Disabled() {
		return
	}
	d.selected = time.Date(c.year, time.Month(c.month), c.day, 0, 0, 0, 0, d.viewing.Location())
	// A click drops the focus. The picker takes it back, its cursor on the day,
	// for a screen reader to say the day and the arrows to go on from it
	// (#2036); before OnChanged, which may close the picker or move the focus.
	d.cursor = d.selected
	d.takeFocus()
	d.fireChanged()
	d.Refresh()
}

// addMonths returns t moved n months, on the last day of a month too short for
// t's day. AddDate turns 31 February into 3 March instead, which kept the
// month buttons in the same month or skipped one (#1964).
func addMonths(t time.Time, n int) time.Time {
	first := time.Date(t.Year(), t.Month()+time.Month(n), 1, 0, 0, 0, 0, t.Location())
	day := min(t.Day(), daysIn(first.Month(), first.Year()))
	return time.Date(first.Year(), first.Month(), day,
		t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), t.Location())
}

func daysIn(m time.Month, year int) int {
	return time.Date(year, m+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

// dateMonthButton is the month and year above the days: a button that opens
// the year list, which tells a screen reader whether the list is open.
type dateMonthButton struct {
	Button
	open   func() bool
	picker *DatePicker
}

// TypedKey opens or closes the year list on Space, as a tap does. A tap
// drops the focus, so the focus is then put where the keys go next: on the
// picker, which moves through the years, or back on the button once the
// list is closed.
func (b *dateMonthButton) TypedKey(ev *event.KeyEvent) {
	if ev.Name != event.KeySpace || b.Disabled() {
		return
	}
	b.Tapped(nil)
	c := bellui.CurrentApp().Driver().CanvasForObject(b.picker)
	if c == nil {
		return
	}
	if b.open() {
		c.Focus(b.picker)
	} else {
		c.Focus(b)
	}
}

// NoSoftKeyboard is as for the picker: the button takes the focus after Space.
func (b *dateMonthButton) NoSoftKeyboard() bool { return true }

// AccessibleState reports the year list open as expanded.
func (b *dateMonthButton) AccessibleState() core.AccessibleState {
	if b.open() {
		return core.StateExpanded
	}
	return 0
}

// AccessibleActions adds expand while the year list is closed, and collapse
// while it is open, to the button's press. The platform bridges report a
// node as collapsed or expanded only when it has one of them.
func (b *dateMonthButton) AccessibleActions() []core.AccessibleAction {
	toggle := core.AccessibleAction{Name: core.ActionExpand, Description: "Show the years"}
	if b.open() {
		toggle = core.AccessibleAction{Name: core.ActionCollapse, Description: "Show the days"}
	}
	return append(b.Button.AccessibleActions(), toggle)
}

// PerformAccessibleAction opens the year list on expand and closes it on
// collapse; press toggles it, as a tap does.
func (b *dateMonthButton) PerformAccessibleAction(name string) {
	switch name {
	case core.ActionExpand, core.ActionCollapse:
		if b.open() == (name == core.ActionCollapse) {
			b.Tapped(nil)
		}
	default:
		b.Button.PerformAccessibleAction(name)
	}
}
