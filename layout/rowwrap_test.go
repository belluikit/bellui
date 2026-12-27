package layout_test

import (
	"image/color"
	"testing"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/stretchr/testify/assert"
)

func TestRowWrapLayout_MinSize(t *testing.T) {
	p := theme.Padding()
	t.Run("should return min size of single object when container has only one", func(t *testing.T) {
		// given
		a := makeObject(10, 10)
		container := container.NewWithoutLayout(a)
		layout := layout.NewRowWrapLayout()

		// when/then
		got := layout.MinSize(container.Objects)

		// then
		want := a.MinSize()
		assert.Equal(t, want, got)
	})
	t.Run("should return size 0 when container is empty", func(t *testing.T) {
		// given
		container := container.NewWithoutLayout()
		layout := layout.NewRowWrapLayout()

		// when/then
		got := layout.MinSize(container.Objects)

		// then
		want := geo.NewSize(0, 0)
		assert.Equal(t, want, got)
	})
	t.Run("should estimate min size when layout not yet known", func(t *testing.T) {
		// given
		a := makeObject(10, 10)
		b := makeObject(20, 10)
		container := container.NewWithoutLayout(a, b)
		layout := layout.NewRowWrapLayout()

		// when/then
		got := layout.MinSize(container.Objects)

		// then
		want := geo.NewSize(20, 10+p+10)
		assert.Equal(t, want, got)
	})
	t.Run("should use custom padding when estimating min size", func(t *testing.T) {
		// given
		a := makeObject(10, 10)
		b := makeObject(20, 10)
		container := container.NewWithoutLayout(a, b)
		layout := layout.NewRowWrapLayoutWithCustomPadding(5, 7)

		// when/then
		got := layout.MinSize(container.Objects)

		// then
		want := geo.NewSize(20, 10+7+10)
		assert.Equal(t, want, got)
	})
	t.Run("should ignore invisible objects when estimating min size", func(t *testing.T) {
		// given
		a := makeObject(10, 10)
		b := makeObject(20, 10)
		b.Hide()
		container := container.NewWithoutLayout(a, b)
		layout := layout.NewRowWrapLayout()

		// when/then
		got := layout.MinSize(container.Objects)

		// then
		want := geo.NewSize(10, 10)
		assert.Equal(t, want, got)
	})

	t.Run("should return actual size of arranged objects after layout was calculated", func(t *testing.T) {
		// given
		a := makeObject(10, 10)
		b := makeObject(20, 10)
		c := makeObject(20, 10)
		container := container.New(layout.NewRowWrapLayout(), a, b, c)
		container.Resize(geo.NewSize(55, 50))

		// when/then
		got := container.MinSize()

		// then: the widest child, not the first row (#1346)
		p := theme.Padding()
		want := geo.NewSize(20, 10+p+10)
		assert.Equal(t, want, got)
	})
	t.Run("should let the parent get narrower after a wide layout", func(t *testing.T) {
		// given: three objects laid out in one row
		a := makeObject(10, 10)
		b := makeObject(20, 10)
		c := makeObject(30, 10)
		container := container.New(layout.NewRowWrapLayout(), a, b, c)
		container.Resize(geo.NewSize(200, 50))
		p := theme.Padding()
		assert.Equal(t, geo.NewSize(30, 10), container.MinSize())

		// when: the parent gives it only its min width
		container.Resize(geo.NewSize(30, 50))

		// then: one object a row, still no wider than the widest (#1346)
		assert.Equal(t, geo.NewSize(30, 10+p+10+p+10), container.MinSize())
	})
}

func TestRowWrapLayout_Layout(t *testing.T) {
	p := theme.Padding()
	t.Run("should arrange single object", func(t *testing.T) {
		// given
		a := makeObject(30, 10)
		containerSize := geo.NewSize(120, 30)
		container := &bellui.Container{
			Objects: []core.CanvasObject{a},
		}
		container.Resize(containerSize)

		// when
		layout.NewRowWrapLayout().Layout(container.Objects, containerSize)

		// then
		assert.Equal(t, geo.NewPos(0, 0), a.Position())
	})

	t.Run("should arrange objects in single row when they fit", func(t *testing.T) {
		// given
		a := makeObject(30, 10)
		b := makeObject(80, 10)
		containerSize := geo.NewSize(120, 30)
		container := &bellui.Container{
			Objects: []core.CanvasObject{a, b},
		}
		container.Resize(containerSize)

		// when
		layout.NewRowWrapLayout().Layout(container.Objects, containerSize)

		// then
		assert.Equal(t, geo.NewPos(0, 0), a.Position())
		assert.Equal(t, geo.NewPos(30+p, 0), b.Position())
	})
	t.Run("should wrap overflowing object into new row with multiple objects in a row", func(t *testing.T) {
		// given
		a := makeObject(30, 10)
		b := makeObject(80, 10)
		c := makeObject(50, 10)
		containerSize := geo.NewSize(125, 125)
		container := &bellui.Container{
			Objects: []core.CanvasObject{a, b, c},
		}
		container.Resize(containerSize)

		// when
		layout.NewRowWrapLayout().Layout(container.Objects, containerSize)

		// then
		assert.Equal(t, geo.NewPos(0, 0), a.Position())
		assert.Equal(t, geo.NewPos(30+p, 0), b.Position())
		assert.Equal(t, geo.NewPos(0, 10+p), c.Position())
	})
	t.Run("should wrap overflowing object into new row with one object on a row", func(t *testing.T) {
		// given
		a := makeObject(80, 10)
		b := makeObject(30, 10)
		containerSize := geo.NewSize(40, 30)
		container := &bellui.Container{
			Objects: []core.CanvasObject{a, b},
		}
		container.Resize(containerSize)

		// when
		layout.NewRowWrapLayout().Layout(container.Objects, containerSize)

		// then
		assert.Equal(t, geo.NewPos(0, 0), a.Position())
		assert.Equal(t, geo.NewPos(0, 10+p), b.Position())
	})
	t.Run("should do nothing when container is empty", func(t *testing.T) {
		containerSize := geo.NewSize(125, 125)
		container := &bellui.Container{}
		container.Resize(containerSize)

		// when
		layout.NewRowWrapLayout().Layout(container.Objects, containerSize)
	})
	t.Run("should ignore hidden objects", func(t *testing.T) {
		// given
		a := makeObject(30, 10)
		b := makeObject(80, 10)
		b.Hide()
		c := makeObject(50, 10)

		containerSize := geo.NewSize(125, 125)
		container := &bellui.Container{
			Objects: []core.CanvasObject{a, b, c},
		}
		container.Resize(containerSize)

		// when
		layout.NewRowWrapLayout().Layout(container.Objects, containerSize)

		// then
		assert.Equal(t, geo.NewPos(0, 0), a.Position())
		assert.Equal(t, geo.NewPos(30+p, 0), c.Position())
	})

	t.Run("should arrange objects with custom padding", func(t *testing.T) {
		// given
		a := makeObject(30, 10)
		b := makeObject(80, 10)
		c := makeObject(50, 10)
		containerSize := geo.NewSize(125, 125)
		container := &bellui.Container{
			Objects: []core.CanvasObject{a, b, c},
		}
		container.Resize(containerSize)

		// when
		layout.NewRowWrapLayoutWithCustomPadding(5, 7).Layout(container.Objects, containerSize)

		// then
		assert.Equal(t, geo.NewPos(0, 0), a.Position())
		assert.Equal(t, geo.NewPos(30+5, 0), b.Position())
		assert.Equal(t, geo.NewPos(0, 10+7), c.Position())
	})
}

func makeObject(w, h float32) core.CanvasObject {
	a := canvas.NewRectangle(color.Opaque)
	a.SetMinSize(geo.NewSize(w, h))
	return a
}
