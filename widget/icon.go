package widget

import (
	"image/color"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/theme"
)

type iconRenderer struct {
	widget.BaseRenderer
	raster *canvas.Image

	image *Icon
}

func (i *iconRenderer) MinSize() geo.Size {
	if i.image.iconSize > 0 {
		return geo.NewSquareSize(i.image.iconSize)
	}
	return geo.NewSquareSize(i.image.Theme().Size(theme.SizeNameInlineIcon))
}

func (i *iconRenderer) Layout(size geo.Size) {
	if len(i.Objects()) == 0 {
		return
	}

	i.Objects()[0].Resize(size)
}

func (i *iconRenderer) Refresh() {
	if sameResource(i.image.resource, i.image.cachedRes) && sameColor(i.image.color, i.image.cachedColor) {
		return
	}

	i.raster.SetResource(i.image.drawn())
	i.image.cachedRes = i.image.resource
	i.image.cachedColor = i.image.color

	if i.image.resource == nil {
		i.raster.SetImage(nil) // reset the internal caching too...
	}

	i.raster.Refresh()
}

// Icon widget is a basic image component that load's its resource to match the theme.
type Icon struct {
	BaseWidget

	resource bellui.Resource
	iconSize float32
	color    color.Color

	cachedRes   bellui.Resource
	cachedColor color.Color
}

// drawn is the resource the renderer draws: the icon's, tinted when it has a color.
func (i *Icon) drawn() bellui.Resource {
	if i.resource == nil || i.color == nil {
		return i.resource
	}
	return theme.NewColorizedResource(i.resource, i.color)
}

// sameColor reports whether a and b are both nil or the same colour.
func sameColor(a, b color.Color) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return color.NRGBAModel.Convert(a) == color.NRGBAModel.Convert(b)
}

// MinSize returns the size that this widget should not shrink below
func (i *Icon) MinSize() geo.Size {
	i.ExtendBaseWidget(i)
	return i.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (i *Icon) HeightForWidth(width float32) float32 {
	i.ExtendBaseWidget(i)
	return i.BaseWidget.HeightForWidth(width)
}

// CreateRenderer is a private method to Bellui which links this widget to its renderer
func (i *Icon) CreateRenderer() core.WidgetRenderer {
	i.ExtendBaseWidget(i)

	img := canvas.NewImageFromResource(i.drawn())
	img.SetFillMode(canvas.ImageFillContain)

	r := &iconRenderer{image: i, raster: img}
	r.SetObjects([]core.CanvasObject{img})
	i.cachedRes = i.resource
	i.cachedColor = i.color
	return r
}

// NewIcon returns a new icon widget that displays a themed icon resource
func NewIcon(res bellui.Resource) *Icon {
	icon := &Icon{}
	icon.ExtendBaseWidget(icon)
	icon.resource = res
	return icon
}

// Resource is the picture the icon shows.
//
// Since: 2.0
func (i *Icon) Resource() bellui.Resource {
	own.Check()
	return i.resource
}

// SetResource updates the resource rendered in this icon widget
//
// Since: 2.0
func (i *Icon) SetResource(res bellui.Resource) {
	own.Check()
	if sameResource(i.resource, res) {
		return
	}
	i.resource = res
	i.stateChanged(tree.Paint)
}

// IconSize is the width and height the app gave the icon, or 0 for the theme's.
//
// Since: 2.0
func (i *Icon) IconSize() float32 {
	own.Check()
	return i.iconSize
}

// SetIconSize sets the icon's width and height in dp. Zero, the default, keeps
// the theme's inline icon size (#937).
//
// Since: 2.0
func (i *Icon) SetIconSize(size float32) {
	own.Check()
	if i.iconSize == size {
		return
	}
	i.iconSize = size
	i.stateChanged(tree.Layout)
}

// Color is the fixed color of the icon, or nil if it has none.
//
// Since: 2.0
func (i *Icon) Color() color.Color {
	own.Check()
	return i.color
}

// SetColor tints the icon with a fixed color, whatever the theme (#952). Nil, the
// default, draws the resource as given, so a themed resource keeps following the
// theme. The tint is theme.NewColorizedResource's: an SVG is recolored, and any
// other resource is drawn unchanged.
//
// Since: 2.0
func (i *Icon) SetColor(tint color.Color) {
	own.Check()
	if sameColor(i.color, tint) {
		return
	}
	i.color = tint
	i.stateChanged(tree.Paint)
}
