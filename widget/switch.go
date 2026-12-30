package widget

import (
	"image/color"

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
	"github.com/belluikit/bellui/v2/theme"
)

var (
	_ event.Tappable          = (*Switch)(nil)
	_ event.Hoverable         = (*Switch)(nil)
	_ event.Focusable         = (*Switch)(nil)
	_ event.Activatable       = (*Switch)(nil)
	_ core.Accessible         = (*Switch)(nil)
	_ core.AccessibleStateful = (*Switch)(nil)
	_ core.AccessibleActioner = (*Switch)(nil)
)

// Switch is an MD3-style toggle switch with a sliding thumb.
type Switch struct {
	DisableableWidget
	pressTarget
	on bool

	onChanged        func(bool)
	changedListeners listen.List[func(bool)]

	hovered bool
	focused bool
}

// NewSwitch creates a new switch widget.
func NewSwitch(changed func(bool)) *Switch {
	s := &Switch{onChanged: changed}
	s.ExtendBaseWidget(s)
	return s
}

// On is whether the switch is on.
//
// Since: 2.0
func (s *Switch) On() bool {
	own.Check()
	return s.on
}

// SetOn turns the switch on or off, and reports it as a tap does.
// [Switch.SetOnSilently] doesn't report.
//
// Since: 2.0
func (s *Switch) SetOn(on bool) {
	if s.setOn(on) {
		s.fireChanged()
	}
}

// SetOnSilently is SetOn without a report: no handler or listener is called.
//
// Since: 2.0
func (s *Switch) SetOnSilently(on bool) {
	s.setOn(on)
}

func (s *Switch) setOn(on bool) (changed bool) {
	own.Check()
	if s.on == on {
		return false
	}
	s.on = on
	s.stateChanged(tree.Paint)
	return true
}

// fireChanged tells the handler and then the listeners.
func (s *Switch) fireChanged() {
	if s.onChanged != nil {
		s.onChanged(s.on)
	}
	s.changedListeners.Each(func(changed func(bool)) { changed(s.on) })
}

// OnChanged is the handler [Switch.SetOnChanged] set, or nil.
//
// Since: 2.0
func (s *Switch) OnChanged() func(bool) {
	own.Check()
	return s.onChanged
}

// SetOnChanged sets the one function to call when the switch is turned on or off,
// in place of the one it had. It belongs to whoever makes the widget; other code
// uses [Switch.AddChangedListener].
//
// Since: 2.0
func (s *Switch) SetOnChanged(changed func(bool)) {
	own.Check()
	s.onChanged = changed
}

// AddChangedListener adds a function to call when the switch is turned on or off,
// after the handler and the listeners added before. The function it returns
// removes it.
//
// Since: 2.0
func (s *Switch) AddChangedListener(changed func(bool)) (remove func()) {
	own.Check()
	return s.changedListeners.Add(changed)
}

// AccessibleRole returns [core.RoleSwitch].
func (s *Switch) AccessibleRole() core.AccessibleRole { return core.RoleSwitch }

// AccessibleLabel returns an empty string; switches have no intrinsic text label.
func (s *Switch) AccessibleLabel() string { return "" }

// AccessibleState returns the checked and disabled state.
func (s *Switch) AccessibleState() core.AccessibleState {
	var st core.AccessibleState
	if s.on {
		st |= core.StateChecked
	}
	if s.Disabled() {
		st |= core.StateDisabled
	}
	return st
}

// AccessibleActions returns the "toggle" action.
func (s *Switch) AccessibleActions() []core.AccessibleAction {
	return []core.AccessibleAction{{Name: core.ActionToggle, Description: "Toggle the switch"}}
}

// PerformAccessibleAction toggles the switch.
func (s *Switch) PerformAccessibleAction(name string) {
	if name == core.ActionToggle && !s.Disabled() {
		s.Tapped(nil)
	}
}

// Tapped toggles the switch state.
func (s *Switch) Tapped(ev *event.PointEvent) {
	if s.Disabled() {
		return
	}
	internalWidget.TapPress(&s.pressTarget, ev)
	s.on = !s.on
	if r, ok := cache.Renderer(s.super()).(*switchRenderer); ok && bellui.CurrentApp().Settings().ShowAnimations() {
		r.animateThumb()
	} else {
		s.stateChanged(tree.Paint)
	}
	s.fireChanged()
}

func (s *Switch) HoverIn(*event.HoverEvent)    { s.hovered = true; s.Refresh() }
func (s *Switch) HoverMoved(*event.HoverEvent) {}
func (s *Switch) HoverOut() {
	internalWidget.CancelPress(&s.pressTarget)
	s.hovered = false
	s.Refresh()
}

// pressShape is the circle around the thumb, where its focus halo shows,
// unless the switch is disabled (#1091).
func (s *Switch) pressShape() (internalWidget.PressShape, bool) {
	r, ok := cache.Renderer(s.super()).(*switchRenderer)
	if !ok || s.Disabled() {
		return internalWidget.PressShape{}, false
	}
	return controlPressShape(s.Theme(), r.focusIndicator, s.on), true
}

// FocusGained is called when the Switch is given keyboard focus.
func (s *Switch) FocusGained() { s.focused = true; s.Refresh() }

// FocusLost is called when the Switch loses keyboard focus.
func (s *Switch) FocusLost() { s.focused = false; s.Refresh() }

// TypedRune is unused; the Switch toggles on Space via TypedKey.
func (s *Switch) TypedRune(rune) {}

// TypedKey toggles the switch on Space, giving it keyboard operability (an a11y
// gap MD3 switches previously had — they toggled on tap only).
func (s *Switch) TypedKey(ev *event.KeyEvent) {
	if ev.Name == event.KeySpace {
		s.Tapped(nil)
	}
}

// ActivatedByKey reports that Space activates the switch, so the driver fires
// the central keyboard-activation signal in parity with a pointer tap
// (pre-rebrand tracker #834, pre-rebrand tracker #700).
func (s *Switch) ActivatedByKey(ev *event.KeyEvent) bool {
	return ev.Name == event.KeySpace
}

func (s *Switch) MinSize() geo.Size {
	s.ExtendBaseWidget(s)
	return s.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (s *Switch) HeightForWidth(width float32) float32 {
	s.ExtendBaseWidget(s)
	return s.BaseWidget.HeightForWidth(width)
}

func (s *Switch) CreateRenderer() core.WidgetRenderer {
	s.ExtendBaseWidget(s)
	track := canvas.NewRectangle(color.Transparent)
	focus := canvas.NewCircle(color.Transparent)
	thumb := canvas.NewCircle(color.Transparent)

	r := &switchRenderer{
		// focus indicator sits behind the thumb so its halo reads as a ring.
		BaseRenderer:   internalWidget.NewBaseRenderer([]core.CanvasObject{track, focus, internalWidget.AttachPress(&s.pressTarget, s.pressShape), thumb}),
		track:          track,
		focusIndicator: focus,
		thumb:          thumb,
		sw:             s,
	}
	r.Refresh()
	return r
}

// --- Renderer ---

type switchRenderer struct {
	internalWidget.BaseRenderer
	track          *canvas.Rectangle
	focusIndicator *canvas.Circle
	thumb          *canvas.Circle
	sw             *Switch
	sliding        *bellui.Animation // the thumb's latest slide
}

const (
	switchTrackHeightRatio = 32.0 / 52.0 // MD3 track height as a fraction of track width
	switchThumbRatio       = 0.75        // thumb diameter as a fraction of track height
	switchThumbPadRatio    = 0.125       // thumb inset as a fraction of track height
)

func (r *switchRenderer) MinSize() geo.Size {
	th := r.sw.Theme()
	trackW := th.Size(theme.SizeNameSwitchTrackWidth)
	trackH := trackW * switchTrackHeightRatio
	return geo.NewSize(trackW, trackH)
}

func (r *switchRenderer) Layout(size geo.Size) {
	th := r.sw.Theme()
	trackW := th.Size(theme.SizeNameSwitchTrackWidth)
	trackH := trackW * switchTrackHeightRatio
	thumbSize := trackH * switchThumbRatio
	thumbPad := trackH * switchThumbPadRatio

	r.track.Resize(geo.NewSize(trackW, trackH))
	r.track.Move(geo.NewPos(0, (size.Height-trackH)/2))

	thumbY := (size.Height - thumbSize) / 2
	var thumbX float32
	if r.sw.on {
		thumbX = trackW - thumbSize - thumbPad
	} else {
		thumbX = thumbPad
	}
	r.thumb.Move(geo.NewPos(thumbX, thumbY))
	r.thumb.Resize(geo.NewSize(thumbSize, thumbSize))

	// Focus halo: a ring ~1.6× the thumb, centered on the thumb.
	haloSize := thumbSize * 1.6
	r.focusIndicator.Resize(geo.NewSize(haloSize, haloSize))
	r.focusIndicator.Move(geo.NewPos(thumbX-(haloSize-thumbSize)/2, thumbY-(haloSize-thumbSize)/2))
}

func (r *switchRenderer) Refresh() {
	th := r.sw.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()
	trackH := th.Size(theme.SizeNameSwitchTrackWidth) * 32.0 / 52.0

	r.track.SetCornerRadius(trackH / 2)

	if r.sw.on {
		r.track.SetFillColor(th.Color(theme.ColorNamePrimary, v))
		r.thumb.SetFillColor(th.Color(theme.ColorNameForegroundOnPrimary, v))
		if r.sw.Disabled() {
			// M3's disabled selected switch: an on-surface track at 12% and a
			// surface handle (md-comp-switch tokens, design system v0.192).
			// The handle was on-surface, near black in a light theme, the
			// heaviest thing on a page of dimmed controls (#1394).
			r.track.SetFillColor(withAlpha(th.Color(theme.ColorNameOnSurface, v), 0x1f))
			r.thumb.SetFillColor(th.Color(theme.ColorNameSurface, v))
		}
	} else {
		r.track.SetFillColor(th.Color(theme.ColorNameSurfaceContainerHighest, v))
		r.track.SetStrokeWidth(2)
		r.track.SetStrokeColor(th.Color(theme.ColorNameOutline, v))
		r.thumb.SetFillColor(th.Color(theme.ColorNameOutline, v))
		if r.sw.Disabled() {
			r.track.SetFillColor(th.Color(theme.ColorNameDisabledButton, v))
			r.track.SetStrokeColor(th.Color(theme.ColorNameDisabled, v))
			r.thumb.SetFillColor(th.Color(theme.ColorNameDisabled, v))
		}
	}

	if r.sw.on {
		r.track.SetStrokeWidth(0)
		r.track.SetStrokeColor(color.Transparent)
	}

	if r.sw.focused && !r.sw.Disabled() {
		r.focusIndicator.SetFillColor(th.Color(theme.ColorNameFocus, v))
	} else {
		r.focusIndicator.SetFillColor(color.Transparent)
	}

	r.track.Refresh()
	r.focusIndicator.Refresh()
	r.thumb.Refresh()
	r.Layout(r.sw.Size())
	canvas.Refresh(r.sw.super())
}

func (r *switchRenderer) animateThumb() {
	// Update colors immediately.
	r.Refresh()

	th := r.sw.Theme()
	trackW := th.Size(theme.SizeNameSwitchTrackWidth)
	trackH := trackW * 32.0 / 52.0
	thumbSize := trackH * 0.75
	thumbPad := trackH * 0.125

	size := r.sw.Size()
	thumbY := (size.Height - thumbSize) / 2
	var startX, endX float32
	if r.sw.on {
		startX = thumbPad
		endX = trackW - thumbSize - thumbPad
	} else {
		startX = trackW - thumbSize - thumbPad
		endX = thumbPad
	}

	on := r.sw.on
	var anim *bellui.Animation
	anim = bellui.NewAnimation(canvas.DurationShort4, func(done float32) {
		if r.sliding != anim || r.sw.on != on {
			return // the switch was turned again: the thumb is where that put it
		}
		x := startX + (endX-startX)*done
		r.thumb.Move(geo.NewPos(x, thumbY))
		r.thumb.Refresh()
	})
	anim.Curve = bellui.AnimationEaseStandard
	r.sliding = anim
	anim.Start()
}
