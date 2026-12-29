package bellui

import (
	"testing"

	"github.com/belluikit/bellui/v2/internal/tree"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
)

// newContainerWithoutLayout and newContainerWithLayout also size the container
// to its minimum.
func newContainerWithoutLayout(objects ...core.CanvasObject) *Container {
	ret := NewContainer(nil, objects...)
	ret.size = ret.MinSize()
	return ret
}

func newContainerWithLayout(layout core.Layout, objects ...core.CanvasObject) *Container {
	ret := NewContainer(layout, objects...)
	ret.size = layout.MinSize(objects)
	ret.arrangeNow()
	return ret
}

func TestContainer_Add(t *testing.T) {
	box := new(dummyObject)
	container := newContainerWithLayout(new(customLayout))
	assert.Empty(t, container.objects)
	assert.Equal(t, float32(10), container.MinSize().Width)
	assert.Equal(t, float32(0), container.MinSize().Height)

	container.Add(box)
	assert.Len(t, container.objects, 1)
	assert.Equal(t, float32(10), container.MinSize().Width)
	assert.Equal(t, float32(10), container.MinSize().Height)

	oldLength := len(container.objects)
	container.Add(nil)
	assert.Len(t, container.objects, oldLength)

	box2 := new(dummyObject)
	container.Add(box2)
	assert.Len(t, container.objects, 2)
	assert.Equal(t, float32(10), container.MinSize().Width)
	assert.Equal(t, float32(20), container.MinSize().Height)
	tree.CatchUpAll() // a dummyObject answers with what it was told last
	assert.Equal(t, float32(0), box2.Position().X)
	assert.Equal(t, float32(10), box2.Position().Y)
}

func TestContainer_CustomLayout(t *testing.T) {
	box := new(dummyObject)
	layout := new(customLayout)
	container := newContainerWithLayout(layout, box)

	size := layout.MinSize(container.objects)
	assert.Equal(t, size, container.MinSize())
	assert.Equal(t, size, container.Size())
	assert.Equal(t, size, box.Size())
}

func TestContainer_Hide(t *testing.T) {
	box := new(dummyObject)
	container := newContainerWithoutLayout(box)

	assert.True(t, container.Visible())
	assert.True(t, box.Visible())
	container.Hide()
	assert.False(t, container.Visible())
	assert.True(t, box.Visible())
}

func TestContainer_MinSize(t *testing.T) {
	box := new(dummyObject)
	minSize := box.MinSize()

	container := newContainerWithoutLayout(box)
	assert.Equal(t, minSize, container.MinSize())
}

func TestContainer_Move(t *testing.T) {
	box := new(dummyObject)
	container := newContainerWithoutLayout(box)

	size := geo.NewSize(100, 100)
	pos := geo.NewPos(0, 0)
	container.Resize(size)
	assert.Equal(t, pos, box.Position())

	pos = geo.NewPos(10, 10)
	container.Move(pos)
	assert.Equal(t, pos, container.Position())
	assert.Equal(t, geo.NewPos(0, 0), box.Position())

	box.Move(pos)
	assert.Equal(t, pos, box.Position())
}

func TestContainer_NilLayout(t *testing.T) {
	box := new(dummyObject)
	boxSize := box.size
	container := newContainerWithoutLayout(box)

	size := geo.NewSize(100, 100)
	container.Resize(size)
	assert.Equal(t, size, container.Size())
	assert.Equal(t, boxSize, box.Size())
}

func TestContainer_Remove(t *testing.T) {
	box1 := new(dummyObject)
	box2 := new(dummyObject)
	container := newContainerWithLayout(new(customLayout), box1, box2)
	assert.Len(t, container.objects, 2)
	assert.Equal(t, float32(10), container.MinSize().Width)
	assert.Equal(t, float32(20), container.MinSize().Height)

	container.Remove(box1)
	assert.Len(t, container.objects, 1)
	assert.Equal(t, float32(10), container.MinSize().Width)
	assert.Equal(t, float32(10), container.MinSize().Height)
	tree.CatchUpAll()
	assert.Equal(t, float32(0), box2.Position().X)
	assert.Equal(t, float32(0), box2.Position().Y)
}

func TestContainer_RemoveAll(t *testing.T) {
	box1 := new(dummyObject)
	box2 := new(dummyObject)
	container := newContainerWithLayout(new(customLayout), box1, box2)
	assert.Len(t, container.objects, 2)

	container.RemoveAll()
	assert.Empty(t, container.objects)
}

func TestContainer_Show(t *testing.T) {
	box := new(dummyObject)
	container := newContainerWithoutLayout(box)

	container.Hide()
	assert.True(t, box.Visible())
	assert.False(t, container.Visible())

	container.Show()
	assert.True(t, box.Visible())
	assert.True(t, container.Visible())
}

type customLayout struct{}

func (c *customLayout) Layout(objs []core.CanvasObject, size geo.Size) {
	y := float32(0)
	for _, child := range objs {
		child.Resize(size)
		child.Move(geo.NewPos(0, y))
		y += 10
	}
}

func (c *customLayout) MinSize(objs []core.CanvasObject) geo.Size {
	return geo.NewSize(10, float32(10*len(objs)))
}

func (c *customLayout) HeightForWidth(objs []core.CanvasObject, _ float32) float32 {
	return c.MinSize(objs).Height
}

type dummyObject struct {
	size   geo.Size
	pos    geo.Position
	hidden bool
}

func (d *dummyObject) Hide() {
	d.hidden = true
}

func (d *dummyObject) MinSize() geo.Size {
	return geo.NewSize(5, 5)
}

func (d *dummyObject) HeightForWidth(float32) float32 { return d.MinSize().Height }

func (d *dummyObject) Move(pos geo.Position) {
	d.pos = pos
}

func (d *dummyObject) Position() geo.Position {
	return d.pos
}

func (d *dummyObject) Refresh() {
}

func (d *dummyObject) Resize(size geo.Size) {
	d.size = size
}

func (d *dummyObject) Show() {
	d.hidden = false
}

func (d *dummyObject) Size() geo.Size {
	return d.size
}

func (d *dummyObject) Visible() bool {
	return !d.hidden
}

func TestContainer_ObjectsIsACopy(t *testing.T) {
	a, b := new(dummyObject), new(dummyObject)
	given := []core.CanvasObject{a}
	c := NewContainer(nil, given...)
	given[0] = b
	assert.Same(t, a, c.Objects()[0], "the slice given to NewContainer is not kept")

	c.Objects()[0] = b
	assert.Same(t, a, c.Objects()[0], "changing what Objects returned changes nothing")

	given = []core.CanvasObject{a, b}
	c.SetObjects(given...)
	given[1] = a
	assert.Same(t, b, c.Objects()[1], "the slice given to SetObjects is not kept")
}

func TestContainer_SetObjects(t *testing.T) {
	a, b := new(dummyObject), new(dummyObject)
	c := NewContainer(new(customLayout), a)
	c.Resize(geo.NewSize(50, 40))

	c.SetObjects(b)
	assert.Equal(t, []core.CanvasObject{b}, c.Objects())
	tree.CatchUpAll()
	assert.False(t, b.Size().IsZero(), "a new object is laid out before the next frame")

	c.SetObjects()
	assert.Empty(t, c.Objects())
}
