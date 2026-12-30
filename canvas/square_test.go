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

func TestSquare_FillColor(t *testing.T) {
	c := color.White
	rect := canvas.NewSquare(c)

	assert.Equal(t, c, rect.FillColor())
}

func TestSquare_Radius(t *testing.T) {
	rect := bellui.With(canvas.NewRectangle(color.NRGBA{R: 255, G: 200, B: 0, A: 180}), func(r *canvas.Rectangle) {
		r.SetAspect(1)
		r.SetStrokeColor(color.NRGBA{R: 255, G: 120, B: 0, A: 255})
		r.SetStrokeWidth(2.0)
		r.SetCornerRadius(12)
	})

	rect.Resize(geo.NewSize(50, 50))
	test.AssertObjectRendersToMarkup(t, "rounded_square.xml", rect)

	c := software.NewCanvas()
	c.SetContent(rect)
	c.Resize(geo.NewSize(60, 60))
	test.AssertRendersToImage(t, "rounded_rect_stroke.png", c)

	rect.SetStrokeWidth(0)
	test.AssertRendersToImage(t, "rounded_rect.png", c)
}

func TestSquare_RadiusMaximum(t *testing.T) {
	rect := bellui.With(canvas.NewRectangle(color.NRGBA{R: 255, G: 200, B: 0, A: 180}), func(r *canvas.Rectangle) {
		r.SetAspect(1)
		r.SetStrokeColor(color.NRGBA{R: 255, G: 120, B: 0, A: 255})
		r.SetStrokeWidth(2.0)
		r.SetCornerRadius(canvas.RadiusMaximum)
	})

	c := software.NewCanvas()
	c.SetContent(rect)
	c.Resize(geo.NewSize(90, 60))
	test.AssertRendersToImage(t, "maximum_rounded_square_stroke.png", c)

	rect.SetStrokeWidth(0)
	test.AssertRendersToImage(t, "maximum_rounded_square.png", c)

	rect.SetCornerRadius(0)
	rect.SetTopRightCornerRadius(0)
	rect.SetTopLeftCornerRadius(5)
	rect.SetBottomLeftCornerRadius(0)
	rect.SetBottomRightCornerRadius(canvas.RadiusMaximum)
	test.AssertRendersToImage(t, "maximum_rounded_per_corner_square.png", c)
}
