package dialog

import (
	"image/color"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	internalwidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/widget"
)

// colorPreview displays a 2 part rectangle showing the current and previous selected colours
type colorPreview struct {
	widget.BaseWidget

	previous, current color.Color
}

func newColorPreview(previousColor color.Color) *colorPreview {
	p := &colorPreview{previous: previousColor}

	p.ExtendBaseWidget(p)
	return p
}

// CreateRenderer is a private method to Bellui which links this widget to its renderer.
func (p *colorPreview) CreateRenderer() core.WidgetRenderer {
	oldC := canvas.NewRectangle(p.previous)
	newC := canvas.NewRectangle(p.current)
	background := newCheckeredBackground(false)
	return &colorPreviewRenderer{
		BaseRenderer: internalwidget.NewBaseRenderer([]core.CanvasObject{background, oldC, newC}),
		preview:      p,
		background:   background,
		old:          oldC,
		new:          newC,
	}
}

func (p *colorPreview) SetColor(c color.Color) {
	p.current = c
	p.Refresh()
}

func (p *colorPreview) MinSize() geo.Size {
	p.ExtendBaseWidget(p)
	return p.BaseWidget.MinSize()
}

func (p *colorPreview) HeightForWidth(width float32) float32 {
	p.ExtendBaseWidget(p)
	return p.BaseWidget.HeightForWidth(width)
}

type colorPreviewRenderer struct {
	internalwidget.BaseRenderer
	preview    *colorPreview
	background *canvas.Raster
	old, new   *canvas.Rectangle
}

func (r *colorPreviewRenderer) Layout(size geo.Size) {
	s := geo.NewSize(size.Width/2, size.Height)
	r.background.Resize(size)
	r.old.Resize(s)
	r.new.Resize(s)
	r.new.Move(geo.NewPos(s.Width, 0))
}

func (r *colorPreviewRenderer) MinSize() geo.Size {
	s := r.old.MinSize()
	s.Width *= 2
	return s.Max(geo.NewSize(16, 8))
}

func (r *colorPreviewRenderer) Refresh() {
	r.background.Refresh()

	r.old.SetFillColor(r.preview.previous)
	r.old.Refresh()
	r.new.SetFillColor(r.preview.current)
	r.new.Refresh()
}
