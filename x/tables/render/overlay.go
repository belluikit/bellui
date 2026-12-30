package render

import (
	"image/color"
	"slices"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
)

// OverlayLayer manages selection, hover, and focus indicators above the cells.
type OverlayLayer struct {
	selectionRects []*canvas.Rectangle
	hoverRect      *canvas.Rectangle
	focusRect      *canvas.Rectangle
}

// NewOverlayLayer creates a new overlay layer.
func NewOverlayLayer() *OverlayLayer {
	hover := canvas.NewRectangle(color.NRGBA{R: 0, G: 0, B: 0, A: 20})
	hover.Hide()

	focus := canvas.NewRectangle(color.Transparent)
	focus.SetStrokeColor(color.NRGBA{R: 33, G: 150, B: 243, A: 200})
	focus.SetStrokeWidth(2)
	focus.Hide()

	return &OverlayLayer{
		hoverRect: hover,
		focusRect: focus,
	}
}

// SelectionRects returns the rectangles drawn over the selected cells, with those that
// are hidden until they are needed again.
func (o *OverlayLayer) SelectionRects() []*canvas.Rectangle { return slices.Clone(o.selectionRects) }

// HoverRect returns the rectangle drawn over the cell under the mouse.
func (o *OverlayLayer) HoverRect() *canvas.Rectangle { return o.hoverRect }

// FocusRect returns the ring around the focused cell.
func (o *OverlayLayer) FocusRect() *canvas.Rectangle { return o.focusRect }

// ShowHover shows the hover overlay at the given position and size.
func (o *OverlayLayer) ShowHover(pos geo.Position, size geo.Size) {
	o.hoverRect.Move(pos)
	o.hoverRect.Resize(size)
	o.hoverRect.Show()
}

// HideHover hides the hover overlay.
func (o *OverlayLayer) HideHover() {
	o.hoverRect.Hide()
}

// ShowFocus shows the focus ring at the given position and size.
func (o *OverlayLayer) ShowFocus(pos geo.Position, size geo.Size) {
	o.focusRect.Move(pos)
	o.focusRect.Resize(size)
	o.focusRect.Show()
}

// HideFocus hides the focus ring.
func (o *OverlayLayer) HideFocus() {
	o.focusRect.Hide()
}

// SetSelections creates/updates selection rectangles for the given positions.
func (o *OverlayLayer) SetSelections(positions []selectionRect, selColor color.Color) {
	// Grow pool if needed
	for len(o.selectionRects) < len(positions) {
		r := canvas.NewRectangle(selColor)
		o.selectionRects = append(o.selectionRects, r)
	}

	for i, pos := range positions {
		r := o.selectionRects[i]
		r.SetFillColor(selColor)
		r.Move(pos.Pos)
		r.Resize(pos.Size)
		r.Show()
	}

	// Hide unused rects
	for i := len(positions); i < len(o.selectionRects); i++ {
		o.selectionRects[i].Hide()
	}
}

type selectionRect struct {
	Pos  geo.Position
	Size geo.Size
}

// Objects returns all overlay CanvasObjects for rendering.
func (o *OverlayLayer) Objects() []core.CanvasObject {
	objs := make([]core.CanvasObject, 0, len(o.selectionRects)+2)
	for _, r := range o.selectionRects {
		objs = append(objs, r)
	}
	objs = append(objs, o.hoverRect, o.focusRect)
	return objs
}
