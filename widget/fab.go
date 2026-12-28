package widget

import (
	"image/color"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	internalWidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/theme"
)

// FABStyle determines the color scheme of a FAB.
type FABStyle int

const (
	FABStylePrimary   FABStyle = iota // PrimaryContainer bg (default)
	FABStyleSurface                   // SurfaceContainerHigh bg
	FABStyleSecondary                 // SecondaryContainer bg
	FABStyleTertiary                  // TertiaryContainer bg
)

const (
	fabExtendedPadLeading  float32 = 16 // MD3 extended FAB leading padding
	fabExtendedIconTextGap float32 = 8  // gap between icon and label
	fabExtendedPadTrailing float32 = 20 // MD3 extended FAB trailing padding
)

var (
	_ event.Tappable          = (*FAB)(nil)
	_ event.Hoverable         = (*FAB)(nil)
	_ core.Accessible         = (*FAB)(nil)
	_ core.AccessibleActioner = (*FAB)(nil)
)

// AccessibleRole returns [core.RoleButton].
func (f *FAB) AccessibleRole() core.AccessibleRole { return core.RoleButton }

// AccessibleLabel returns the FAB text (empty for icon-only FABs).
func (f *FAB) AccessibleLabel() string { return f.Text }

// AccessibleActions returns the "press" action.
func (f *FAB) AccessibleActions() []core.AccessibleAction {
	return []core.AccessibleAction{{Name: core.ActionPress, Description: "Activate the button"}}
}

// PerformAccessibleAction invokes the FAB's tap handler.
func (f *FAB) PerformAccessibleAction(name string) {
	if name == core.ActionPress && !f.Disabled() && f.OnTapped != nil {
		internalWidget.TapPress(&f.pressTarget, nil)
		f.OnTapped()
	}
}

// FAB is a Material Design 3 Floating Action Button.
// Set Text for an Extended FAB (icon + label), leave empty for a standard FAB (icon only).
type FAB struct {
	DisableableWidget
	pressTarget
	Icon     bellui.Resource
	Text     string // empty = regular FAB, non-empty = Extended FAB
	Style    FABStyle
	OnTapped func() `json:"-"`

	hovered bool
}

// NewFAB creates a standard (icon-only) FAB.
func NewFAB(icon bellui.Resource, tapped func()) *FAB {
	f := &FAB{Icon: icon, OnTapped: tapped}
	f.ExtendBaseWidget(f)
	return f
}

// NewExtendedFAB creates an extended FAB with icon and label.
func NewExtendedFAB(text string, icon bellui.Resource, tapped func()) *FAB {
	f := &FAB{Text: text, Icon: icon, OnTapped: tapped}
	f.ExtendBaseWidget(f)
	return f
}

func (f *FAB) Tapped(ev *event.PointEvent) {
	if f.Disabled() {
		return
	}
	if f.OnTapped != nil {
		internalWidget.TapPress(&f.pressTarget, ev)
		f.OnTapped()
	}
}

func (f *FAB) HoverIn(*event.HoverEvent)    { f.hovered = true; f.Refresh() }
func (f *FAB) HoverMoved(*event.HoverEvent) {}

func (f *FAB) HoverOut() {
	internalWidget.CancelPress(&f.pressTarget)
	f.hovered = false
	f.Refresh()
}

// pressShape is the whole FAB, in its icon's colour (#1091).
func (f *FAB) pressShape() (internalWidget.PressShape, bool) {
	if f.Disabled() || f.OnTapped == nil {
		return internalWidget.PressShape{}, false
	}
	th := f.Theme()
	return internalWidget.PressShape{
		Size:         f.Size(),
		CornerRadius: th.Size(theme.SizeNameShapeLarge),
		Content:      th.Color(f.contentColorName(), bellui.CurrentApp().Settings().ThemeVariant()),
	}, true
}

// contentColorName is the colour of the FAB's icon and label for its style.
func (f *FAB) contentColorName() bellui.ThemeColorName {
	switch f.Style {
	case FABStyleSurface:
		return theme.ColorNamePrimary
	case FABStyleSecondary:
		return theme.ColorNameOnSecondaryContainer
	case FABStyleTertiary:
		return theme.ColorNameOnTertiaryContainer
	default:
		return theme.ColorNameOnPrimaryContainer
	}
}

func (f *FAB) MinSize() geo.Size {
	f.ExtendBaseWidget(f)
	return f.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (f *FAB) HeightForWidth(width float32) float32 {
	f.ExtendBaseWidget(f)
	return f.BaseWidget.HeightForWidth(width)
}

func (f *FAB) CreateRenderer() core.WidgetRenderer {
	f.ExtendBaseWidget(f)
	bg := canvas.NewRectangle(color.Transparent)
	icon := canvas.NewImageFromResource(f.Icon)
	icon.FillMode = canvas.ImageFillContain

	ripple := internalWidget.AttachPress(&f.pressTarget, f.pressShape)
	objects := []core.CanvasObject{bg, ripple, icon}
	var label *canvas.Text
	if f.Text != "" {
		th := f.Theme()
		v := bellui.CurrentApp().Settings().ThemeVariant()
		label = canvas.NewText(f.Text, th.Color(theme.ColorNameOnPrimaryContainer, v))
		label.TextStyle.Bold = true
		objects = append(objects, label)
	}

	r := &fabRenderer{
		BaseRenderer: internalWidget.NewBaseRenderer(objects),
		bg:           bg,
		ripple:       ripple,
		icon:         icon,
		label:        label,
		fab:          f,
	}
	r.Refresh()
	return r
}

type fabRenderer struct {
	internalWidget.BaseRenderer
	bg     *canvas.Rectangle
	ripple *canvas.Ripple
	icon   *canvas.Image
	label  *canvas.Text
	fab    *FAB
}

func (r *fabRenderer) MinSize() geo.Size {
	th := r.fab.Theme()
	fabSize := th.Size(theme.SizeNameFABSize)
	iconSize := th.Size(theme.SizeNameIconSize)
	if r.fab.Text != "" {
		// Extended FAB: icon + padding + text + padding
		labelSize := th.Size(theme.SizeNameLabelLarge)
		textWidth := bellui.MeasureText(r.fab.Text, labelSize, bellui.TextStyle{Bold: true}).Width
		return geo.NewSize(fabExtendedPadLeading+iconSize+fabExtendedIconTextGap+textWidth+fabExtendedPadTrailing, fabSize)
	}
	return geo.NewSize(fabSize, fabSize) // Standard FAB
}

func (r *fabRenderer) Layout(size geo.Size) {
	r.bg.Resize(size)
	th := r.fab.Theme()
	iconSize := th.Size(theme.SizeNameIconSize)

	if r.fab.Text != "" {
		// Extended: icon leading, label after it
		r.icon.Resize(geo.NewSize(iconSize, iconSize))
		r.icon.Move(geo.NewPos(fabExtendedPadLeading, (size.Height-iconSize)/2))
		if r.label != nil {
			labelSize := r.label.MinSize()
			r.label.Move(geo.NewPos(fabExtendedPadLeading+iconSize+fabExtendedIconTextGap, (size.Height-labelSize.Height)/2))
			r.label.Resize(labelSize) // tight box so the RTL reflection lands correctly
		}
		// Under RTL the icon leads from the right and the label follows to its
		// left; the full-width bg maps onto itself (#945). The press ripple is
		// left out: a press places it.
		mirrored := []core.CanvasObject{r.bg, r.icon}
		if r.label != nil {
			mirrored = append(mirrored, r.label)
		}
		mirrorIfRTL(mirrored, size.Width)
	} else {
		// Standard: centered icon
		r.icon.Resize(geo.NewSize(iconSize, iconSize))
		r.icon.Move(geo.NewPos((size.Width-iconSize)/2, (size.Height-iconSize)/2))
	}
}

func (r *fabRenderer) Refresh() {
	th := r.fab.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	var bgColor, fgColor bellui.ThemeColorName
	switch r.fab.Style {
	case FABStyleSurface:
		bgColor, fgColor = theme.ColorNameSurfaceContainerHigh, theme.ColorNamePrimary
	case FABStyleSecondary:
		bgColor, fgColor = theme.ColorNameSecondaryContainer, theme.ColorNameOnSecondaryContainer
	case FABStyleTertiary:
		bgColor, fgColor = theme.ColorNameTertiaryContainer, theme.ColorNameOnTertiaryContainer
	default:
		bgColor, fgColor = theme.ColorNamePrimaryContainer, theme.ColorNameOnPrimaryContainer
	}

	disabled := r.fab.Disabled()
	if disabled {
		// MD3's disabled look, as Button draws it: no hover state layer.
		bgColor, fgColor = theme.ColorNameDisabledButton, theme.ColorNameDisabled
	}

	bg := th.Color(bgColor, v)
	if r.fab.hovered && !disabled {
		bg = blendColor(bg, theme.StateLayerHover(th.Color(fgColor, v)))
	}

	r.bg.CornerRadius = th.Size(theme.SizeNameShapeLarge)

	r.bg.FillColor = bg
	r.bg.Refresh()

	if r.fab.Icon != nil {
		r.icon.Resource = theme.NewColoredResource(r.fab.Icon, fgColor)
		r.icon.Refresh()
	}

	if r.fab.Text != "" && r.label == nil {
		// Text was set after creation; create the label now.
		r.label = canvas.NewText(r.fab.Text, th.Color(fgColor, v))
		r.label.TextStyle.Bold = true
		r.SetObjects(append(r.Objects(), r.label))
	} else if r.fab.Text == "" && r.label != nil {
		// Text was cleared; remove the label, keeping the press ripple (#1225).
		r.label = nil
		r.SetObjects([]core.CanvasObject{r.bg, r.ripple, r.icon})
	}
	if r.label != nil {
		r.label.Text = r.fab.Text
		r.label.Color = th.Color(fgColor, v)
		r.label.TextSize = th.Size(theme.SizeNameLabelLarge)
		r.label.Refresh()
	}

	r.Layout(r.fab.Size())
	canvas.Refresh(r.fab.super())
}
