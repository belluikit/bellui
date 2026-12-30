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

func TestArc_FillColorStartAngleEndAngle(t *testing.T) {
	c := color.White
	arc := canvas.NewArc(35.5, 192.7, 0.5, c)

	assert.Equal(t, c, arc.FillColor())
	assert.Equal(t, float32(0.5), arc.CutoutRatio())
	assert.Equal(t, float32(35.5), arc.StartAngle())
	assert.Equal(t, float32(192.7), arc.EndAngle())
	assert.Equal(t, float32(0.0), arc.CornerRadius())
}

func TestArc_Pie(t *testing.T) {
	c := color.White
	arc := canvas.NewPieArc(0.0, 260.0, c)

	assert.Equal(t, c, arc.FillColor())
	assert.Equal(t, float32(0.0), arc.CutoutRatio())
	assert.Equal(t, float32(0.0), arc.StartAngle())
	assert.Equal(t, float32(260.0), arc.EndAngle())
	assert.Equal(t, float32(0.0), arc.CornerRadius())
}

func TestArc_Doughnut(t *testing.T) {
	c := color.White
	arc := canvas.NewDoughnutArc(15.0, 192.0, c)

	assert.Equal(t, c, arc.FillColor())
	assert.Equal(t, float32(0.5), arc.CutoutRatio())
	assert.Equal(t, float32(15.0), arc.StartAngle())
	assert.Equal(t, float32(192.0), arc.EndAngle())
	assert.Equal(t, float32(0.0), arc.CornerRadius())
}

func TestArc_InnerRadiusStartEndAngles(t *testing.T) {
	arc := bellui.With(canvas.NewArc(90, 180, 0.5, color.NRGBA{R: 255, G: 200, B: 0, A: 180}), func(a *canvas.Arc) {
		a.SetCornerRadius(5)
		a.SetStrokeWidth(2)
		a.SetStrokeColor(color.Black)
	})

	arc.Resize(geo.NewSize(50, 50))
	test.AssertObjectRendersToMarkup(t, "arc.xml", arc)

	c := software.NewCanvas()
	c.SetContent(arc)
	c.Resize(geo.NewSize(60, 60))

	arc.SetStartAngle(0)
	arc.SetEndAngle(360)
	test.AssertRendersToImage(t, "arc_full_stroke.png", c)

	arc.SetStrokeWidth(0)
	test.AssertRendersToImage(t, "arc_full.png", c)

	arc.SetCutoutRatio(0)
	test.AssertRendersToImage(t, "arc_full_no_inner_radius.png", c)

	arc.SetStartAngle(120)
	arc.SetEndAngle(220)
	test.AssertRendersToImage(t, "arc_120_220_rounded.png", c)

	arc.SetCutoutRatio(0.38)
	arc.SetStartAngle(150)
	arc.SetEndAngle(350)
	test.AssertRendersToImage(t, "arc_150_350_rounded.png", c)

	arc.SetCutoutRatio(0.57)
	arc.SetStartAngle(55)
	arc.SetEndAngle(350)
	arc.SetStrokeWidth(1)
	test.AssertRendersToImage(t, "arc_55_350_rounded_stroke.png", c)

	arc.SetCornerRadius(0)
	arc.SetCutoutRatio(0.77)
	arc.SetStartAngle(80)
	arc.SetEndAngle(110)
	arc.SetStrokeWidth(0)
	test.AssertRendersToImage(t, "arc_80_100.png", c)

	arc.SetCutoutRatio(0)
	arc.SetStartAngle(-30)
	arc.SetEndAngle(-50)
	arc.SetStrokeWidth(3)
	test.AssertRendersToImage(t, "arc_negative_30_50_stroke.png", c)
}

func TestArc_RadiusMaximum(t *testing.T) {
	arc := bellui.With(canvas.NewArc(80, 220, 0.5, color.NRGBA{R: 255, G: 200, B: 0, A: 180}), func(a *canvas.Arc) {
		a.SetCornerRadius(canvas.RadiusMaximum)
		a.SetStrokeWidth(2)
		a.SetStrokeColor(color.Black)
	})

	arc.Resize(geo.NewSize(50, 50))
	test.AssertObjectRendersToMarkup(t, "maximum_rounded_arc.xml", arc)

	c := software.NewCanvas()
	c.SetContent(arc)
	c.Resize(geo.NewSize(60, 60))

	test.AssertRendersToImage(t, "maximum_rounded_arc_80_220_stroke.png", c)

	arc.SetStrokeWidth(0)
	test.AssertRendersToImage(t, "maximum_rounded_arc_80_220.png", c)

	arc.SetCutoutRatio(0)
	test.AssertRendersToImage(t, "maximum_rounded_arc_80_220_no_inner_radius.png", c)

	arc.SetEndAngle(110)
	arc.SetCutoutRatio(0.38)
	test.AssertRendersToImage(t, "maximum_rounded_arc_80_110.png", c)

	arc.SetCutoutRatio(0)
	test.AssertRendersToImage(t, "maximum_rounded_arc_80_110_no_inner_radius.png", c)

	arc.SetStartAngle(0)
	arc.SetEndAngle(350)
	arc.SetCutoutRatio(0.77)
	test.AssertRendersToImage(t, "maximum_rounded_arc_0_350.png", c)

	arc.SetCutoutRatio(0)
	test.AssertRendersToImage(t, "maximum_rounded_arc_0_350_no_inner_radius.png", c)
}
