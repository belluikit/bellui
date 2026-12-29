package widget

import (
	"time"

	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/layout"
)

// DateTimePicker combines DatePicker and TimePicker in a tabbed interface.
//
// A disabled picker disables its date and time pickers and its Date/Time
// tabs: it keeps showing the page it was on and takes no input (#1213).
//
// Since: 1.0
type DateTimePicker struct {
	DisableableWidget
	selected  time.Time
	use24Hour bool
	min, max  time.Time

	onChanged        func(time.Time)
	changedListeners listen.List[func(time.Time)]

	// The two pickers have the values above too: whatever sets one sets it there.
	datePicker *DatePicker
	timePicker *TimePicker
	tabs       *SegmentedButton // built by the renderer

	// In a pop-up the picker is as tall as the tab it shows, and
	// onShownResized tells the pop-up when that changes (#2008).
	fitShown       bool
	onShownResized func()
}

// fitToShown makes the picker as tall as what it shows, the Date tab or
// the Time tab and the date picker's days or years, and has it call resized
// when that changes, for a pop-up to follow (#2008).
func (dt *DateTimePicker) fitToShown(resized func()) {
	dt.fitShown = true
	dt.onShownResized = resized
	dt.datePicker.fitToShown(resized)
	dt.timePicker.fitShown = true
}

// bottomMargin is the space under the page: none in a pop-up, where the
// page's own padding is enough above the buttons (#2008).
func (dt *DateTimePicker) bottomMargin() float32 {
	if dt.fitShown {
		return 0
	}
	return 4
}

var _ core.Disableable = (*DateTimePicker)(nil)

// Enable lets the picker, its two pickers and its tabs take input again.
func (dt *DateTimePicker) Enable() {
	dt.DisableableWidget.Enable()
	dt.makePickers()
	dt.datePicker.Enable()
	dt.timePicker.Enable()
	if dt.tabs != nil {
		dt.tabs.Enable()
	}
}

// Disable stops the picker, its two pickers and its tabs taking input. It is
// safe before the picker is drawn: the renderer disables the tabs it builds.
func (dt *DateTimePicker) Disable() {
	dt.DisableableWidget.Disable()
	dt.makePickers()
	dt.datePicker.Disable()
	dt.timePicker.Disable()
	if dt.tabs != nil {
		dt.tabs.Disable()
	}
}

// AccessibleRole returns [core.RoleGroup]; the embedded date and time
// pickers provide their own semantics.
func (dt *DateTimePicker) AccessibleRole() core.AccessibleRole { return core.RoleGroup }

// AccessibleLabel returns a localized "Select date & time".
func (dt *DateTimePicker) AccessibleLabel() string { return lang.L("Select date & time") }

// AccessibleValue returns the selected date and time in the locale's format.
func (dt *DateTimePicker) AccessibleValue() string {
	if dt.selected.IsZero() {
		return ""
	}
	return lang.FormatDateTime(dt.selected)
}

// AccessibleRange is not applicable to date+time pickers; it returns zeros.
func (dt *DateTimePicker) AccessibleRange() (min, max, current float64) { return 0, 0, 0 }

// NewDateTimePicker creates a new combined date+time picker.
//
// Since: 1.0
func NewDateTimePicker(selected time.Time, use24h bool, changed func(time.Time)) *DateTimePicker {
	dt := &DateTimePicker{selected: selected, use24Hour: use24h, onChanged: changed}
	dt.makePickers()
	dt.ExtendBaseWidget(dt)
	return dt
}

// Selected is the date and time picked last, or the zero time.
//
// Since: 2.0
func (dt *DateTimePicker) Selected() time.Time {
	own.Check()
	return dt.selected
}

// SetSelected picks a date and time, or none with the zero time, and shows its
// month. A date outside the limits is shown too. It reports the change as the
// user's own does. [DateTimePicker.SetSelectedSilently] doesn't.
//
// Since: 2.0
func (dt *DateTimePicker) SetSelected(moment time.Time) {
	if dt.setSelected(moment) {
		dt.fireChanged()
	}
}

// SetSelectedSilently is SetSelected without a report: no handler or listener is called.
//
// Since: 2.0
func (dt *DateTimePicker) SetSelectedSilently(moment time.Time) {
	dt.setSelected(moment)
}

func (dt *DateTimePicker) setSelected(moment time.Time) (changed bool) {
	own.Check()
	if sameTime(dt.selected, moment) {
		return false
	}
	dt.selected = moment
	dt.makePickers()
	dt.datePicker.SetSelectedSilently(moment)
	dt.timePicker.SetTimeSilently(moment.Hour(), moment.Minute())
	dt.stateChanged(tree.Paint)
	return true
}

// Use24Hour is whether the hours go to 23, with no AM and PM.
//
// Since: 2.0
func (dt *DateTimePicker) Use24Hour() bool {
	own.Check()
	return dt.use24Hour
}

// SetUse24Hour shows the hours up to 23, or up to 12 with AM and PM.
//
// Since: 2.0
func (dt *DateTimePicker) SetUse24Hour(use bool) {
	own.Check()
	if dt.use24Hour == use {
		return
	}
	dt.use24Hour = use
	dt.makePickers()
	dt.timePicker.SetUse24Hour(use)
	dt.stateChanged(tree.Layout)
}

// Min is the earliest date the user can pick, zero for 1 January 1900.
//
// Since: 2.0
func (dt *DateTimePicker) Min() time.Time {
	own.Check()
	return dt.min
}

// SetMin sets the earliest date the user can pick, as [DatePicker.SetMin] does.
// Only the date counts, not the time of day.
//
// Since: 2.0
func (dt *DateTimePicker) SetMin(date time.Time) {
	own.Check()
	if sameTime(dt.min, date) {
		return
	}
	dt.min = date
	dt.makePickers()
	dt.datePicker.SetMin(date)
	dt.stateChanged(tree.Paint)
}

// Max is the latest date the user can pick, zero for 31 December 2100.
//
// Since: 2.0
func (dt *DateTimePicker) Max() time.Time {
	own.Check()
	return dt.max
}

// SetMax sets the latest date the user can pick, as [DatePicker.SetMax] does.
// Only the date counts, not the time of day.
//
// Since: 2.0
func (dt *DateTimePicker) SetMax(date time.Time) {
	own.Check()
	if sameTime(dt.max, date) {
		return
	}
	dt.max = date
	dt.makePickers()
	dt.datePicker.SetMax(date)
	dt.stateChanged(tree.Paint)
}

// OnChanged is the handler [DateTimePicker.SetOnChanged] set, or nil.
//
// Since: 2.0
func (dt *DateTimePicker) OnChanged() func(time.Time) {
	own.Check()
	return dt.onChanged
}

// SetOnChanged sets the one function to call with the date and time that are
// picked, in place of the one it had. It belongs to whoever makes the widget;
// other code uses [DateTimePicker.AddChangedListener].
//
// Since: 2.0
func (dt *DateTimePicker) SetOnChanged(changed func(time.Time)) {
	own.Check()
	dt.onChanged = changed
}

// AddChangedListener adds a function to call with the date and time that are
// picked, after the handler and the listeners added before. The function it
// returns removes it.
//
// Since: 2.0
func (dt *DateTimePicker) AddChangedListener(changed func(time.Time)) (remove func()) {
	own.Check()
	return dt.changedListeners.Add(changed)
}

// fireChanged tells the handler and then the listeners.
func (dt *DateTimePicker) fireChanged() {
	if f := dt.onChanged; f != nil {
		f(dt.selected)
	}
	dt.changedListeners.Each(func(changed func(time.Time)) { changed(dt.selected) })
}

// makePickers makes the two pickers, if there are none yet. A DateTimePicker in an
// app's own widget comes without them.
func (dt *DateTimePicker) makePickers() {
	if dt.datePicker != nil {
		return
	}
	dt.datePicker = NewDatePicker(dt.selected, func(d time.Time) {
		dt.selected = time.Date(d.Year(), d.Month(), d.Day(),
			dt.selected.Hour(), dt.selected.Minute(), 0, 0, d.Location())
		dt.fireChanged()
	})
	dt.datePicker.min, dt.datePicker.max = dt.min, dt.max
	dt.timePicker = NewTimePicker(dt.selected.Hour(), dt.selected.Minute(), dt.use24Hour, func(hour, minute int) {
		dt.selected = time.Date(dt.selected.Year(), dt.selected.Month(), dt.selected.Day(),
			hour, minute, 0, 0, dt.selected.Location())
		dt.fireChanged()
	})
	dt.timePicker.Hide() // the date is the first page
}

// MinSize returns the minimum size for the date+time picker.
func (dt *DateTimePicker) MinSize() geo.Size {
	dt.ExtendBaseWidget(dt)
	return dt.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (dt *DateTimePicker) HeightForWidth(width float32) float32 {
	dt.ExtendBaseWidget(dt)
	return dt.BaseWidget.HeightForWidth(width)
}

// CreateRenderer returns a new renderer for the date+time picker.
func (dt *DateTimePicker) CreateRenderer() core.WidgetRenderer {
	dt.ExtendBaseWidget(dt)
	dt.makePickers()

	tabs := NewSegmentedButton([]string{lang.L("Date"), lang.L("Time")}, func(idx int) {
		if dt.Disabled() {
			return
		}
		if idx == 0 {
			dt.datePicker.Show()
			dt.timePicker.Hide()
		} else {
			dt.datePicker.Hide()
			dt.timePicker.Show()
		}
		dt.Refresh()
		if dt.fitShown && dt.onShownResized != nil {
			dt.onShownResized()
		}
	})
	if !dt.datePicker.Visible() {
		tabs.selected = 1 // the picker was drawn before, and is on this page
	}
	if dt.Disabled() {
		tabs.Disable()
	}
	dt.tabs = tabs

	return &dateTimePickerRenderer{
		picker:     dt,
		tabs:       tabs,
		datePicker: dt.datePicker,
		timePicker: dt.timePicker,
	}
}

// NewAutoDateTimePicker creates a combined date+time picker that auto-detects
// 12h/24h mode from the current locale.
//
// Since: 1.0
func NewAutoDateTimePicker(selected time.Time, changed func(time.Time)) *DateTimePicker {
	return NewDateTimePicker(selected, lang.Prefers24HourClock(), changed)
}

// ShowAutoDateTimePicker shows a combined date+time picker modal that
// auto-detects 12h/24h mode from the current locale.
//
// Since: 1.0
func ShowAutoDateTimePicker(selected time.Time, changed func(time.Time), c core.Canvas) {
	ShowDateTimePicker(selected, lang.Prefers24HourClock(), changed, c)
}

// ShowAutoDateTimePickerWithDirection is [ShowAutoDateTimePicker] with the
// direction the picker takes, as [ShowDateTimePickerWithDirection] describes.
//
// Since: 1.11
func ShowAutoDateTimePickerWithDirection(selected time.Time, changed func(time.Time), dir bellui.Direction, c core.Canvas) {
	ShowDateTimePickerWithDirection(selected, lang.Prefers24HourClock(), changed, dir, c)
}

// ShowDateTimePicker shows the combined picker as a modal dialog.
//
// Since: 1.0
func ShowDateTimePicker(selected time.Time, use24h bool, changed func(time.Time), c core.Canvas) {
	ShowDateTimePickerWithDirection(selected, use24h, changed, bellui.DirectionAuto, c)
}

// ShowDateTimePickerWithDirection is [ShowDateTimePicker] with the direction
// the picker takes, as [NavigationDrawer.Direction] describes it: the picker
// is shown on a canvas, outside any direction scope around the widget that
// opens it, so a scope does not reach it.
//
// Since: 1.11
func ShowDateTimePickerWithDirection(selected time.Time, use24h bool, changed func(time.Time), dir bellui.Direction, c core.Canvas) {
	picker := NewDateTimePicker(selected, use24h, nil)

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

// --- renderer ---

type dateTimePickerRenderer struct {
	picker     *DateTimePicker
	tabs       *SegmentedButton
	datePicker *DatePicker
	timePicker *TimePicker
}

func (r *dateTimePickerRenderer) MinSize() geo.Size {
	tabsMin := r.tabs.MinSize()
	dateMin := r.datePicker.MinSize()
	timeMin := r.timePicker.MinSize()
	contentW := geo.Max(dateMin.Width, timeMin.Width)
	contentH := geo.Max(dateMin.Height, timeMin.Height)
	if r.picker.fitShown { // as tall as the tab shown; the width stays (#2008)
		contentH = timeMin.Height
		if r.datePicker.Visible() {
			contentH = dateMin.Height
		}
	}
	return geo.NewSize(
		geo.Max(contentW, tabsMin.Width)+16,
		tabsMin.Height+8+contentH+r.picker.bottomMargin(), // as Layout uses it (#2008)
	)
}

func (r *dateTimePickerRenderer) Layout(size geo.Size) {
	tabsMin := r.tabs.MinSize()
	tabsW := geo.Min(tabsMin.Width, size.Width-16)
	r.tabs.Move(geo.NewPos((size.Width-tabsW)/2, 4))
	r.tabs.Resize(geo.NewSize(tabsW, tabsMin.Height))

	contentY := tabsMin.Height + 8
	contentH := size.Height - contentY - r.picker.bottomMargin()
	r.datePicker.Move(geo.NewPos(8, contentY))
	r.datePicker.Resize(geo.NewSize(size.Width-16, contentH))
	r.timePicker.Move(geo.NewPos(8, contentY))
	r.timePicker.Resize(geo.NewSize(size.Width-16, contentH))
}

func (r *dateTimePickerRenderer) Refresh() {
	r.tabs.Refresh()
	r.datePicker.Refresh()
	r.timePicker.Refresh()
	canvas.Refresh(r.picker.super())
}

// Destroy has nothing to release: the child tabs and pickers are CanvasObjects
// returned by Objects and torn down by the framework's destroy walk. The modal
// popup that hosts the picker is caller-scoped (ShowDateTimePicker), not owned here.
func (r *dateTimePickerRenderer) Destroy() {}

func (r *dateTimePickerRenderer) Objects() []core.CanvasObject {
	return []core.CanvasObject{r.tabs, r.datePicker, r.timePicker}
}
