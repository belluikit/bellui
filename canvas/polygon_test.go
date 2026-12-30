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

func TestPolygon_FillColorSides(t *testing.T) {
	c := color.White
	polygon := canvas.NewPolygon(3, c)

	assert.Equal(t, c, polygon.FillColor())
	assert.Equal(t, uint(3), polygon.Sides())
}

func TestPolygon_SidesRotation(t *testing.T) {
	polygon := bellui.With(canvas.NewPolygon(3, color.NRGBA{R: 255, G: 200, B: 0, A: 180}), func(p *canvas.Polygon) {
		p.SetStrokeColor(color.Black)
		p.SetStrokeWidth(2)
		p.SetCornerRadius(5)
		p.SetAngle(30)
	})

	polygon.Resize(geo.NewSize(50, 50))
	test.AssertObjectRendersToMarkup(t, "polygon.xml", polygon)

	c := software.NewCanvas()
	c.SetContent(polygon)
	c.Resize(geo.NewSize(150, 150))
	polygon.SetAngle(0)
	polygon.SetCornerRadius(0)
	test.AssertRendersToImage(t, "polygon_stroke.png", c)

	polygon.SetStrokeWidth(0)
	test.AssertRendersToImage(t, "polygon.png", c)

	polygon.SetCornerRadius(5)
	polygon.SetSides(4)
	polygon.SetStrokeWidth(3)
	polygon.SetAngle(45)
	test.AssertRendersToImage(t, "polygon_4_stroke.png", c)

	polygon.SetCornerRadius(10)
	polygon.SetSides(5)
	polygon.SetAngle(-135)
	test.AssertRendersToImage(t, "polygon_5_stroke.png", c)

	polygon.SetStrokeWidth(0)
	polygon.SetSides(6)
	polygon.SetAngle(-50)
	test.AssertRendersToImage(t, "polygon_6.png", c)
}

func TestPolygon_RadiusMaximum(t *testing.T) {
	polygon := bellui.With(canvas.NewPolygon(3, color.NRGBA{R: 255, G: 200, B: 0, A: 180}), func(p *canvas.Polygon) {
		p.SetStrokeColor(color.Black)
		p.SetCornerRadius(canvas.RadiusMaximum)
		p.SetAngle(30)
	})

	polygon.Resize(geo.NewSize(50, 50))
	test.AssertObjectRendersToMarkup(t, "maximum_rounded_polygon.xml", polygon)

	c := software.NewCanvas()
	c.SetContent(polygon)
	c.Resize(geo.NewSize(150, 150))

	test.AssertRendersToImage(t, "maximum_rounded_polygon.png", c)

	polygon.SetSides(9)
	polygon.SetAngle(-90)
	test.AssertRendersToImage(t, "maximum_rounded_polygon.png", c)

	polygon.SetSides(4)
	polygon.SetStrokeWidth(3)
	polygon.SetAngle(55)
	test.AssertRendersToImage(t, "maximum_rounded_polygon_stroke.png", c)

	polygon.SetSides(7)
	polygon.SetAngle(-115)
	test.AssertRendersToImage(t, "maximum_rounded_polygon_stroke.png", c)
}
