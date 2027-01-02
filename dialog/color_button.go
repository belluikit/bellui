package dialog

import (
	"image/color"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	internalwidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

var (
	_ core.Widget     = (*colorButton)(nil)
	_ core.Accessible = (*colorButton)(nil)
	_ event.Focusable = (*colorButton)(nil)
	_ event.Hoverable = (*colorButton)(nil)
)

// colorButton displays a color and triggers the callback when tapped.
type colorButton struct {
	widget.BaseWidget
	internalwidget.PressTarget
	internalwidget.RowFocus[*colorButton]
	color   color.Color
	onTap   func(color.Color)
	hovered bool
}

// newColorButton creates a colorButton with the given color and callback.
func newColorButton(color color.Color, onTap func(color.Color)) *colorButton {
	b := &colorButton{
		color: color,
		onTap: onTap,
	}
	b.Row = &internalwidget.FocusRow[*colorButton]{Shown: func() []*colorButton { return []*colorButton{b} }}
	b.Item, b.Press = b, func() { b.press(nil) }
	b.ExtendBaseWidget(b)
	return b
}

// AccessibleRole returns [core.RoleButton].
func (b *colorButton) AccessibleRole() core.AccessibleRole { return core.RoleButton }

// AccessibleLabel returns the color as the advanced picker writes it, such as #ff9800.
func (b *colorButton) AccessibleLabel() string { return colorToString(b.color) }

// CreateRenderer is a private method to Bellui which links this widget to its renderer
func (b *colorButton) CreateRenderer() core.WidgetRenderer {
	b.ExtendBaseWidget(b)
	background := newCheckeredBackground(false)
	rectangle := canvas.NewRectangle(b.color)
	ring := canvas.NewRectangle(color.Transparent)
	ring.SetStrokeWidth(focusRingWidth)
	ring.Hide()
	return &colorButtonRenderer{
		BaseRenderer: internalwidget.NewBaseRenderer([]core.CanvasObject{background, rectangle, ring, internalwidget.AttachPress(&b.PressTarget, b.pressShape)}),
		button:       b,
		background:   background,
		rectangle:    rectangle,
		ring:         ring,
	}
}

// HoverIn is called when a pointer enters the widget
func (b *colorButton) HoverIn(*event.HoverEvent) {
	b.hovered = true
	b.Refresh()
}

// HoverOut is called when a pointer exits the widget
func (b *colorButton) HoverOut() {
	internalwidget.CancelPress(&b.PressTarget)
	b.hovered = false
	b.Refresh()
}

// HoverMoved is called when a pointer hovers over the widget
func (b *colorButton) HoverMoved(*event.HoverEvent) {
}

// MinSize returns the size that this widget should not shrink below
func (b *colorButton) MinSize() geo.Size {
	return b.BaseWidget.MinSize()
}

func (b *colorButton) HeightForWidth(float32) float32 {
	return b.MinSize().Height
}

// SetColor updates the color selected in this color widget
func (b *colorButton) SetColor(color color.Color) {
	if b.color == color {
		return
	}
	b.color = color
	b.Refresh()
}

// Tapped is called when a pointer tapped event is captured and triggers any change handler
func (b *colorButton) Tapped(ev *event.PointEvent) {
	internalwidget.DropFocus(b)
	b.press(ev)
}

// press picks the color. ev is nil for a press that is not a tap.
func (b *colorButton) press(ev *event.PointEvent) {
	if f := b.onTap; f != nil {
		internalwidget.TapPress(&b.PressTarget, ev)
		f(b.color)
	}
}

// pressShape is the whole swatch, square like it, in OnSurface (#1091). The
// state layer sits above the colour: a colour swatch has no content of its
// own to draw it under.
func (b *colorButton) pressShape() (internalwidget.PressShape, bool) {
	if b.onTap == nil {
		return internalwidget.PressShape{}, false
	}
	th := b.Theme()
	return internalwidget.PressShape{
		Size:    b.Size(),
		Content: th.Color(theme.ColorNameOnSurface, bellui.CurrentApp().Settings().ThemeVariant()),
	}, true
}

type colorButtonRenderer struct {
	internalwidget.BaseRenderer
	button     *colorButton
	background *canvas.Raster
	rectangle  *canvas.Rectangle
	ring       *canvas.Rectangle // around the color with the focus
}

// focusRingWidth is the width of the ring around the color with the focus, and of the
// gap inside it.
const focusRingWidth = 2

// Layout gives the color all of the button. With the focus it is smaller, in a ring
// with a gap: the gap sets the ring off also from a color like its own.
func (r *colorButtonRenderer) Layout(size geo.Size) {
	r.ring.Resize(size)
	var pos geo.Position
	if r.button.HasFocus {
		pos = geo.NewPos(2*focusRingWidth, 2*focusRingWidth)
		size = size.SubtractWidthHeight(4*focusRingWidth, 4*focusRingWidth)
	}
	for _, o := range []core.CanvasObject{r.rectangle, r.background} {
		o.Move(pos)
		o.Resize(size)
	}
}

func (r *colorButtonRenderer) MinSize() geo.Size {
	return r.rectangle.MinSize().Max(geo.NewSize(32, 32))
}

func (r *colorButtonRenderer) Refresh() {
	if r.button.hovered {
		r.rectangle.SetStrokeColor(r.button.Theme().Color(theme.ColorNameHover, bellui.CurrentApp().Settings().ThemeVariant()))
		r.rectangle.SetStrokeWidth(theme.Padding())
	} else {
		r.rectangle.SetStrokeWidth(0)
	}
	r.rectangle.SetFillColor(r.button.color)
	r.ring.SetStrokeColor(r.button.Theme().Color(theme.ColorNamePrimary, bellui.CurrentApp().Settings().ThemeVariant()))
	internalwidget.ShowIf(r.ring, r.button.HasFocus)
	r.Layout(r.button.Size())
	r.background.Refresh()
	canvas.Refresh(r.button)
}
