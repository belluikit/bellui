package canvas_test

import (
	"image/color"
	"testing"

	"github.com/belluikit/bellui/v2"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/driver/software"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"

	"github.com/stretchr/testify/assert"
)

func TestRectangle_MinSize(t *testing.T) {
	rect := canvas.NewRectangle(color.Black)
	min := rect.MinSize()

	assert.Positive(t, min.Width)
	assert.Positive(t, min.Height)
}

func TestRectangle_FillColor(t *testing.T) {
	c := color.White
	rect := canvas.NewRectangle(c)

	assert.Equal(t, c, rect.FillColor())
}

func TestRectangle_Radius(t *testing.T) {
	rect := bellui.With(canvas.NewRectangle(color.NRGBA{R: 255, G: 200, B: 0, A: 180}), func(r *canvas.Rectangle) {
		r.SetStrokeColor(color.NRGBA{R: 255, G: 120, B: 0, A: 255})
		r.SetStrokeWidth(2.0)
		r.SetCornerRadius(12)
	})

	rect.Resize(geo.NewSize(50, 50))
	test.AssertObjectRendersToMarkup(t, "rounded_rect.xml", rect)

	c := software.NewCanvas()
	c.SetContent(rect)
	c.Resize(geo.NewSize(60, 60))
	test.AssertRendersToImage(t, "rounded_rect_stroke.png", c)

	rect.SetStrokeWidth(0)
	test.AssertRendersToImage(t, "rounded_rect.png", c)

	rect.SetAspect(2.0)
	test.AssertRendersToImage(t, "rounded_rect_aspect.png", c)
}

func TestRectangle_PerCornerRadius(t *testing.T) {
	rect := bellui.With(canvas.NewRectangle(color.NRGBA{R: 255, G: 200, B: 0, A: 180}), func(r *canvas.Rectangle) {
		r.SetStrokeColor(color.NRGBA{R: 255, G: 120, B: 0, A: 255})
		r.SetStrokeWidth(2.0)
		r.SetCornerRadius(12)
		r.SetTopRightCornerRadius(2)
		r.SetTopLeftCornerRadius(8)
		r.SetBottomLeftCornerRadius(14)
		r.SetBottomRightCornerRadius(20)
	})

	rect.Resize(geo.NewSize(50, 50))
	test.AssertObjectRendersToMarkup(t, "rounded_per_corner_rect.xml", rect)

	c := software.NewCanvas()
	c.SetContent(rect)
	c.Resize(geo.NewSize(60, 60))
	test.AssertRendersToImage(t, "rounded_per_corner_rect_stroke.png", c)

	rect.SetStrokeWidth(0)
	rect.SetBottomLeftCornerRadius(0)
	rect.SetTopRightCornerRadius(0)
	test.AssertRendersToImage(t, "rounded_per_corner_rect.png", c)

	rect.SetAspect(2.0)
	rect.SetCornerRadius(0)
	test.AssertRendersToImage(t, "rounded_per_corner_rect_aspect.png", c)
}

func TestRectangle_RadiusMaximum(t *testing.T) {
	rect := bellui.With(canvas.NewRectangle(color.NRGBA{R: 255, G: 200, B: 0, A: 180}), func(r *canvas.Rectangle) {
		r.SetStrokeColor(color.NRGBA{R: 255, G: 120, B: 0, A: 255})
		r.SetStrokeWidth(2.0)
		r.SetCornerRadius(canvas.RadiusMaximum)
	})

	rect.Resize(geo.NewSize(80, 50))
	test.AssertObjectRendersToMarkup(t, "maximum_rounded_rect.xml", rect)

	c := software.NewCanvas()
	c.SetContent(rect)
	c.Resize(geo.NewSize(90, 60))
	test.AssertRendersToImage(t, "maximum_rounded_rect_stroke.png", c)

	rect.SetStrokeWidth(0)
	test.AssertRendersToImage(t, "maximum_rounded_rect.png", c)

	rect.SetAspect(2.0)
	test.AssertRendersToImage(t, "maximum_rounded_rect_aspect.png", c)

	rect.SetCornerRadius(3)
	rect.SetAspect(0)
	rect.SetBottomLeftCornerRadius(canvas.RadiusMaximum)
	rect.SetBottomRightCornerRadius(canvas.RadiusMaximum)
	test.AssertRendersToImage(t, "maximum_rounded_per_corner_rect.png", c)

	rect.SetAspect(3.0)
	rect.SetTopLeftCornerRadius(canvas.RadiusMaximum)
	test.AssertRendersToImage(t, "maximum_rounded_per_corner_rect_aspect.png", c)
}
