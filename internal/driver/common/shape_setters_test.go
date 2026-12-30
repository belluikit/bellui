package common

import (
	"image"
	"image/color"
	"image/draw"
	"reflect"
	"strings"
	"testing"

	"github.com/belluikit/bellui/v2/internal/shapes"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/widget"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/build"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
)

// shapeSetter is a case of one setter: a new shape, and how to set the value on
// it, the same one each time.
type shapeSetter struct {
	make      func() core.CanvasObject
	set       func(core.CanvasObject)
	got       func(core.CanvasObject) any
	want      any
	looksSame bool // the change can't be seen in a picture of the software painter
	always    bool // a function, which can't be compared, so the same one again draws
}

func shapeCase[S core.CanvasObject, V any](make func() S, set func(S, V), get func(S) V, v V) shapeSetter {
	return shapeSetter{
		make: func() core.CanvasObject {
			s := make()
			s.Resize(geo.NewSize(90, 60))
			s.Move(geo.NewPos(30, 20))
			return s
		},
		set:  func(o core.CanvasObject) { set(o.(S), v) },
		got:  func(o core.CanvasObject) any { return get(o.(S)) },
		want: v,
	}
}

func someRectangle() *canvas.Rectangle {
	r := canvas.NewRectangle(red)
	r.SetStrokeColor(color.Black)
	r.SetStrokeWidth(2)
	return r
}

func someCircle() *canvas.Circle {
	c := canvas.NewCircle(red)
	c.SetStrokeColor(color.Black)
	c.SetStrokeWidth(2)
	return c
}

func someLine() *canvas.Line { return canvas.NewLine(red) }

func someArc() *canvas.Arc {
	a := canvas.NewArc(0, 200, 0.4, red)
	a.SetStrokeColor(color.Black)
	a.SetStrokeWidth(2)
	return a
}

func somePolygon() *canvas.Polygon {
	p := canvas.NewPolygon(5, red)
	p.SetStrokeColor(color.Black)
	p.SetStrokeWidth(2)
	return p
}

func someRipple() *canvas.Ripple {
	r := canvas.NewRipple(red)
	r.SetRadius(200)
	r.SetOpacity(0.8)
	return r
}

func smallRipple() *canvas.Ripple {
	r := someRipple()
	r.SetRadius(20)
	return r
}

func someShadow() *canvas.BoxShadow  { return canvas.NewBoxShadow(color.Black, 8) }
func someBlur() *canvas.BackdropBlur { return canvas.NewBackdropBlur(5) }

func someLinear() *canvas.LinearGradient { return canvas.NewVerticalGradient(red, color.Black) }
func someRadial() *canvas.RadialGradient { return canvas.NewRadialGradient(red, color.Black) }

func someText() *canvas.Text { return canvas.NewText("Some text", red) }

func someStyledText() *canvas.StyledText {
	return canvas.NewStyledText([]canvas.TextRun{{Text: "one "}, {Text: "two"}}, red)
}

func someTextOnPath() *canvas.TextOnPath {
	return canvas.NewTextOnPath("Curved", red, func(t *canvas.TextOnPath) {
		t.MoveTo(0, 40)
		t.QuadTo(45, 10, 90, 40)
	})
}

func somePath() *canvas.Path {
	p := canvas.NewPath(func(p *canvas.Path) {
		p.MoveTo(10, 50)
		p.LineTo(45, 5)
		p.LineTo(80, 50)
		p.LineTo(10, 20)
		p.LineTo(80, 20)
	})
	p.SetFillColor(red)
	p.SetStrokeColor(color.Black)
	p.SetStrokeWidth(6)
	return p
}

func dashedPath() *canvas.Path {
	p := somePath()
	p.SetDashPattern([]float32{8, 8})
	return p
}

func someScene() *canvas.Scene3D {
	s := canvas.NewScene3D()
	s.SetMeshes([]canvas.Mesh3D{triangle(red, 0, 1, 2)})
	return s
}

// backScene shows the back of its triangle.
func backScene() *canvas.Scene3D {
	s := canvas.NewScene3D()
	s.SetMeshes([]canvas.Mesh3D{triangle(red, 0, 2, 1)})
	return s
}

func triangle(c color.Color, a, b, d int) canvas.Mesh3D {
	return canvas.Mesh3D{
		Vertices:  []canvas.Vec3{{X: -1, Y: -1}, {X: 1, Y: -1}, {Y: 1}},
		Faces:     []canvas.Face{{A: a, B: b, C: d}},
		FillColor: c,
	}
}

func picture(w, h int, c color.Color) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Rect, image.NewUniform(c), image.Point{}, draw.Src)
	img.Set(0, 0, color.Black)
	return img
}

var (
	greenPicture = picture(8, 4, green)
	generate     = func(w, h int) image.Image { return picture(w, h, green) }
)

func someImage() *canvas.Image { return canvas.NewImageFromImage(picture(8, 4, red)) }

func someRaster() *canvas.Raster {
	return canvas.NewRaster(func(w, h int) image.Image { return picture(w, h, red) })
}

func pixelRaster() *canvas.Raster {
	r := canvas.NewRaster(nil)
	r.SetPixels([]byte{0xff, 0, 0, 0xff, 0, 0xff, 0, 0xff}, 2, 1)
	return r
}

// unseenShape is for what the software painter, which makes the pictures, does not
// draw: a ripple and a blur.
func unseenShape(c shapeSetter) shapeSetter {
	c.looksSame = true
	return c
}

var threeStops = []canvas.GradientStop{{Color: green}, {Color: color.White, Position: 0.5}, {Color: red, Position: 1}}

type (
	picImage       = canvas.Image
	raster         = canvas.Raster
	path           = canvas.Path
	scene          = canvas.Scene3D
	text           = canvas.Text
	styledText     = canvas.StyledText
	textOnPath     = canvas.TextOnPath
	arc            = canvas.Arc
	polygon        = canvas.Polygon
	ripple         = canvas.Ripple
	boxShadow      = canvas.BoxShadow
	backdropBlur   = canvas.BackdropBlur
	linearGradient = canvas.LinearGradient
	radialGradient = canvas.RadialGradient
	rectangle      = canvas.Rectangle
	circle         = canvas.Circle
	line           = canvas.Line
)

var (
	greenColor color.Color = green

	shapeSetters = map[string]shapeSetter{
		"Rectangle.FillColor":               shapeCase(someRectangle, (*rectangle).SetFillColor, (*rectangle).FillColor, greenColor),
		"Rectangle.StrokeColor":             shapeCase(someRectangle, (*rectangle).SetStrokeColor, (*rectangle).StrokeColor, greenColor),
		"Rectangle.StrokeWidth":             shapeCase(someRectangle, (*rectangle).SetStrokeWidth, (*rectangle).StrokeWidth, 6),
		"Rectangle.CornerRadius":            shapeCase(someRectangle, (*rectangle).SetCornerRadius, (*rectangle).CornerRadius, 15),
		"Rectangle.TopLeftCornerRadius":     shapeCase(someRectangle, (*rectangle).SetTopLeftCornerRadius, (*rectangle).TopLeftCornerRadius, 15),
		"Rectangle.TopRightCornerRadius":    shapeCase(someRectangle, (*rectangle).SetTopRightCornerRadius, (*rectangle).TopRightCornerRadius, 15),
		"Rectangle.BottomLeftCornerRadius":  shapeCase(someRectangle, (*rectangle).SetBottomLeftCornerRadius, (*rectangle).BottomLeftCornerRadius, 15),
		"Rectangle.BottomRightCornerRadius": shapeCase(someRectangle, (*rectangle).SetBottomRightCornerRadius, (*rectangle).BottomRightCornerRadius, 15),
		"Rectangle.Aspect":                  shapeCase(someRectangle, (*rectangle).SetAspect, (*rectangle).Aspect, 1),

		"Circle.FillColor":   shapeCase(someCircle, (*circle).SetFillColor, (*circle).FillColor, greenColor),
		"Circle.StrokeColor": shapeCase(someCircle, (*circle).SetStrokeColor, (*circle).StrokeColor, greenColor),
		"Circle.StrokeWidth": shapeCase(someCircle, (*circle).SetStrokeWidth, (*circle).StrokeWidth, 6),
		"Circle.Position1":   shapeCase(someCircle, (*circle).SetPosition1, (*circle).Position1, geo.NewPos(80, 40)),
		"Circle.Position2":   shapeCase(someCircle, (*circle).SetPosition2, (*circle).Position2, geo.NewPos(180, 90)),

		"Line.StrokeColor": shapeCase(someLine, (*line).SetStrokeColor, (*line).StrokeColor, greenColor),
		"Line.StrokeWidth": shapeCase(someLine, (*line).SetStrokeWidth, (*line).StrokeWidth, 6),
		"Line.Position1":   shapeCase(someLine, (*line).SetPosition1, (*line).Position1, geo.NewPos(80, 90)),
		"Line.Position2":   shapeCase(someLine, (*line).SetPosition2, (*line).Position2, geo.NewPos(180, 5)),

		"Arc.FillColor":    shapeCase(someArc, (*arc).SetFillColor, (*arc).FillColor, greenColor),
		"Arc.StrokeColor":  shapeCase(someArc, (*arc).SetStrokeColor, (*arc).StrokeColor, greenColor),
		"Arc.StrokeWidth":  shapeCase(someArc, (*arc).SetStrokeWidth, (*arc).StrokeWidth, 6),
		"Arc.StartAngle":   shapeCase(someArc, (*arc).SetStartAngle, (*arc).StartAngle, 60),
		"Arc.EndAngle":     shapeCase(someArc, (*arc).SetEndAngle, (*arc).EndAngle, 90),
		"Arc.CornerRadius": shapeCase(someArc, (*arc).SetCornerRadius, (*arc).CornerRadius, 6),
		"Arc.CutoutRatio":  shapeCase(someArc, (*arc).SetCutoutRatio, (*arc).CutoutRatio, 0.8),

		"Polygon.FillColor":    shapeCase(somePolygon, (*polygon).SetFillColor, (*polygon).FillColor, greenColor),
		"Polygon.StrokeColor":  shapeCase(somePolygon, (*polygon).SetStrokeColor, (*polygon).StrokeColor, greenColor),
		"Polygon.StrokeWidth":  shapeCase(somePolygon, (*polygon).SetStrokeWidth, (*polygon).StrokeWidth, 6),
		"Polygon.CornerRadius": shapeCase(somePolygon, (*polygon).SetCornerRadius, (*polygon).CornerRadius, 8),
		"Polygon.Angle":        shapeCase(somePolygon, (*polygon).SetAngle, (*polygon).Angle, 20),
		"Polygon.Sides":        shapeCase(somePolygon, (*polygon).SetSides, (*polygon).Sides, 3),

		"Ripple.Color":                   unseenShape(shapeCase(someRipple, (*ripple).SetColor, (*ripple).Color, greenColor)),
		"Ripple.Opacity":                 unseenShape(shapeCase(someRipple, (*ripple).SetOpacity, (*ripple).Opacity, 0.3)),
		"Ripple.CornerRadius":            unseenShape(shapeCase(someRipple, (*ripple).SetCornerRadius, (*ripple).CornerRadius, 15)),
		"Ripple.TopLeftCornerRadius":     unseenShape(shapeCase(someRipple, (*ripple).SetTopLeftCornerRadius, (*ripple).TopLeftCornerRadius, 15)),
		"Ripple.TopRightCornerRadius":    unseenShape(shapeCase(someRipple, (*ripple).SetTopRightCornerRadius, (*ripple).TopRightCornerRadius, 15)),
		"Ripple.BottomLeftCornerRadius":  unseenShape(shapeCase(someRipple, (*ripple).SetBottomLeftCornerRadius, (*ripple).BottomLeftCornerRadius, 15)),
		"Ripple.BottomRightCornerRadius": unseenShape(shapeCase(someRipple, (*ripple).SetBottomRightCornerRadius, (*ripple).BottomRightCornerRadius, 15)),
		"Ripple.Center":                  unseenShape(shapeCase(smallRipple, (*ripple).SetCenter, (*ripple).Center, geo.NewPos(40, 30))),
		"Ripple.Radius":                  unseenShape(shapeCase(smallRipple, (*ripple).SetRadius, (*ripple).Radius, 30)),

		"BoxShadow.Color":        shapeCase(someShadow, (*boxShadow).SetColor, (*boxShadow).Color, greenColor),
		"BoxShadow.BlurRadius":   shapeCase(someShadow, (*boxShadow).SetBlurRadius, (*boxShadow).BlurRadius, 3),
		"BoxShadow.OffsetX":      shapeCase(someShadow, (*boxShadow).SetOffsetX, (*boxShadow).OffsetX, 6),
		"BoxShadow.OffsetY":      shapeCase(someShadow, (*boxShadow).SetOffsetY, (*boxShadow).OffsetY, 6),
		"BoxShadow.CornerRadius": shapeCase(someShadow, (*boxShadow).SetCornerRadius, (*boxShadow).CornerRadius, 15),

		"BackdropBlur.BlurRadius": unseenShape(shapeCase(someBlur, (*backdropBlur).SetBlurRadius, (*backdropBlur).BlurRadius, 9)),

		"LinearGradient.StartColor": shapeCase(someLinear, (*linearGradient).SetStartColor, (*linearGradient).StartColor, greenColor),
		"LinearGradient.EndColor":   shapeCase(someLinear, (*linearGradient).SetEndColor, (*linearGradient).EndColor, greenColor),
		"LinearGradient.Angle":      shapeCase(someLinear, (*linearGradient).SetAngle, (*linearGradient).Angle, 90),
		"LinearGradient.Stops":      shapeCase(someLinear, (*linearGradient).SetStops, (*linearGradient).Stops, threeStops),

		"RadialGradient.StartColor":    shapeCase(someRadial, (*radialGradient).SetStartColor, (*radialGradient).StartColor, greenColor),
		"RadialGradient.EndColor":      shapeCase(someRadial, (*radialGradient).SetEndColor, (*radialGradient).EndColor, greenColor),
		"RadialGradient.CenterOffsetX": shapeCase(someRadial, (*radialGradient).SetCenterOffsetX, (*radialGradient).CenterOffsetX, 0.3),
		"RadialGradient.CenterOffsetY": shapeCase(someRadial, (*radialGradient).SetCenterOffsetY, (*radialGradient).CenterOffsetY, 0.3),
		"RadialGradient.Stops":         shapeCase(someRadial, (*radialGradient).SetStops, (*radialGradient).Stops, threeStops),

		"Text.Text":       shapeCase(someText, (*text).SetText, (*text).Text, "Other"),
		"Text.Alignment":  shapeCase(someText, (*text).SetAlignment, (*text).Alignment, bellui.TextAlignTrailing),
		"Text.Color":      shapeCase(someText, (*text).SetColor, (*text).Color, greenColor),
		"Text.TextSize":   shapeCase(someText, (*text).SetTextSize, (*text).TextSize, 30),
		"Text.FontSource": shapeCase(someText, (*text).SetFontSource, (*text).FontSource, bellui.Resource(theme.TextMonospaceFont())),
		"Text.TextStyle":  shapeCase(someText, (*text).SetTextStyle, (*text).TextStyle, bellui.TextStyle{Bold: true}),
		"Text.Rotation":   shapeCase(someText, (*text).SetRotation, (*text).Rotation, 30),
		// The software painter, which makes the pictures, places whole pixels.
		"Text.SubPixel": unseenShape(shapeCase(someText, (*text).SetSubPixel, (*text).SubPixel, true)),

		"StyledText.Runs":      shapeCase(someStyledText, (*styledText).SetRuns, (*styledText).Runs, []canvas.TextRun{{Text: "one "}, {Text: "too", Color: green}}),
		"StyledText.Alignment": shapeCase(someStyledText, (*styledText).SetAlignment, (*styledText).Alignment, bellui.TextAlignTrailing),
		"StyledText.Color":     shapeCase(someStyledText, (*styledText).SetColor, (*styledText).Color, greenColor),
		"StyledText.TextSize":  shapeCase(someStyledText, (*styledText).SetTextSize, (*styledText).TextSize, 30),

		"TextOnPath.Text":          shapeCase(someTextOnPath, (*textOnPath).SetText, (*textOnPath).Text, "Other"),
		"TextOnPath.Offset":        shapeCase(someTextOnPath, (*textOnPath).SetOffset, (*textOnPath).Offset, 20),
		"TextOnPath.BaselineShift": shapeCase(someTextOnPath, (*textOnPath).SetBaselineShift, (*textOnPath).BaselineShift, 9),
		"TextOnPath.Color":         shapeCase(someTextOnPath, (*textOnPath).SetColor, (*textOnPath).Color, greenColor),
		"TextOnPath.TextSize":      shapeCase(someTextOnPath, (*textOnPath).SetTextSize, (*textOnPath).TextSize, 30),
		"TextOnPath.FontSource":    shapeCase(someTextOnPath, (*textOnPath).SetFontSource, (*textOnPath).FontSource, bellui.Resource(theme.TextMonospaceFont())),
		"TextOnPath.TextStyle":     shapeCase(someTextOnPath, (*textOnPath).SetTextStyle, (*textOnPath).TextStyle, bellui.TextStyle{Bold: true}),

		"Path.FillColor":   shapeCase(somePath, (*path).SetFillColor, (*path).FillColor, greenColor),
		"Path.FillRule":    shapeCase(somePath, (*path).SetFillRule, (*path).FillRule, canvas.FillRuleEvenOdd),
		"Path.StrokeColor": shapeCase(somePath, (*path).SetStrokeColor, (*path).StrokeColor, greenColor),
		"Path.StrokeWidth": shapeCase(somePath, (*path).SetStrokeWidth, (*path).StrokeWidth, 2),
		"Path.LineCap":     shapeCase(somePath, (*path).SetLineCap, (*path).LineCap, canvas.LineCapRound),
		"Path.LineJoin":    shapeCase(somePath, (*path).SetLineJoin, (*path).LineJoin, canvas.LineJoinRound),
		"Path.MiterLimit":  shapeCase(somePath, (*path).SetMiterLimit, (*path).MiterLimit, 1),
		"Path.DashPattern": shapeCase(somePath, (*path).SetDashPattern, (*path).DashPattern, []float32{9, 3}),
		"Path.DashOffset":  shapeCase(dashedPath, (*path).SetDashOffset, (*path).DashOffset, 5),

		"Scene3D.Camera":          shapeCase(someScene, (*scene).SetCamera, (*scene).Camera, canvas.Camera3D{Position: canvas.Vec3{Z: 9}, Up: canvas.Vec3{Y: 1}}),
		"Scene3D.Meshes":          shapeCase(someScene, (*scene).SetMeshes, (*scene).Meshes, []canvas.Mesh3D{triangle(green, 0, 1, 2)}),
		"Scene3D.Lights":          shapeCase(someScene, (*scene).SetLights, (*scene).Lights, []canvas.Light3D{{Direction: canvas.Vec3{Z: 1}, Ambient: 0.1}}),
		"Scene3D.Background":      shapeCase(someScene, (*scene).SetBackground, (*scene).Background, greenColor),
		"Scene3D.BackfaceCulling": shapeCase(backScene, (*scene).SetBackfaceCulling, (*scene).BackfaceCulling, true),

		"Image.Image":        shapeCase(someImage, (*picImage).SetImage, (*picImage).Image, greenPicture),
		"Image.Translucency": shapeCase(someImage, (*picImage).SetTranslucency, (*picImage).Translucency, 0.5),
		"Image.FillMode":     shapeCase(someImage, (*picImage).SetFillMode, (*picImage).FillMode, canvas.ImageFillContain),
		"Image.ScaleMode":    shapeCase(someImage, (*picImage).SetScaleMode, (*picImage).ScaleMode, canvas.ImageScalePixels),
		"Image.CornerRadius": shapeCase(someImage, (*picImage).SetCornerRadius, (*picImage).CornerRadius, 15),
		"Image.Resource":     shapeCase(someImage, (*picImage).SetResource, (*picImage).Resource, bellui.Resource(theme.ConfirmIcon())),
		"Image.File":         shapeCase(someImage, (*picImage).SetFile, (*picImage).File, "../../painter/testdata/svg-stroke-default.png"),

		"Raster.Translucency": shapeCase(someRaster, (*raster).SetTranslucency, (*raster).Translucency, 0.5),
		"Raster.ScaleMode":    shapeCase(pixelRaster, (*raster).SetScaleMode, (*raster).ScaleMode, canvas.ImageScalePixels),
		// The software painter, which makes the pictures, has no textures to keep.
		"Raster.Streaming": unseenShape(shapeCase(someRaster, (*raster).SetStreaming, (*raster).Streaming, true)),
		"Raster.Generator": {
			make:   func() core.CanvasObject { r := someRaster(); r.Resize(geo.NewSize(90, 60)); return r },
			set:    func(o core.CanvasObject) { o.(*raster).SetGenerator(generate) },
			got:    func(o core.CanvasObject) any { return o.(*raster).Generator() },
			always: true,
		},
	}
)

// Every setter that has a getter of its name has a case above. Those every shape
// has are tested with the type they come from.
func TestShapeSetters_AreAllHere(t *testing.T) {
	found := 0
	for _, shape := range []core.CanvasObject{
		&canvas.StyledText{}, &canvas.Text{}, &canvas.TextOnPath{}, &canvas.Path{}, &canvas.Scene3D{}, &canvas.Image{}, &canvas.Raster{}, &canvas.Arc{}, &canvas.BackdropBlur{}, &canvas.BoxShadow{}, &canvas.Circle{}, &canvas.Line{},
		&canvas.LinearGradient{}, &canvas.Polygon{}, &canvas.RadialGradient{}, &canvas.Rectangle{}, &canvas.Ripple{},
	} {
		typ := reflect.TypeOf(shape)
		for i := range typ.NumMethod() {
			name, isSetter := strings.CutPrefix(typ.Method(i).Name, "Set")
			if _, has := typ.MethodByName(name); !isSetter || !has || name == "MinSize" || name == "Transform" {
				continue
			}
			found++
			_, tested := shapeSetters[typ.Elem().Name()+"."+name]
			assert.True(t, tested, "no case for %s.%s", typ.Elem().Name(), name)
		}
	}
	assert.Equal(t, len(shapeSetters), found, "a case is for no setter")
}

// Each setter, called on a shape that is drawn already, has to look like one that
// had the value from the start, with no Refresh call.
func TestShapeSetters_ShowTheChange(t *testing.T) {
	for name, tt := range shapeSetters {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			show := func(o core.CanvasObject) core.Canvas {
				w := test.NewTempWindow(t, container.NewWithoutLayout(o))
				w.Resize(geo.NewSize(260, 180))
				test.Frame(w.Canvas())
				return w.Canvas()
			}
			fresh := tt.make()
			tt.set(fresh)
			want := show(fresh).Capture()

			drawn := tt.make()
			c := show(drawn)
			before := c.Capture()
			tt.set(drawn)
			if !tt.always {
				assert.Equal(t, tt.want, tt.got(drawn))
			}
			test.Frame(c)
			after := c.Capture()
			assert.True(t, reflect.DeepEqual(want, after), "the change is not shown")
			if i, ok := drawn.(*canvas.Image); ok {
				assert.NotNil(t, i.Image(), "the case proves nothing: no picture was read")
			}
			if !tt.looksSame {
				assert.False(t, reflect.DeepEqual(before, after), "the case proves nothing: nothing changed")
			}
		})
	}
}

// outer is a shape an app built on one of Bellui's. The canvas knows only it, and
// not the shape inside.
type outer struct{ canvas.Rectangle }

// On a driver's canvas each setter asks for a frame that draws something, and the
// same value again asks for none.
func TestShapeSetters_DrawOnce(t *testing.T) {
	cases := map[string]shapeSetter{"a type that embeds a shape": {
		make: func() core.CanvasObject {
			o := &outer{}
			o.Resize(geo.NewSize(90, 60))
			return o
		},
		set: func(o core.CanvasObject) { o.(*outer).SetFillColor(green) },
	}}
	for name, tt := range shapeSetters {
		cases[name] = tt
	}
	for name, tt := range cases {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			shape := tt.make()
			c := drawnCanvas(container.NewWithoutLayout(shape))
			frame := func() (asked, draws bool) {
				asked = c.CheckDirtyAndClear()
				for range 4 {
					c.EnsureMinSize()
					_, _, set := c.PartialDirtyRegion()
					draws = draws || set
					c.CheckDirtyAndClear()
				}
				return asked, draws
			}
			frame()
			asked, draws := frame()
			require.False(t, asked || draws, "it does not come to rest")

			tt.set(shape)
			asked, draws = frame()
			assert.True(t, asked, "the change asks for no frame")
			if build.PartialRepaint { // others don't ask for a region
				assert.True(t, draws, "the change draws nothing")
			}
			if tt.always {
				return
			}

			tt.set(shape)
			asked, draws = frame()
			assert.False(t, asked, "the same value again asks for a frame")
			assert.False(t, draws, "the same value again draws")
		})
	}
}

// What builds a path, or adds to a scene, shows without a Refresh too.
func TestShapes_DrawWhatIsAdded(t *testing.T) {
	path, text, scene := somePath(), someTextOnPath(), canvas.NewScene3D()
	type builder interface {
		MoveTo(x, y float32)
		LineTo(x, y float32)
		QuadTo(cx, cy, x, y float32)
		CubicTo(cx1, cy1, cx2, cy2, x, y float32)
		Close()
		Reset()
	}
	test.NewTempApp(t)
	c := drawnCanvas(container.NewStack(path, text, scene))
	draws := func(what string, change func()) {
		c.EnsureMinSize()
		c.CheckDirtyAndClear()
		path.Elements() // as a painter does
		text.Elements()
		require.False(t, c.IsDirty())
		change()
		assert.True(t, c.IsDirty(), what)
	}
	for name, p := range map[string]builder{"Path": path, "TextOnPath": text} {
		draws(name+".MoveTo", func() { p.MoveTo(1, 1) })
		draws(name+".LineTo", func() { p.LineTo(9, 1) })
		draws(name+".QuadTo", func() { p.QuadTo(9, 1, 9, 9) })
		draws(name+".CubicTo", func() { p.CubicTo(9, 1, 9, 9, 1, 9) })
		draws(name+".Close", p.Close)
		draws(name+".Reset", p.Reset)
		c.EnsureMinSize()
		c.CheckDirtyAndClear()
		p.Reset()
		assert.False(t, c.IsDirty(), "nothing was there to take away")
	}
	draws("Scene3D.AddMesh", func() { scene.AddMesh(triangle(red, 0, 1, 2)) })
}

// The lists a shape got and those it gives away are not the ones it draws.
func TestShapeSetters_KeepTheirOwnLists(t *testing.T) {
	stops := []canvas.GradientStop{{Color: red}}
	g, r := someLinear(), someRadial()
	g.SetStops(stops)
	r.SetStops(stops)
	runs := []canvas.TextRun{{Text: "a"}}
	st := someStyledText()
	st.SetRuns(runs)
	dashes := []float32{1, 2}
	p := somePath()
	p.SetDashPattern(dashes)
	meshes := []canvas.Mesh3D{triangle(red, 0, 1, 2)}
	lights := []canvas.Light3D{{Ambient: 0.5}}
	s := canvas.NewScene3D()
	s.SetMeshes(meshes)
	s.SetLights(lights)

	stops[0].Color, runs[0].Text, dashes[0], lights[0].Ambient = green, "b", 9, 1
	meshes[0].Vertices[0].X, meshes[0].Faces[0].A = 9, 9
	for range 2 {
		assert.Equal(t, red, g.Stops()[0].Color)
		assert.Equal(t, red, r.Stops()[0].Color)
		assert.Equal(t, "a", st.Runs()[0].Text)
		assert.Equal(t, float32(1), p.DashPattern()[0])
		assert.Equal(t, float32(0.5), s.Lights()[0].Ambient)
		assert.Equal(t, triangle(red, 0, 1, 2), s.Meshes()[0])

		g.Stops()[0].Color, r.Stops()[0].Color, st.Runs()[0].Text = green, green, "b"
		p.DashPattern()[0], s.Lights()[0].Ambient = 9, 1
		s.Meshes()[0].Vertices[0].X = 9
	}
	added := triangle(green, 0, 1, 2)
	s.AddMesh(added)
	added.Vertices[0].X = 9
	assert.Equal(t, triangle(green, 0, 1, 2), s.Meshes()[1])
}

// A picture has one source, so a new one from anywhere takes the place of the one
// before, and nothing of that one is left.
func TestImage_HasOneSource(t *testing.T) {
	test.NewTempApp(t)
	file, res := "../../painter/testdata/svg-stroke-default.png", bellui.Resource(theme.ConfirmIcon())
	set := map[string]func(*canvas.Image){
		"file":     func(i *canvas.Image) { i.SetFile(file) },
		"resource": func(i *canvas.Image) { i.SetResource(res) },
		"image":    func(i *canvas.Image) { i.SetImage(greenPicture) },
	}
	unset := map[string]func(*canvas.Image){
		"file":     func(i *canvas.Image) { i.SetFile("") },
		"resource": func(i *canvas.Image) { i.SetResource(nil) },
		"image":    func(i *canvas.Image) { i.SetImage(nil) },
	}
	show := func(i *canvas.Image) (image.Image, core.Canvas) {
		w := test.NewTempWindow(t, container.NewWithoutLayout(i))
		w.Resize(geo.NewSize(120, 90))
		i.Resize(geo.NewSize(90, 60))
		test.Frame(w.Canvas())
		return w.Canvas().Capture(), w.Canvas()
	}
	empty, _ := show(&canvas.Image{})
	for to, setTo := range set {
		fresh := &canvas.Image{}
		setTo(fresh)
		want, _ := show(fresh)
		assert.False(t, reflect.DeepEqual(want, empty), to)
		for from, setFrom := range set {
			i := &canvas.Image{}
			setFrom(i)
			_, c := show(i)
			setTo(i)
			for other, take := range unset {
				if other != to {
					take(i) // is not where the picture is from
				}
			}
			test.Frame(c)
			assert.True(t, reflect.DeepEqual(want, c.Capture()), "%s after %s", to, from)
			unset[to](i)
			test.Frame(c)
			assert.True(t, reflect.DeepEqual(empty, c.Capture()), "nothing after %s", to)
			assert.Nil(t, i.Image())
		}
	}
}

// opened counts how often it is read.
type opened struct {
	bellui.Resource
	times int
}

func (o *opened) Content() []byte { o.times++; return o.Resource.Content() }

// An image that nobody has drawn yet, or that gets several pictures before the
// next frame, reads only the last of them.
func TestImage_ReadsWhatItDraws(t *testing.T) {
	test.NewTempApp(t)
	first, second := &opened{Resource: theme.CancelIcon()}, &opened{Resource: theme.ConfirmIcon()}
	i := &canvas.Image{}
	i.SetResource(first)
	i.SetResource(second)
	assert.Zero(t, first.times+second.times, "a setter reads nothing")

	w := test.NewTempWindow(t, i)
	w.Resize(geo.NewSize(50, 50))
	test.Frame(w.Canvas())
	w.Canvas().Capture()
	assert.Zero(t, first.times)
	assert.NotZero(t, second.times)
}

// The minimum size of an image that keeps the size of its picture follows both.
func TestImage_OriginalSize(t *testing.T) {
	test.NewTempApp(t)
	one := geo.NewSize(1, 1)
	i := canvas.NewImageFromImage(picture(8, 4, red))
	assert.Equal(t, one, i.MinSize())
	i.SetFillMode(canvas.ImageFillOriginal)
	assert.Equal(t, geo.NewSize(8, 4), i.MinSize())
	i.SetImage(picture(20, 30, red))
	assert.Equal(t, geo.NewSize(20, 30), i.MinSize())
	i.SetFillMode(canvas.ImageFillContain)
	assert.Equal(t, one, i.MinSize())

	i.SetFile("../../painter/testdata/svg-stroke-default.png")
	assert.Equal(t, one, i.MinSize())
	i.SetFillMode(canvas.ImageFillOriginal)
	logo := i.MinSize()
	require.Greater(t, logo.Width, float32(20))
	i.SetFillMode(canvas.ImageFillStretch)
	assert.Equal(t, one, i.MinSize())
	i.SetFillMode(canvas.ImageFillOriginal)
	assert.Equal(t, logo, i.MinSize())
	i.SetFile("")
	assert.Equal(t, one, i.MinSize())

	i.SetMinSize(geo.NewSize(70, 70))
	i.SetFillMode(canvas.ImageFillContain)
	assert.Equal(t, geo.NewSize(70, 70), i.MinSize(), "one the app set stays")
}

// A frame of a video may be the same slice with other bytes in it, so it is drawn
// each time. A raster without a generator that gets none is not.
func TestRaster_DrawsEveryFrame(t *testing.T) {
	test.NewTempApp(t)
	r := canvas.NewRaster(nil)
	c := drawnCanvas(container.NewStack(r))
	draws := func(change func()) bool {
		c.EnsureMinSize()
		c.CheckDirtyAndClear()
		change()
		return c.IsDirty()
	}
	pix, yuv := make([]byte, 4), image.NewYCbCr(image.Rect(0, 0, 2, 2), image.YCbCrSubsampleRatio420)
	for range 2 {
		assert.True(t, draws(func() { r.SetPixels(pix, 1, 1) }))
	}
	for range 2 {
		assert.True(t, draws(func() { r.SetYCbCr(yuv, canvas.YCbCrBT709, false) }))
	}
	assert.False(t, draws(func() { r.SetGenerator(nil) }))
}

// The texture of a streaming raster stays, unless it was made for another way of
// scaling.
func TestRaster_StreamingTextureForAnotherScaleMode(t *testing.T) {
	test.NewTempApp(t)
	r := pixelRaster()
	r.SetStreaming(true)
	c := drawnCanvas(container.NewStack(r))
	p := &recordingPainter{}
	c.SetPainter(p)
	freed := func() int {
		n := len(p.freed)
		c.Refresh(r) // drawnCanvas only notes that a setter asks for it
		c.FreeDirtyTextures()
		return len(p.freed) - n
	}
	freed()
	r.SetPixels([]byte{1, 0, 0, 0xff, 0, 1, 0, 0xff}, 2, 1)
	assert.Zero(t, freed())
	r.SetScaleMode(canvas.ImageScalePixels)
	assert.NotZero(t, freed())
	assert.Zero(t, freed(), "once is enough")
}

// countingCanvas notes what is refreshed.
type countingCanvas struct {
	drawingCanvas
	refreshed []core.CanvasObject
}

func (c *countingCanvas) Refresh(o core.CanvasObject) {
	c.refreshed = append(c.refreshed, o)
	c.drawingCanvas.Refresh(o)
}

// A label draws its texts with itself, so they don't ask for it too: that made a
// frame that changes 2000 labels 9% dearer.
func TestShapeSetters_ALabelIsDrawnOnce(t *testing.T) {
	test.NewTempApp(t)
	label := widget.NewLabel("one two three four")
	label.SetWrapping(bellui.TextWrapWord)
	w := test.NewTempWindow(t, label)
	w.Resize(geo.NewSize(60, 180))
	test.Frame(w.Canvas())
	counting := &countingCanvas{drawingCanvas: drawingCanvas{markingCanvas{sizedCanvas: sizedCanvas{Canvas: w.Canvas()}, c: &Canvas{}}}}
	counting.c.Initialize(counting, func() {})
	counting.c.SetContentTreeAndFocusMgr(label)

	label.SetImportance(widget.DangerImportance) // another size makes a text ask in Resize
	tree.Settle()
	require.NotEmpty(t, counting.refreshed)
	for _, o := range counting.refreshed {
		_, isText := o.(*canvas.Text)
		assert.False(t, isText, "a text asks by itself")
	}
	assert.False(t, shapes.Held())
}

// A frame that leaves a path out, as it is out of sight, reads none of its
// elements. The next one may bring it into sight, so it asks again.
func TestShapes_DrawAfterAFrameWithoutThem(t *testing.T) {
	test.NewTempApp(t)
	path, text := somePath(), someTextOnPath()
	c := queueingCanvasOf(container.NewStack(path, text))
	for name, lineTo := range map[string]func(x, y float32){"Path": path.LineTo, "TextOnPath": text.LineTo} {
		c.FreeDirtyTextures()
		c.CheckDirtyAndClear()
		lineTo(3, 1)
		require.True(t, c.CheckDirtyAndClear(), name)
		lineTo(4, 1)
		require.False(t, c.CheckDirtyAndClear(), name+" asks once a frame")
		c.FreeDirtyTextures()
		lineTo(5, 1)
		assert.True(t, c.CheckDirtyAndClear(), name)
	}
}

// queueingCanvasOf is a canvas whose refreshes wait in the queue of the real one.
func queueingCanvasOf(content core.CanvasObject) *Canvas {
	c := &Canvas{}
	impl := &queueingCanvas{drawingCanvas{markingCanvas{sizedCanvas: sizedCanvas{Canvas: test.NewCanvas()}, c: c}}}
	impl.SetContent(content)
	c.Initialize(impl, func() {})
	c.SetContentTreeAndFocusMgr(content)
	c.SetPainter(&recordingPainter{})
	c.EnsureMinSize()
	return c
}

func BenchmarkPath_BuildOnCanvas(b *testing.B) {
	test.NewTempApp(b)
	for name, on := range map[string]bool{"on a canvas": true, "on none": false} {
		b.Run(name, func(b *testing.B) {
			p := canvas.NewPath(nil)
			if on {
				queueingCanvasOf(p)
			}
			for b.Loop() {
				p.Reset()
				for i := range 1000 {
					p.LineTo(float32(i), 1)
				}
			}
		})
	}
}

type queueingCanvas struct{ drawingCanvas }

func (q *queueingCanvas) Refresh(o core.CanvasObject) { q.c.Refresh(o) }

// A theme may return a pointer to a new colour at each call. A setter that drew
// for each would redraw a widget at every refresh.
func TestShapeSetters_ANewPointerToTheSameColor(t *testing.T) {
	test.NewTempApp(t)
	r := canvas.NewRectangle(&color.NRGBA{R: 1, A: 0xff})
	c := drawnCanvas(container.NewStack(r))
	c.EnsureMinSize()
	c.CheckDirtyAndClear()

	next := &color.NRGBA{R: 1, A: 0xff}
	r.SetFillColor(next)
	assert.False(t, c.IsDirty())
	assert.Same(t, next, r.FillColor(), "it is the one a later change shows in")
	r.SetFillColor(&color.NRGBA{R: 2, A: 0xff})
	assert.True(t, c.IsDirty())
}

// A colour of a type that holds a slice can't be compared with ==, which panics.
type sliceColor []uint8

func (c sliceColor) RGBA() (r, g, b, a uint32) { return uint32(c[0]) * 0x101, 0, 0, 0xffff }

func TestShapeSetters_TakeAColorThatCannotBeCompared(t *testing.T) {
	r := canvas.NewRectangle(sliceColor{1})
	assert.NotPanics(t, func() {
		r.SetFillColor(sliceColor{1})
		r.SetFillColor(red)
		r.SetFillColor(sliceColor{2})
	})
	assert.Equal(t, sliceColor{2}, r.FillColor())
	r.SetFillColor(nil)
	assert.Nil(t, r.FillColor())
}
