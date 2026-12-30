package widget

import (
	"fmt"
	"image/color"
	"math"

	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	internalWidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/theme"
)

// TimePicker is an MD3-compliant time picker with a clock dial.
//
// A disabled picker keeps showing its time in the disabled colours and takes
// no input: no dial tap or drag, no hour, minute or AM/PM field, no keys or
// typed digits, no focus (#1213).
//
// Since: 1.0
type TimePicker struct {
	DisableableWidget
	hour, minute int // always a time of day
	use24Hour    bool

	onChanged        func(hour, minute int)
	changedListeners listen.List[func(hour, minute int)]

	selectingMinute bool

	focused    bool
	focusField int // keyboard cursor: which header field is focused (pre-rebrand tracker #543)

	// Direct digit-entry buffer (pre-rebrand tracker #549): the pending tens digit of a two-digit
	// value being typed into the focused hour/minute field. hasPartial gates
	// it so a buffered 0 is distinguishable from "no partial".
	partial    int
	hasPartial bool

	fitShown bool // in a pop-up: a smaller bottom padding (#2008)
}

// Keyboard focus fields, in left-to-right header order.
const (
	tpFieldHour = iota
	tpFieldMinute
	tpFieldAM
	tpFieldPM
)

var (
	_ event.Focusable  = (*TimePicker)(nil)
	_ core.Disableable = (*TimePicker)(nil)
)

// Disable stops the picker taking input and draws it in the disabled colours.
// A half-typed hour or minute is discarded, so enabling it again starts
// clean.
func (t *TimePicker) Disable() {
	onMain(t.clearPartial)
	t.DisableableWidget.Disable()
}

// FocusGained is called when the picker gains keyboard focus; the field
// cursor starts on whichever of hour/minute the dial is selecting.
func (t *TimePicker) FocusGained() {
	t.focused = true
	if t.selectingMinute {
		t.focusField = tpFieldMinute
	} else {
		t.focusField = tpFieldHour
	}
	t.Refresh()
}

// FocusLost is called when the picker loses keyboard focus.
func (t *TimePicker) FocusLost() {
	t.focused = false
	t.Refresh()
}

// TypedRune drives direct digit entry (pre-rebrand tracker #549): typed digits accumulate into the
// focused hour or minute field. A first digit that could still be the tens place
// of a valid two-digit value (hour "1"/"2" in 24h, "0"/"1" in 12h; minute "0".."5")
// is buffered to await a second digit; any other digit commits immediately as a
// leading-zero value and auto-advances (hour to minute). A second digit forms the
// two-digit number, clamps to the valid range and commits. In 12h mode, "A"/"P"
// (case-insensitive) set the meridiem. The advance and commit are deterministic
// (no wall-clock timeout), so behaviour is fully reproducible.
func (t *TimePicker) TypedRune(r rune) {
	if t.Disabled() {
		return
	}
	if !t.use24Hour {
		switch r {
		case 'a', 'A':
			t.clearPartial()
			t.setMeridiem(false)
			return
		case 'p', 'P':
			t.clearPartial()
			t.setMeridiem(true)
			return
		}
	}
	if r < '0' || r > '9' {
		return
	}
	d := int(r - '0')
	switch t.focusField {
	case tpFieldHour:
		t.typeHourDigit(d)
	case tpFieldMinute:
		t.typeMinuteDigit(d)
	}
}

// typeHourDigit feeds one digit into the hour field.
func (t *TimePicker) typeHourDigit(d int) {
	if t.hasPartial {
		t.commitHour(t.partial*10 + d)
		return
	}
	maxTens := 1 // 12h hours 01-12 have tens digit 0 or 1.
	if t.use24Hour {
		maxTens = 2 // 24h hours 00-23 have tens digit 0, 1 or 2.
	}
	if d <= maxTens {
		// Could still be the tens digit; wait for a second digit.
		t.partial = d
		t.hasPartial = true
		t.Refresh()
		return
	}
	t.commitHour(d)
}

// commitHour clamps and stores a fully-typed hour value, then auto-advances to
// the minute field.
func (t *TimePicker) commitHour(v int) {
	if t.use24Hour {
		if v > 23 {
			v = 23
		}
		t.hour = v
	} else {
		t.setHour12(v)
	}
	t.clearPartial()
	t.fireChanged()
	// Auto-advance to the minute field so "1437" flows straight through.
	t.focusField = tpFieldMinute
	t.selectingMinute = true
	t.Refresh()
}

// setHour12 stores a 1-12 clock hour into the 24h-based Hour field, preserving
// the current AM/PM meridiem.
func (t *TimePicker) setHour12(h12 int) {
	if h12 < 1 {
		h12 = 1
	}
	if h12 > 12 {
		h12 = 12
	}
	pm := t.hour >= 12
	h := h12 % 12 // 12 o'clock maps to 0.
	if pm {
		h += 12
	}
	t.hour = h
}

// typeMinuteDigit feeds one digit into the minute field.
func (t *TimePicker) typeMinuteDigit(d int) {
	if t.hasPartial {
		v := t.partial*10 + d
		if v > 59 {
			v = 59
		}
		t.minute = v
		t.clearPartial()
		t.fireChanged()
		t.Refresh()
		return
	}
	if d <= 5 {
		// Could still be the tens digit (00-59); wait for a second digit.
		t.partial = d
		t.hasPartial = true
		t.Refresh()
		return
	}
	// 6-9 cannot be a tens digit; commit immediately as 0d.
	t.minute = d
	t.clearPartial()
	t.fireChanged()
	t.Refresh()
}

// HandlesEscape reports whether Escape belongs to this picker: it discards a
// half-typed value, so it only claims the key while one is buffered. With
// nothing pending, Escape closes the dialog the picker is usually shown in.
//
// Since: 1.0
func (t *TimePicker) HandlesEscape() bool {
	return t.hasPartial && !t.Disabled()
}

// clearPartial discards any pending tens digit.
func (t *TimePicker) clearPartial() {
	t.partial = 0
	t.hasPartial = false
}

// TypedKey drives the picker from the keyboard (pre-rebrand tracker #543): Left/Right move
// between the hour, minute and (12h mode) AM/PM fields, Up/Down adjust the
// focused field — hour and minute wrap, AM/PM toggles — and Enter/Space
// activates it like a tap (switching the dial or setting the meridiem).
func (t *TimePicker) TypedKey(ev *event.KeyEvent) {
	if t.Disabled() {
		return
	}
	switch ev.Name {
	case event.KeyLeft:
		t.moveFocusField(-1)
	case event.KeyRight:
		t.moveFocusField(1)
	case event.KeyUp:
		t.adjustFocusField(1)
	case event.KeyDown:
		t.adjustFocusField(-1)
	case event.KeyReturn, event.KeyEnter, event.KeySpace:
		switch t.focusField {
		case tpFieldHour:
			t.selectingMinute = false
			t.Refresh()
		case tpFieldMinute:
			t.selectingMinute = true
			t.Refresh()
		case tpFieldAM:
			t.setMeridiem(false)
		case tpFieldPM:
			t.setMeridiem(true)
		}
	case event.KeyEscape:
		// Discard a partial digit entry (pre-rebrand tracker #549); the committed value and the
		// dial that follows it are left untouched.
		t.clearPartial()
		t.Refresh()
	}
}

func (t *TimePicker) moveFocusField(dir int) {
	t.clearPartial() // moving the cursor discards a pending digit (pre-rebrand tracker #549)
	last := tpFieldMinute
	if !t.use24Hour {
		last = tpFieldPM
	}
	f := t.focusField + dir
	if f < tpFieldHour {
		f = tpFieldHour
	}
	if f > last {
		f = last
	}
	t.focusField = f
	// Keep the dial on the field the cursor is over, so Up/Down feedback
	// is visible on the clock face too.
	switch f {
	case tpFieldHour:
		t.selectingMinute = false
	case tpFieldMinute:
		t.selectingMinute = true
	}
	t.Refresh()
}

func (t *TimePicker) adjustFocusField(delta int) {
	switch t.focusField {
	case tpFieldHour:
		t.hour = (t.hour + delta + 24) % 24
	case tpFieldMinute:
		t.minute = (t.minute + delta + 60) % 60
	case tpFieldAM, tpFieldPM:
		t.setMeridiem(t.hour < 12) // toggle
		return
	}
	t.Refresh()
	t.fireChanged()
}

// setMeridiem forces the hour into AM (pm false) or PM (pm true).
func (t *TimePicker) setMeridiem(pm bool) {
	switch {
	case pm && t.hour < 12:
		t.hour += 12
	case !pm && t.hour >= 12:
		t.hour -= 12
	default:
		t.Refresh()
		return
	}
	t.Refresh()
	t.fireChanged()
}

// NewTimePicker creates a new MD3 time picker.
//
// Since: 1.0
func NewTimePicker(hour, minute int, use24h bool, changed func(hour, minute int)) *TimePicker {
	hour, minute = timeOfDay(hour, minute)
	t := &TimePicker{hour: hour, minute: minute, use24Hour: use24h, onChanged: changed}
	t.ExtendBaseWidget(t)
	return t
}

// Hour is the hour picked, from 0 to 23 with either clock.
//
// Since: 2.0
func (t *TimePicker) Hour() int {
	own.Check()
	return t.hour
}

// Minute is the minute picked, from 0 to 59.
//
// Since: 2.0
func (t *TimePicker) Minute() int {
	own.Check()
	return t.minute
}

// SetTime picks a time of day: an hour from 0 to 23 and a minute from 0 to 59. One
// outside them becomes the nearest inside. It reports the change as the user's
// own does. [TimePicker.SetTimeSilently] doesn't.
//
// Since: 2.0
func (t *TimePicker) SetTime(hour, minute int) {
	if t.setTime(hour, minute) {
		t.fireChanged()
	}
}

// SetTimeSilently is SetTime without a report: no handler or listener is called.
//
// Since: 2.0
func (t *TimePicker) SetTimeSilently(hour, minute int) {
	t.setTime(hour, minute)
}

func (t *TimePicker) setTime(hour, minute int) (changed bool) {
	own.Check()
	hour, minute = timeOfDay(hour, minute)
	if t.hour == hour && t.minute == minute {
		return false
	}
	t.hour, t.minute = hour, minute
	t.clearPartial() // a digit typed belongs to the time there was
	t.stateChanged(tree.Paint)
	return true
}

func timeOfDay(hour, minute int) (int, int) {
	return min(max(hour, 0), 23), min(max(minute, 0), 59)
}

// Use24Hour is whether the hours go to 23, with no AM and PM.
//
// Since: 2.0
func (t *TimePicker) Use24Hour() bool {
	own.Check()
	return t.use24Hour
}

// SetUse24Hour shows the hours up to 23, or up to 12 with AM and PM.
//
// Since: 2.0
func (t *TimePicker) SetUse24Hour(use bool) {
	own.Check()
	if t.use24Hour == use {
		return
	}
	t.use24Hour = use
	t.clearPartial()
	if use {
		t.focusField = min(t.focusField, tpFieldMinute) // there is no AM or PM now
	}
	t.stateChanged(tree.Layout)
}

// OnChanged is the handler [TimePicker.SetOnChanged] set, or nil.
//
// Since: 2.0
func (t *TimePicker) OnChanged() func(hour, minute int) {
	own.Check()
	return t.onChanged
}

// SetOnChanged sets the one function to call with the hour and the minute that
// are picked, in place of the one it had. It belongs to whoever makes the widget;
// other code uses [TimePicker.AddChangedListener].
//
// Since: 2.0
func (t *TimePicker) SetOnChanged(changed func(hour, minute int)) {
	own.Check()
	t.onChanged = changed
}

// AddChangedListener adds a function to call with the hour and the minute that
// are picked, after the handler and the listeners added before. The function it
// returns removes it.
//
// Since: 2.0
func (t *TimePicker) AddChangedListener(changed func(hour, minute int)) (remove func()) {
	own.Check()
	return t.changedListeners.Add(changed)
}

// fireChanged tells the handler and then the listeners.
func (t *TimePicker) fireChanged() {
	if f := t.onChanged; f != nil {
		f(t.hour, t.minute)
	}
	t.changedListeners.Each(func(changed func(hour, minute int)) { changed(t.hour, t.minute) })
}

// AccessibleRole returns [core.RoleGroup]; the hour/minute controls inside
// provide their own semantics.
func (t *TimePicker) AccessibleRole() core.AccessibleRole { return core.RoleGroup }

// AccessibleLabel returns a localized "Select time".
func (t *TimePicker) AccessibleLabel() string { return lang.L("Select time") }

// AccessibleValue returns the chosen time in the locale's format.
func (t *TimePicker) AccessibleValue() string {
	return lang.FormatTime(t.hour, t.minute)
}

// AccessibleRange is not applicable to time pickers; it returns zeros.
func (t *TimePicker) AccessibleRange() (min, max, current float64) { return 0, 0, 0 }

// MinSize returns the minimum size for the time picker.
func (t *TimePicker) MinSize() geo.Size {
	t.ExtendBaseWidget(t)
	return t.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (t *TimePicker) HeightForWidth(width float32) float32 {
	t.ExtendBaseWidget(t)
	return t.BaseWidget.HeightForWidth(width)
}

// CreateRenderer returns a new renderer for the time picker.
func (t *TimePicker) CreateRenderer() core.WidgetRenderer {
	t.ExtendBaseWidget(t)

	bg := canvas.NewRectangle(color.Transparent)
	titleLabel := canvas.NewText(lang.L("Select time"), color.White)

	// Hour/minute display buttons (pre-rebrand tracker #543): real widgets, so they are
	// accessible nodes and receive their own taps.
	hourBtn := newTimePickerButton(core.RoleTab, lang.L("Hour"), func() {
		t.selectingMinute = false
		t.focusField = tpFieldHour
		t.Refresh()
	})
	// Screen-reader adjust (TalkBack / VoiceOver swipe up-down) on the hour
	// field, mirroring the keyboard Up/Down path (pre-rebrand tracker #796). The hour wraps through
	// the full 0–23 range in both 12h and 24h modes, matching adjustFocusField.
	hourBtn.onAdjust = func(delta int) {
		if t.Disabled() {
			return
		}
		t.hour = (t.hour + delta + 24) % 24
		t.Refresh()
		t.fireChanged()
	}
	minuteBtn := newTimePickerButton(core.RoleTab, lang.L("Minute"), func() {
		t.selectingMinute = true
		t.focusField = tpFieldMinute
		t.Refresh()
	})
	minuteBtn.onAdjust = func(delta int) {
		if t.Disabled() {
			return
		}
		t.minute = (t.minute + delta + 60) % 60
		t.Refresh()
		t.fireChanged()
	}

	colonText := canvas.NewText(":", color.White)
	style := colonText.TextStyle()
	style.Bold = true
	colonText.SetTextStyle(style)

	// AM/PM buttons (only for 12-hour mode).
	amBtn := newTimePickerButton(core.RoleRadioButton, lang.L("AM"), func() {
		t.focusField = tpFieldAM
		t.setMeridiem(false)
	})
	amBtn.label.SetText(lang.L("AM"))
	pmBtn := newTimePickerButton(core.RoleRadioButton, lang.L("PM"), func() {
		t.focusField = tpFieldPM
		t.setMeridiem(true)
	})
	pmBtn.label.SetText(lang.L("PM"))
	for _, b := range [...]*timePickerButton{hourBtn, minuteBtn, amBtn, pmBtn} {
		b.disabled = t.Disabled
	}
	ampmBorder := canvas.NewRectangle(color.Transparent)

	// Clock dial.
	clockFace := &canvas.Circle{}
	selectorArm := canvas.NewLine(color.White)
	selectorArm.SetStrokeWidth(2)
	selectorDot := &canvas.Circle{}
	centerDot := &canvas.Circle{}

	// Number labels on the clock. 24 slots so the 24-hour dial can render two
	// concentric rings (outer 1–12, inner 00 and 13–23, pre-rebrand tracker #804); the 12h and
	// minute dials use only the first 12 and hide the rest.
	clockLabels := make([]*canvas.Text, 24)
	for i := range clockLabels {
		l := canvas.NewText("", color.White)
		l.SetAlignment(bellui.TextAlignCenter)
		clockLabels[i] = l
	}

	// Selected number background circle.
	selectedBg := &canvas.Circle{}

	var objects []core.CanvasObject
	objects = append(objects, bg, titleLabel, hourBtn, colonText, minuteBtn)
	objects = append(objects, ampmBorder, amBtn, pmBtn)
	objects = append(objects, clockFace, selectorArm, centerDot, selectedBg, selectorDot)
	for _, l := range clockLabels {
		objects = append(objects, l)
	}

	r := &timePickerRenderer{
		BaseRenderer: internalWidget.NewBaseRenderer(objects),
		bg:           bg,
		titleLabel:   titleLabel,
		colonText:    colonText,
		hourBtn:      hourBtn,
		minuteBtn:    minuteBtn,
		amBtn:        amBtn,
		pmBtn:        pmBtn,
		ampmBorder:   ampmBorder,
		clockFace:    clockFace,
		selectorArm:  selectorArm,
		selectorDot:  selectorDot,
		centerDot:    centerDot,
		clockLabels:  clockLabels,
		selectedBg:   selectedBg,
		picker:       t,
	}
	r.Refresh()
	return r
}

// Tapped handles taps on the clock face; the header fields (hour, minute,
// AM/PM) are widgets that receive their own taps (pre-rebrand tracker #543).
func (t *TimePicker) Tapped(e *event.PointEvent) {
	if e == nil || t.Disabled() {
		return
	}

	tr := t.getRenderer()
	if tr == nil {
		return
	}

	t.handleClockInteraction(e.Position, tr, true)
}

// Dragged handles drag events on the clock dial.
func (t *TimePicker) Dragged(e *event.DragEvent) {
	if e == nil || t.Disabled() {
		return
	}
	tr := t.getRenderer()
	if tr == nil {
		return
	}
	t.handleClockInteraction(e.Position, tr, false)
}

// ClaimsDrag takes every touch drag while the picker is enabled: the dial
// follows the finger around it, in both directions. A disabled picker leaves
// every drag to the scroll around it, as a disabled Slider does
// (event.DragClaimer, #1266).
func (t *TimePicker) ClaimsDrag(geo.Delta) bool {
	return !t.Disabled()
}

// DragEnd is called when the drag finishes.
func (t *TimePicker) DragEnd() {}

func (t *TimePicker) getRenderer() *timePickerRenderer {
	r := cache.Renderer(t.super())
	if r == nil {
		return nil
	}
	tr, _ := r.(*timePickerRenderer)
	return tr
}

// handleClockInteraction processes a position on the clock dial.
// autoAdvance controls whether to switch from hour→minute mode after selection.
func (t *TimePicker) handleClockInteraction(pos geo.Position, tr *timePickerRenderer, autoAdvance bool) {
	cx := tr.clockCenterX
	cy := tr.clockCenterY
	radius := tr.clockRadius

	dx := pos.X - cx
	dy := pos.Y - cy
	dist := float32(math.Sqrt(float64(dx*dx + dy*dy)))

	if dist > radius+30 || dist < 10 {
		return // outside clock face or too close to center
	}

	// Calculate angle: 0 = 12 o'clock, clockwise.
	angle := math.Atan2(float64(dx), float64(-dy))
	if angle < 0 {
		angle += 2 * math.Pi
	}

	if t.selectingMinute {
		minute := int(math.Round(angle/(2*math.Pi)*60)) % 60
		t.minute = minute
		t.fireChanged()
	} else {
		hourVal := int(math.Round(angle/(2*math.Pi)*12)) % 12
		if hourVal == 0 {
			hourVal = 12
		}
		if t.use24Hour {
			if dist < radius*0.65 {
				if hourVal == 12 {
					hourVal = 0
				} else {
					hourVal += 12
				}
			}
		} else {
			isPM := t.hour >= 12
			if isPM {
				if hourVal != 12 {
					hourVal += 12
				}
			} else {
				if hourVal == 12 {
					hourVal = 0
				}
			}
		}
		t.hour = hourVal
		if autoAdvance {
			t.selectingMinute = true
		}
		t.fireChanged()
	}

	t.Refresh()
}

// selected24HourLabelIndex maps an hour (0–23) to its clock-label slot in the
// two-ring 24h dial: the outer ring (hours 1–12) uses indices 0–11, and the
// inner ring (13–23, then 00) uses indices 12–23 (00 sits at the top, index 23).
func selected24HourLabelIndex(hour int) int {
	if hour >= 1 && hour <= 12 {
		return hour - 1 // outer ring
	}
	if hour == 0 {
		return 23 // 00 at the 12-o'clock inner position
	}
	return hour - 1 // 13→12 … 23→22
}

// NewAutoTimePicker creates a time picker that auto-detects 12h/24h mode
// from the current locale.
//
// Since: 1.0
func NewAutoTimePicker(hour, minute int, changed func(hour, minute int)) *TimePicker {
	return NewTimePicker(hour, minute, lang.Prefers24HourClock(), changed)
}

// ShowAutoTimePicker shows a time picker modal that auto-detects 12h/24h mode.
//
// Since: 1.0
func ShowAutoTimePicker(hour, minute int, changed func(hour, minute int), c core.Canvas) {
	ShowTimePicker(hour, minute, lang.Prefers24HourClock(), changed, c)
}

// ShowAutoTimePickerWithDirection is [ShowAutoTimePicker] with the direction
// the picker takes, as [ShowTimePickerWithDirection] describes.
//
// Since: 1.11
func ShowAutoTimePickerWithDirection(hour, minute int, changed func(hour, minute int), dir bellui.Direction, c core.Canvas) {
	ShowTimePickerWithDirection(hour, minute, lang.Prefers24HourClock(), changed, dir, c)
}

// ShowTimePicker shows the time picker as a modal dialog.
//
// Since: 1.0
func ShowTimePicker(hour, minute int, use24h bool, changed func(hour, minute int), c core.Canvas) {
	ShowTimePickerWithDirection(hour, minute, use24h, changed, bellui.DirectionAuto, c)
}

// ShowTimePickerWithDirection is [ShowTimePicker] with the direction the
// picker takes, as [NavigationDrawer.Direction] describes it: the picker is
// shown on a canvas, outside any direction scope around the widget that opens
// it, so a scope does not reach it.
//
// Since: 1.11
func ShowTimePickerWithDirection(hour, minute int, use24h bool, changed func(hour, minute int), dir bellui.Direction, c core.Canvas) {
	picker := NewTimePicker(hour, minute, use24h, nil)

	var popUp *PopUp
	okBtn := &Button{text: lang.L("OK"), style: ButtonStyleFilled, onTapped: func() {
		if changed != nil {
			changed(picker.hour, picker.minute)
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

// --- internal header buttons ---

// timePickerButton is one tap target in the time picker header — the hour
// and minute displays and the AM/PM toggles. Promoting them to widgets
// makes each an accessible semantic node and a real hit-test target
// instead of picker-level coordinate math (pre-rebrand tracker #543).
type timePickerButton struct {
	BaseWidget
	pressTarget
	bg    *canvas.Rectangle
	label *canvas.Text

	role     core.AccessibleRole
	name     string
	selected bool
	focused  bool // the picker's keyboard field cursor is on this button
	onTap    func()
	onAdjust func(delta int) // set for value fields (hour/minute); enables a11y increment/decrement
	disabled func() bool     // the picker's Disabled: a field of a disabled picker takes no tap
}

// active reports whether the button takes a tap: it has a handler and its
// picker is not disabled.
func (b *timePickerButton) active() bool {
	return b.onTap != nil && (b.disabled == nil || !b.disabled())
}

func newTimePickerButton(role core.AccessibleRole, name string, onTap func()) *timePickerButton {
	b := &timePickerButton{role: role, name: name, onTap: onTap}
	b.bg = canvas.NewRectangle(color.Transparent)
	b.label = canvas.NewText("", color.White)
	b.label.SetAlignment(bellui.TextAlignCenter)
	style := b.label.TextStyle()
	style.Bold = true
	b.label.SetTextStyle(style)
	b.ExtendBaseWidget(b)
	return b
}

func (b *timePickerButton) CreateRenderer() core.WidgetRenderer {
	b.ExtendBaseWidget(b)
	return &timePickerButtonRenderer{
		BaseRenderer: internalWidget.NewBaseRenderer([]core.CanvasObject{b.bg, internalWidget.AttachPress(&b.pressTarget, b.pressShape), b.label}),
		btn:          b,
	}
}

func (b *timePickerButton) Tapped(ev *event.PointEvent) {
	if b.active() {
		internalWidget.TapPress(&b.pressTarget, ev)
		b.onTap()
	}
}

// HoverIn does nothing: the button is Hoverable for HoverOut.
func (b *timePickerButton) HoverIn(*event.HoverEvent) {}

// HoverMoved does nothing.
func (b *timePickerButton) HoverMoved(*event.HoverEvent) {}

// HoverOut ends a press the pointer took off the button: it gets no MouseUp
// for a release elsewhere.
func (b *timePickerButton) HoverOut() {
	internalWidget.CancelPress(&b.pressTarget)
}

// pressShape is the whole button, with its background's corners, in its
// label's colour (#1091).
func (b *timePickerButton) pressShape() (internalWidget.PressShape, bool) {
	if !b.active() {
		return internalWidget.PressShape{}, false
	}
	return internalWidget.PressShape{
		Size:         b.Size(),
		CornerRadius: b.bg.CornerRadius(),
		Content:      b.label.Color(),
	}, true
}

// AccessibleRole returns the role given at construction: [core.RoleTab] for
// the hour/minute pair (one of two dial modes), [core.RoleRadioButton] for
// AM/PM (one-of-two meridiem).
func (b *timePickerButton) AccessibleRole() core.AccessibleRole { return b.role }

// AccessibleLabel returns the localized field name plus the displayed value.
func (b *timePickerButton) AccessibleLabel() string {
	if b.label.Text() == "" || b.name == b.label.Text() {
		return b.name
	}
	return b.name + " " + b.label.Text()
}

// AccessibleState reports selection (as checked for the AM/PM radio pair)
// and the picker's keyboard focus.
func (b *timePickerButton) AccessibleState() core.AccessibleState {
	var state core.AccessibleState
	if b.selected {
		if b.role == core.RoleRadioButton {
			state |= core.StateChecked
		} else {
			state |= core.StateSelected
		}
	}
	if b.focused {
		state |= core.StateFocused
	}
	if b.disabled != nil && b.disabled() {
		state |= core.StateDisabled
	}
	return state
}

// AccessibleActions returns the "select" action, plus "increment"/"decrement"
// for value fields (hour/minute) so a screen reader can adjust the time without
// the clock dial or a physical keyboard (pre-rebrand tracker #796).
func (b *timePickerButton) AccessibleActions() []core.AccessibleAction {
	actions := []core.AccessibleAction{{Name: core.ActionSelect, Description: "Select this field"}}
	if b.onAdjust != nil {
		actions = append(
			actions,
			core.AccessibleAction{Name: core.ActionIncrement, Description: "Increase the value"},
			core.AccessibleAction{Name: core.ActionDecrement, Description: "Decrease the value"},
		)
	}
	return actions
}

// PerformAccessibleAction activates the button like a tap would, or adjusts the
// field value for the increment/decrement actions.
func (b *timePickerButton) PerformAccessibleAction(name string) {
	switch name {
	case core.ActionSelect:
		b.Tapped(nil)
	case core.ActionIncrement:
		if b.onAdjust != nil {
			b.onAdjust(1)
		}
	case core.ActionDecrement:
		if b.onAdjust != nil {
			b.onAdjust(-1)
		}
	}
}

type timePickerButtonRenderer struct {
	internalWidget.BaseRenderer
	btn *timePickerButton
}

func (r *timePickerButtonRenderer) MinSize() geo.Size { return geo.Size{} }

func (r *timePickerButtonRenderer) Layout(size geo.Size) {
	r.btn.bg.Resize(size)
	labelH := r.btn.label.MinSize().Height
	r.btn.label.Move(geo.NewPos(0, (size.Height-labelH)/2))
	r.btn.label.Resize(geo.NewSize(size.Width, labelH))
}

func (r *timePickerButtonRenderer) Refresh() {
	r.btn.bg.Refresh()
	r.btn.label.Refresh()
	r.Layout(r.btn.Size())
}

// --- renderer ---

// sizes returns theme-derived layout dimensions for the time picker.
func (r *timePickerRenderer) sizes() (dialSize, padding, headerH, timeBoxW, timeBoxH, ampmW, ampmH, bubbleSize float32) {
	th := r.picker.Theme()
	bubbleSize = th.Size(theme.SizeNameIconButtonSize)
	dialSize = bubbleSize * 6.4
	padding = th.Size(theme.SizeNamePadding) * 4
	timeBoxW = bubbleSize * 1.4
	timeBoxH = bubbleSize * 1.8
	ampmW = bubbleSize * 1.3
	ampmH = bubbleSize * 0.9
	// Header must span: title (20px offset) + time boxes + gap,
	// regardless of how small padding is (e.g. dense theme).
	titleOffset := float32(20)
	headerH = titleOffset + timeBoxH + 8
	return
}

type timePickerRenderer struct {
	internalWidget.BaseRenderer
	bg          *canvas.Rectangle
	titleLabel  *canvas.Text
	colonText   *canvas.Text
	hourBtn     *timePickerButton
	minuteBtn   *timePickerButton
	amBtn       *timePickerButton
	pmBtn       *timePickerButton
	ampmBorder  *canvas.Rectangle
	clockFace   *canvas.Circle
	selectorArm *canvas.Line
	selectorDot *canvas.Circle
	centerDot   *canvas.Circle
	clockLabels []*canvas.Text
	selectedBg  *canvas.Circle
	picker      *TimePicker

	// Cached layout values for hit testing.
	clockCenterX float32
	clockCenterY float32
	clockRadius  float32
}

// MinSize is the wider of the dial and the header row, each with the
// picker's padding on both sides. The AM/PM selector sits in the header row,
// after the minute box, not beside the dial, so it only counts through the
// header's width (#1421: counting it beside the dial made the 12-hour picker
// 364 wide, wider than a 360 dp phone).
func (r *timePickerRenderer) MinSize() geo.Size {
	dialSize, padding, headerH, timeBoxW, _, ampmW, _, _ := r.sizes()
	w := dialSize + padding*2
	_, _, mx, ampmX := headerXs(padding, timeBoxW)
	headerRight := mx + timeBoxW
	if !r.picker.use24Hour {
		headerRight = ampmX + ampmW
	}
	w = geo.Max(w, headerRight+padding)
	bottom := padding
	if r.picker.fitShown { // the pop-up's background: only a gap (#2008)
		bottom = popUpPickerBottom
	}
	h := padding + headerH + dialSize + bottom
	return geo.NewSize(w, h)
}

// headerXs returns the x of the hour box, the colon, the minute box and the
// AM/PM selector in the header row. Layout places them there and MinSize
// measures the row from them, so the two cannot drift apart.
func headerXs(padding, timeBoxW float32) (hx, colonX, mx, ampmX float32) {
	hx = padding
	colonX = hx + timeBoxW + 2
	mx = colonX + 16
	ampmX = mx + timeBoxW + 12
	return hx, colonX, mx, ampmX
}

func (r *timePickerRenderer) Layout(size geo.Size) {
	dialSize, padding, headerH, timeBoxW, timeBoxH, ampmW, ampmH, _ := r.sizes()

	r.bg.Resize(size)

	// Title, at the leading edge. Sized to its text, as the colon is, so
	// the alignment a right-to-left direction flips has nothing to move them
	// within: unsized, the title ran off the picker's left edge and the
	// colon slid into the hour box. The time itself and the dial read the
	// same in either direction, as clocks do.
	titleSize := r.titleLabel.MinSize()
	titleX := padding
	if isRTLAt(r.picker) {
		titleX = size.Width - padding - titleSize.Width
	}
	r.titleLabel.Move(geo.NewPos(titleX, padding))
	r.titleLabel.Resize(titleSize)

	// Time display buttons.
	timeY := padding + 20
	hx, colonX, mx, ampmX := headerXs(padding, timeBoxW)
	r.hourBtn.Move(geo.NewPos(hx, timeY))
	r.hourBtn.Resize(geo.NewSize(timeBoxW, timeBoxH))

	r.colonText.Move(geo.NewPos(colonX, timeY+8))
	r.colonText.Resize(r.colonText.MinSize())

	r.minuteBtn.Move(geo.NewPos(mx, timeY))
	r.minuteBtn.Resize(geo.NewSize(timeBoxW, timeBoxH))

	// AM/PM — vertically centered alongside the time buttons.
	if !r.picker.use24Hour {
		ampmTotalH := ampmH * 2
		ampmY := timeY + (timeBoxH-ampmTotalH)/2
		r.ampmBorder.Move(geo.NewPos(ampmX, ampmY))
		r.ampmBorder.Resize(geo.NewSize(ampmW, ampmTotalH))
		r.amBtn.Move(geo.NewPos(ampmX, ampmY))
		r.amBtn.Resize(geo.NewSize(ampmW, ampmH))
		r.pmBtn.Move(geo.NewPos(ampmX, ampmY+ampmH))
		r.pmBtn.Resize(geo.NewSize(ampmW, ampmH))
		r.ampmBorder.Show()
		r.amBtn.Show()
		r.pmBtn.Show()
	} else {
		r.ampmBorder.Hide()
		r.amBtn.Hide()
		r.pmBtn.Hide()
	}

	// Clock dial.
	dialY := padding + headerH
	dialX := (size.Width - dialSize) / 2
	r.clockFace.Move(geo.NewPos(dialX, dialY))
	r.clockFace.Resize(geo.NewSize(dialSize, dialSize))

	cx := dialX + dialSize/2
	cy := dialY + dialSize/2
	r.clockCenterX = cx
	r.clockCenterY = cy

	radius := dialSize/2 - 20
	r.clockRadius = radius

	// Center dot.
	r.centerDot.Move(geo.NewPos(cx-4, cy-4))
	r.centerDot.Resize(geo.NewSize(8, 8))

	// Layout clock labels and selector.
	r.layoutClockNumbers(cx, cy, radius)
}

func (r *timePickerRenderer) placeClockLabel(i int, text string, nx, ny, bubbleSize float32) {
	r.clockLabels[i].SetText(text)
	// Use full bubble width for horizontal centering (TextAlignCenter handles it).
	// Vertically center the text's actual height at the angular position.
	textH := r.clockLabels[i].MinSize().Height
	r.clockLabels[i].Move(geo.NewPos(nx-bubbleSize/2, ny-textH/2))
	r.clockLabels[i].Resize(geo.NewSize(bubbleSize, textH))
}

func (r *timePickerRenderer) layoutClockNumbers(cx, cy, radius float32) {
	_, _, _, _, _, _, _, bubbleSize := r.sizes()
	picker := r.picker

	innerRadius := radius * 0.6

	var selectedAngle float64
	var selectedRadius float32
	active := 12 // number of clock labels used by the current mode

	if picker.selectingMinute {
		for i := 0; i < 12; i++ {
			angle := float64(i) / 12.0 * 2 * math.Pi
			nx := cx + radius*float32(math.Sin(angle))
			ny := cy - radius*float32(math.Cos(angle))
			r.placeClockLabel(i, fmt.Sprintf("%02d", i*5), nx, ny, bubbleSize)
		}
		selectedAngle = float64(picker.minute) / 60.0 * 2 * math.Pi
		selectedRadius = radius
	} else if picker.use24Hour {
		// MD3 24h dial: two concentric rings. Outer ring 1–12 at full radius
		// (label indices 0–11); inner ring 13–23 and 00 at 0.6× radius (label
		// indices 12–23), placed at o'clock positions 1..12 with 00 at the top.
		active = 24
		for i := 0; i < 12; i++ {
			angle := float64(i+1) / 12.0 * 2 * math.Pi
			nx := cx + radius*float32(math.Sin(angle))
			ny := cy - radius*float32(math.Cos(angle))
			r.placeClockLabel(i, fmt.Sprintf("%d", i+1), nx, ny, bubbleSize)
		}
		for p := 1; p <= 12; p++ {
			hourVal := p + 12
			if hourVal == 24 {
				hourVal = 0
			}
			angle := float64(p) / 12.0 * 2 * math.Pi
			nx := cx + innerRadius*float32(math.Sin(angle))
			ny := cy - innerRadius*float32(math.Cos(angle))
			r.placeClockLabel(11+p, fmt.Sprintf("%02d", hourVal), nx, ny, bubbleSize)
		}
		h := picker.hour % 12
		if h == 0 {
			h = 12
		}
		selectedAngle = float64(h) / 12.0 * 2 * math.Pi
		if picker.hour == 0 || picker.hour > 12 {
			selectedRadius = innerRadius
		} else {
			selectedRadius = radius
		}
	} else {
		for i := 0; i < 12; i++ {
			hourVal := i + 1
			angle := float64(hourVal) / 12.0 * 2 * math.Pi
			nx := cx + radius*float32(math.Sin(angle))
			ny := cy - radius*float32(math.Cos(angle))
			r.placeClockLabel(i, fmt.Sprintf("%d", hourVal), nx, ny, bubbleSize)
		}
		h := picker.hour % 12
		if h == 0 {
			h = 12
		}
		selectedAngle = float64(h) / 12.0 * 2 * math.Pi
		selectedRadius = radius
	}

	// Show the labels this mode uses; hide the rest (the inner 24h ring).
	for i := 0; i < active; i++ {
		r.clockLabels[i].Show()
	}
	for i := active; i < len(r.clockLabels); i++ {
		r.clockLabels[i].SetText("")
		r.clockLabels[i].Hide()
	}

	// Selector arm + dot + selected bg — all centered at the angular position.
	selX := cx + selectedRadius*float32(math.Sin(selectedAngle))
	selY := cy - selectedRadius*float32(math.Cos(selectedAngle))
	r.selectorArm.SetPosition1(geo.NewPos(cx, cy))
	r.selectorArm.SetPosition2(geo.NewPos(selX, selY))

	r.selectorDot.Move(geo.NewPos(selX-bubbleSize/2, selY-bubbleSize/2))
	r.selectorDot.Resize(geo.NewSize(bubbleSize, bubbleSize))

	r.selectedBg.Move(geo.NewPos(selX-bubbleSize/2, selY-bubbleSize/2))
	r.selectedBg.Resize(geo.NewSize(bubbleSize, bubbleSize))
}

func (r *timePickerRenderer) Refresh() {
	th := r.picker.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	r.bg.SetFillColor(th.Color(theme.ColorNameSurfaceContainerHigh, v))
	r.bg.SetCornerRadius(28)
	r.bg.Refresh()

	// Update text sizes from theme.
	displaySmall := th.Size(theme.SizeNameDisplaySmall)
	bodyMedium := th.Size(theme.SizeNameBodyMedium)
	bodySmall := th.Size(theme.SizeNameBodySmall)

	r.titleLabel.SetText(lang.L("Select time"))
	r.titleLabel.SetTextSize(bodySmall)
	// A disabled picker draws its text and selector in the disabled colour
	// and its selected fills in the disabled container colour, as Button does
	// (#1213).
	disabled := r.picker.Disabled()
	disabledText := th.Color(theme.ColorNameDisabled, v)
	r.titleLabel.SetColor(th.Color(theme.ColorNameOnSurfaceVariant, v))
	if disabled {
		r.titleLabel.SetColor(disabledText)
	}
	r.titleLabel.Refresh()

	r.hourBtn.label.SetTextSize(displaySmall)
	r.colonText.SetTextSize(displaySmall)
	r.minuteBtn.label.SetTextSize(displaySmall)

	r.amBtn.label.SetTextSize(bodyMedium)
	r.pmBtn.label.SetTextSize(bodyMedium)

	for _, l := range r.clockLabels {
		l.SetTextSize(bodyMedium)
	}

	r.colonText.SetColor(th.Color(theme.ColorNameOnSurface, v))
	if disabled {
		r.colonText.SetColor(disabledText)
	}
	r.colonText.Refresh()

	primary := th.Color(theme.ColorNamePrimary, v)
	onPrimary := th.Color(theme.ColorNameForegroundOnPrimary, v)
	onSurface := th.Color(theme.ColorNameOnSurface, v)
	surfContHigh := th.Color(theme.ColorNameSurfaceContainerHighest, v)
	tertiaryContainer := th.Color(theme.ColorNamePrimaryContainer, v)
	onTertiary := th.Color(theme.ColorNameOnPrimaryContainer, v)
	outline := th.Color(theme.ColorNameOutline, v)
	if disabled {
		primary = disabledText
		onPrimary = disabledText
		onSurface = disabledText
		tertiaryContainer = th.Color(theme.ColorNameDisabledButton, v)
		onTertiary = disabledText
		outline = disabledText
	}
	selectedFill := primary
	if disabled {
		selectedFill = tertiaryContainer
	}

	// Hour/minute buttons.
	if r.picker.selectingMinute {
		r.hourBtn.bg.SetFillColor(surfContHigh)
		r.hourBtn.label.SetColor(onSurface)
		r.minuteBtn.bg.SetFillColor(tertiaryContainer)
		r.minuteBtn.label.SetColor(onTertiary)
	} else {
		r.hourBtn.bg.SetFillColor(tertiaryContainer)
		r.hourBtn.label.SetColor(onTertiary)
		r.minuteBtn.bg.SetFillColor(surfContHigh)
		r.minuteBtn.label.SetColor(onSurface)
	}
	r.hourBtn.selected = !r.picker.selectingMinute
	r.minuteBtn.selected = r.picker.selectingMinute
	r.hourBtn.bg.SetCornerRadius(8)
	r.minuteBtn.bg.SetCornerRadius(8)

	// Format time.
	h := r.picker.hour
	if !r.picker.use24Hour {
		h = h % 12
		if h == 0 {
			h = 12
		}
	}
	r.hourBtn.label.SetText(fmt.Sprintf("%02d", h))
	r.minuteBtn.label.SetText(fmt.Sprintf("%02d", r.picker.minute))

	// AM/PM.
	if !r.picker.use24Hour {
		r.ampmBorder.SetStrokeColor(outline)
		r.ampmBorder.SetStrokeWidth(1)
		r.ampmBorder.SetFillColor(color.Transparent)
		r.ampmBorder.SetCornerRadius(8)
		r.ampmBorder.Refresh()

		isAM := r.picker.hour < 12
		if isAM {
			r.amBtn.bg.SetFillColor(tertiaryContainer)
			r.amBtn.label.SetColor(onTertiary)
			r.pmBtn.bg.SetFillColor(color.Transparent)
			r.pmBtn.label.SetColor(onSurface)
		} else {
			r.amBtn.bg.SetFillColor(color.Transparent)
			r.amBtn.label.SetColor(onSurface)
			r.pmBtn.bg.SetFillColor(tertiaryContainer)
			r.pmBtn.label.SetColor(onTertiary)
		}
		r.amBtn.selected = isAM
		r.pmBtn.selected = !isAM
		r.amBtn.bg.SetCornerRadius(8)
		r.pmBtn.bg.SetCornerRadius(8)
	}

	// Keyboard field cursor: focus ring over whichever look the field has,
	// mirrored to the buttons' accessible focus state (pre-rebrand tracker #543).
	focusColor := th.Color(theme.ColorNameFocus, v)
	buttons := [...]*timePickerButton{r.hourBtn, r.minuteBtn, r.amBtn, r.pmBtn}
	for field, btn := range buttons {
		btn.focused = r.picker.focused && r.picker.focusField == field
		if btn.focused {
			btn.bg.SetStrokeWidth(2)
			btn.bg.SetStrokeColor(focusColor)
		} else {
			btn.bg.SetStrokeWidth(0)
			btn.bg.SetStrokeColor(color.Transparent)
		}
		btn.bg.Refresh()
		btn.label.Refresh()
	}

	// Clock face.
	r.clockFace.SetFillColor(surfContHigh)
	r.clockFace.Refresh()

	// Selector.
	r.selectorArm.SetStrokeColor(primary)
	r.selectorArm.Refresh()
	r.centerDot.SetFillColor(primary)
	r.centerDot.Refresh()
	r.selectorDot.SetFillColor(color.Transparent)
	r.selectorDot.Refresh()
	r.selectedBg.SetFillColor(selectedFill)
	r.selectedBg.Refresh()

	// Clock labels.
	selectedIdx := -1
	if r.picker.selectingMinute {
		for i := 0; i < 12; i++ {
			if r.picker.minute == i*5 {
				selectedIdx = i
			}
		}
	} else if r.picker.use24Hour {
		selectedIdx = selected24HourLabelIndex(r.picker.hour)
	} else {
		h := r.picker.hour % 12
		if h == 0 {
			h = 12
		}
		selectedIdx = h - 1
	}

	for i, l := range r.clockLabels {
		if i == selectedIdx {
			l.SetColor(onPrimary)
		} else {
			l.SetColor(onSurface)
		}
		l.Refresh()
	}

	r.Layout(r.picker.Size())
	canvas.Refresh(r.picker.super())
}
