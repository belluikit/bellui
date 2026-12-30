package common

import (
	"image/color"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/build"
	"github.com/belluikit/bellui/v2/test"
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

type (
	rectangle = canvas.Rectangle
	circle    = canvas.Circle
	line      = canvas.Line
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
	}
)

// Every setter that has a getter of its name has a case above. Those every shape
// has are tested with the type they come from.
func TestShapeSetters_AreAllHere(t *testing.T) {
	found := 0
	for _, shape := range []core.CanvasObject{
		&canvas.Circle{}, &canvas.Line{}, &canvas.Rectangle{},
	} {
		typ := reflect.TypeOf(shape)
		for i := range typ.NumMethod() {
			name, isSetter := strings.CutPrefix(typ.Method(i).Name, "Set")
			if _, has := typ.MethodByName(name); !isSetter || !has || name == "MinSize" || name == "Transform" {
				continue
			}
			found++
			assert.Contains(t, shapeSetters, typ.Elem().Name()+"."+name)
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
