package container_test

import (
	"image/color"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/test"
)

func block(c color.Color, w, h float32) *canvas.Rectangle {
	r := canvas.NewRectangle(c)
	r.SetMinSize(geo.NewSize(w, h))
	return r
}

// countingLayout counts how often it lays out. The slice makes two of it
// impossible to compare.
type countingLayout struct {
	inner core.Layout
	runs  *int
	_     []int
}

func (l countingLayout) MinSize(o []core.CanvasObject) geo.Size { return l.inner.MinSize(o) }

func (l countingLayout) HeightForWidth(o []core.CanvasObject, w float32) float32 {
	return l.inner.HeightForWidth(o, w)
}

func (l countingLayout) Layout(o []core.CanvasObject, s geo.Size) {
	*l.runs++
	l.inner.Layout(o, s)
}

// Each setter, called on a container that is drawn already, has to look like a
// container that had the value from the start, with no Refresh call.
func TestContainer_Setters(t *testing.T) {
	test.NewTempApp(t)
	for name, set := range map[string]func(*bellui.Container){
		"SetLayout":        func(c *bellui.Container) { c.SetLayout(layout.NewVBoxLayout()) },
		"SetClipToBounds":  func(c *bellui.Container) { c.SetClipToBounds(true) },
		"unset the clip":   func(c *bellui.Container) { c.SetClipToBounds(true); c.SetClipToBounds(false) },
		"SetLayout to nil": func(c *bellui.Container) { c.SetLayout(nil) },
	} {
		t.Run(name, func(t *testing.T) {
			show := func(set func(*bellui.Container)) (*bellui.Container, core.Canvas) {
				out := canvas.NewRectangle(color.NRGBA{G: 0xff, A: 0xff})
				inner := container.NewHBox(block(color.Black, 20, 20), block(color.White, 20, 30))
				fixed := container.NewWithoutLayout(out)
				out.Resize(geo.NewSize(60, 60))
				inner.Add(fixed)
				if set != nil {
					set(inner)
				}
				below := block(color.NRGBA{R: 0xff, A: 0xff}, 10, 10)
				below.Resize(geo.NewSize(10, 10))
				below.Move(geo.NewPos(0, 100))
				inner.Resize(geo.NewSize(90, 90)) // so that nothing around it has to make room
				win := test.NewTempWindow(t, container.NewWithoutLayout(inner, below))
				win.Resize(geo.NewSize(200, 200))
				test.Frame(win.Canvas())
				return inner, win.Canvas()
			}
			if name == "SetLayout to nil" {
				c, cv := show(nil)
				at := c.Objects()[1].Position()
				set(c)
				test.Frame(cv)
				assert.Nil(t, c.Layout())
				assert.Equal(t, at, c.Objects()[1].Position(), "the objects stay where they are")
				return
			}
			_, plain := show(nil)
			_, fresh := show(set)
			c, cv := show(nil)
			before := cv.Capture()
			set(c)
			test.Frame(cv)
			assert.True(t, reflect.DeepEqual(fresh.Capture(), cv.Capture()), "the change is not shown")
			if name == "unset the clip" {
				assert.True(t, reflect.DeepEqual(plain.Capture(), cv.Capture()))
			} else {
				assert.False(t, reflect.DeepEqual(before, cv.Capture()), "the case proves nothing: nothing changed")
			}
		})
	}
}

func TestContainer_SetLayout(t *testing.T) {
	test.NewTempApp(t)
	c := container.NewStack(block(color.Black, 20, 20), block(color.White, 20, 30))
	win := test.NewTempWindow(t, c)
	test.Frame(win.Canvas())

	c.SetLayout(layout.NewVBoxLayout())
	assert.Greater(t, c.Objects()[1].Position().Y, float32(0), "a question right after gets the new answer")

	runs := 0
	l := &countingLayout{inner: layout.NewVBoxLayout(), runs: &runs}
	c.SetLayout(l)
	test.Frame(win.Canvas())
	assert.NotZero(t, runs)
	runs = 0
	c.SetLayout(l)
	test.Frame(win.Canvas())
	assert.Zero(t, runs, "the same layout again lays out")

	v := countingLayout{inner: layout.NewVBoxLayout(), runs: &runs}
	assert.NotPanics(t, func() {
		c.SetLayout(v)
		c.SetLayout(v)
	}, "layouts that can't be compared")
}

func TestContainer_AccessorsBeforeAWindow(t *testing.T) {
	c := &bellui.Container{}
	assert.Nil(t, c.Layout())
	assert.False(t, c.ClipToBounds())
	assert.True(t, c.Visible())

	runs := 0
	l := &countingLayout{inner: layout.NewHBoxLayout(), runs: &runs}
	c.SetLayout(l)
	c.SetClipToBounds(true)
	c.SetClipCornerRadius(4)
	assert.Same(t, l, c.Layout())
	assert.True(t, c.ClipToBounds())
	assert.Equal(t, float32(4), c.ClipCornerRadius())
}
