package layout

import (
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
)

// Declare conformity with Layout interface
var _ core.Layout = (*aspectStackLayout)(nil)

type aspectStackLayout struct {
	ratio float32
}

// NewAspectStackLayout returns a layout that stacks its objects, as
// NewStackLayout does, in the largest box of the given width/height ratio
// that fits the space, centred in it (#993). A ratio of 1 is a square; a
// ratio of 0 or less is taken as 1.
//
// Since: 1.3
func NewAspectStackLayout(ratio float32) core.Layout {
	if ratio <= 0 {
		ratio = 1
	}
	return aspectStackLayout{ratio: ratio}
}

// Layout sets every object to the largest box of the ratio that fits size,
// centred in it.
func (a aspectStackLayout) Layout(objects []core.CanvasObject, size geo.Size) {
	box := a.fit(size)
	pos := geo.NewPos((size.Width-box.Width)/2, (size.Height-box.Height)/2)
	for _, child := range objects {
		child.Resize(box)
		child.Move(pos)
	}
}

// fit is the largest size of the layout's ratio within size.
func (a aspectStackLayout) fit(size geo.Size) geo.Size {
	w, h := size.Width, size.Width/a.ratio
	if h > size.Height {
		h = size.Height
		w = h * a.ratio
	}
	return geo.NewSize(w, h)
}

// HeightForWidth returns the height of the smallest box of the ratio that fits
// in width and holds every visible child. Text in it wraps to the width of the
// box, so the box is found by trying: a wider one leaves the text less tall. If
// none in width is large enough, it is the height of the widest.
//
// Since: 2.0
func (a aspectStackLayout) HeightForWidth(objects []core.CanvasObject, width float32) float32 {
	least := float32(0) // the narrowest box to consider
	for _, child := range objects {
		if child.Visible() {
			least = max(least, child.MinSize().Width)
		}
	}
	if least >= width {
		return width / a.ratio
	}
	// The box as wide as the children are tall at their widest is the smallest
	// they could do with, and all it takes when their height is the same at
	// every width.
	least = max(least, tallest(objects, width)*a.ratio)
	if least >= width {
		return width / a.ratio
	}
	if tallest(objects, least)*a.ratio <= least {
		return least / a.ratio
	}
	fits := width
	for fits-least > 0.5 {
		if try := (least + fits) / 2; tallest(objects, try)*a.ratio <= try {
			fits = try
		} else {
			least = try
		}
	}
	return fits / a.ratio
}

// WidthForHeight is the width of a box of the ratio that is height high: see
// [core.WidthForHeighter].
//
// Since: 2.0
func (a aspectStackLayout) WidthForHeight(_ []core.CanvasObject, height float32) float32 {
	return height * a.ratio
}

// MinSize is the largest visible child's MinSize, grown on one side to the
// layout's ratio.
func (a aspectStackLayout) MinSize(objects []core.CanvasObject) geo.Size {
	min := geo.NewSize(0, 0)
	for _, child := range objects {
		if child.Visible() {
			min = min.Max(child.MinSize())
		}
	}
	if min.Width < min.Height*a.ratio {
		min.Width = min.Height * a.ratio
	} else {
		min.Height = min.Width / a.ratio
	}
	return min
}
