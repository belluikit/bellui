package bellui

import (
	"slices"

	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/dirhook"
	"github.com/belluikit/bellui/v2/internal/kids"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/paintgen"
	"github.com/belluikit/bellui/v2/internal/same"
	"github.com/belluikit/bellui/v2/internal/tree"
)

// Declare conformity to [core.CanvasObject]
var _ core.CanvasObject = (*Container)(nil)

// Container is a [core.CanvasObject] that contains a collection of child objects.
// The layout of the children is set by the specified Layout.
type Container struct {
	node     tree.Node
	size     geo.Size     // The current size of the Container
	position geo.Position // The current position of the Container
	hidden   bool

	objects []core.CanvasObject // changed only by setObjects
	layout  core.Layout         // arranges objects; nil leaves them where they are

	clip       bool    // see SetClipToBounds
	clipRadius float32 // see SetClipCornerRadius
}

func init() {
	tree.RegisterRedraw(func(o core.CanvasObject, what tree.Change) bool {
		c, ok := o.(*Container)
		if ok {
			c.redrawNow(what)
		}
		return ok
	})
	kids.Install(
		func(c core.CanvasObject) []core.CanvasObject { return c.(*Container).objects },
		func(c core.CanvasObject, objs []core.CanvasObject) { c.(*Container).setObjects(objs) },
		func(c core.CanvasObject, l core.Layout) { c.(*Container).layout = l },
	)
}

// NewContainer returns a container holding objects, arranged by layout. With
// a nil layout they stay where they are put.
//
// Since: 2.0
func NewContainer(layout core.Layout, objects ...core.CanvasObject) *Container {
	own.Check()
	c := &Container{layout: layout}
	c.setObjects(nonNil(objects))
	return c
}

// Objects returns the objects c holds, in drawing order. It is a copy:
// changing it does not change c. Use [Container.Add], [Container.Remove] or
// [Container.SetObjects] for that.
//
// Since: 2.0
func (c *Container) Objects() []core.CanvasObject {
	own.Check()
	return slices.Clone(c.objects)
}

// SetObjects replaces the objects c holds, lays them out and repaints c.
//
// Since: 2.0
func (c *Container) SetObjects(objects ...core.CanvasObject) {
	own.Check()
	c.setObjects(nonNil(objects))
	c.arrange()
	repaint(c)
}

// Layout returns what arranges the objects c holds, or nil when they stay where
// they were put.
//
// Since: 2.0
func (c *Container) Layout() core.Layout {
	own.Check()
	return c.layout
}

// SetLayout changes what arranges the objects c holds, and lays them out. With
// nil they stay where they are.
//
// Setting the layout c has already does nothing. After a change inside that
// layout, call [Container.Refresh].
//
// Since: 2.0
func (c *Container) SetLayout(layout core.Layout) {
	own.Check()
	if sameLayout(c.layout, layout) {
		return
	}
	c.layout = layout
	c.arrange()
	repaint(c)
}

// sameLayout reports whether a and b are the same layout. Two of a type that
// can't be compared never are.
func sameLayout(a, b core.Layout) bool {
	return same.Value(a, b)
}

// ClipToBounds reports whether what c holds is cut off at its edges.
//
// Since: 2.0
func (c *Container) ClipToBounds() bool {
	own.Check()
	return c.clip
}

// SetClipToBounds sets whether what c holds is cut off at its edges. It is not
// by default.
//
// Since: 2.0
func (c *Container) SetClipToBounds(clip bool) {
	own.Check()
	if c.clip == clip {
		return
	}
	c.clip = clip
	c.clipChanged()
}

// ClipCornerRadius returns the radius [Container.SetClipCornerRadius] set.
//
// Since: 2.0
func (c *Container) ClipCornerRadius() float32 {
	own.Check()
	return c.clipRadius
}

// SetClipCornerRadius rounds the corners of the clip [Container.SetClipToBounds]
// sets up, so what c holds is cut to a rounded rectangle, as a Card cuts its
// content. It has no effect without that clip, and 0 keeps square corners.
//
// Since: 2.0
func (c *Container) SetClipCornerRadius(radius float32) {
	own.Check()
	if c.clipRadius == radius {
		return
	}
	c.clipRadius = radius
	if c.clip {
		c.clipChanged()
	}
}

// clipChanged repaints c after its clip changed, which moves and resizes nothing.
func (c *Container) clipChanged() {
	// With no canvas there is nothing to repaint: c is drawn with its clip once
	// it is on one.
	if cv := tree.Canvas(c); cv != nil {
		cv.Refresh(c)
	}
}

// arrange lays c out before the next frame, however often its objects change
// until then, or now in an update.
func (c *Container) arrange() {
	if !tree.Later(c, tree.Arrange) {
		c.redrawNow(tree.Arrange)
	}
}

// redrawNow brings c up to date.
func (c *Container) redrawNow(what tree.Change) {
	c.node.Current()
	tree.Begin()
	defer tree.End()
	if what == tree.Layout {
		c.refreshNow()
		return
	}
	c.arrangeNow()
	placed(c)
	measureAgain(c) // what holds c makes room for the objects it has now (#2260)
}

// setObjects is the one place the list of children changes.
// nonNil returns a copy of objs without what is nil. SetObjects(nil) hands over one nil
// object, and is meant as none (#2164).
func nonNil(objs []core.CanvasObject) []core.CanvasObject {
	return slices.DeleteFunc(slices.Clone(objs), func(o core.CanvasObject) bool { return o == nil })
}

func (c *Container) setObjects(objs []core.CanvasObject) {
	c.objects = objs
	tree.Mark(c)
}

// TreeNode is c's place in the object tree, for Bellui's own use.
func (c *Container) TreeNode() *tree.Node { return &c.node }

// Add appends the specified object to the items this container manages.
//
// Since: 1.0
func (c *Container) Add(add core.CanvasObject) {
	own.Check()
	if add == nil {
		return
	}
	c.setObjects(append(c.objects, add))
	c.arrange()
}

// Hide sets this container, and all its children, to be not visible.
func (c *Container) Hide() {
	own.Check()
	if c.hidden {
		return
	}

	c.hidden = true
	c.node.Remeasure()
	repaint(c)
}

// MinSize calculates the minimum size of c.
// This is delegated to the [Container.Layout], if it has one, otherwise it will be calculated.
func (c *Container) MinSize() geo.Size {
	own.Check()
	if c.layout != nil {
		return c.layout.MinSize(c.objects)
	}

	minSize := geo.NewSize(1, 1)
	for _, child := range c.objects {
		minSize = minSize.Max(child.MinSize())
	}

	return minSize
}

// HeightForWidth is the height c needs at width, as its [Container.Layout]
// answers it, or the tallest of its children when it has none. Children
// without a layout keep the size they were given, so width does not matter to
// them.
//
// Since: 2.0
func (c *Container) HeightForWidth(width float32) float32 {
	own.Check()
	q, height, kept := tree.Ask(c, width)
	switch {
	case kept:
		return height
	case c.layout != nil:
		height = c.layout.HeightForWidth(c.objects, width)
	default:
		height = c.MinSize().Height
	}
	return q.Answer(height, true)
}

// Move the container (and all its children) to a new position, relative to its parent.
func (c *Container) Move(pos geo.Position) {
	own.Check()
	c.node.Place()
	if c.position == pos {
		return // a relayout moves every child to where it was (#599)
	}
	c.position = pos
	repaint(c)
}

// Position gets the current position of c relative to its parent.
func (c *Container) Position() geo.Position {
	own.Check()
	c.node.Place()
	return c.position
}

// Refresh lays c out and redraws all it holds in its current state, before the
// next frame.
func (c *Container) Refresh() {
	own.Check()
	if !tree.Later(c, tree.Layout) {
		c.redrawNow(tree.Layout)
	}
}

func (c *Container) refreshNow() {
	defer c.node.DoneRefreshing(c.node.Refreshing())
	if dirhook.InUse() {
		// Outside a layout walk the layout and the children's refreshes run
		// in the direction c sits in, not the global one (#749).
		c.refreshTreeInDirection()
	} else {
		c.refreshTree()
	}

	// this is basically just canvas.Refresh(c) without the package loop
	o := tree.Canvas(c)
	if o == nil {
		tree.Refreshed(c)
		return
	}
	o.Refresh(c)
}

func (c *Container) refreshTree() {
	c.doLayout()
	for _, child := range c.objects {
		child.Refresh()
	}
}

// Remove updates the contents of this container to no longer include the specified object.
// This method is not intended to be used inside a loop, to remove all the elements.
// It is much more efficient to call [Container.RemoveAll) instead.
func (c *Container) Remove(rem core.CanvasObject) {
	own.Check()
	if len(c.objects) == 0 {
		return
	}

	for i, o := range c.objects {
		if o != rem {
			continue
		}
		copy(c.objects[i:], c.objects[i+1:])
		c.objects[len(c.objects)-1] = nil
		c.setObjects(c.objects[:len(c.objects)-1])
		c.arrange()
		return
	}
}

// RemoveAll updates the contents of this container to no longer include any objects.
//
// Since: 1.0
func (c *Container) RemoveAll() {
	own.Check()
	c.setObjects(nil)
	c.arrange()
}

// Resize sets a new size for c.
func (c *Container) Resize(size geo.Size) {
	own.Check()
	c.node.Place()
	if c.size == size {
		return
	}

	widened := c.size.Width != size.Width
	c.size = size
	tree.Begin()
	defer tree.End()
	c.node.Arranged()
	if widened {
		c.node.Widening()
	}
	c.arrangeNow()
	if widened {
		c.node.WidenedLayout(c.layout, c.objects)
	}
	placed(c)
}

// Show sets this container, and all its children, to be visible.
func (c *Container) Show() {
	own.Check()
	if !c.hidden {
		return
	}

	c.hidden = false
	// A container hidden from the start was never walked, so no canvas knows
	// it: the next min-size pass must walk everything to lay it out (#487),
	// and the next partial repaint everything to find where it shows (#599).
	c.node.Remeasure()
	paintgen.Changed()
	repaint(c)
}

// Size returns the current size c.
func (c *Container) Size() geo.Size {
	own.Check()
	c.node.Place()
	return c.size
}

// Visible returns true if the container is currently visible, false otherwise.
func (c *Container) Visible() bool {
	own.Check()
	c.node.Place()
	return !c.hidden
}

// arrangeNow lays the objects out. Outside a layout walk (Add, Remove, a Resize
// by hand) it runs in the direction c sits in, so a container inside a
// DirectionScope mirrors as the walk would have it (#749).
func (c *Container) arrangeNow() {
	if c.layout == nil {
		return
	}
	if dirhook.InUse() {
		c.layoutInDirection()
		return
	}
	c.layout.Layout(c.objects, c.size)
}

// refreshTreeInDirection is refreshTree in the direction c sits in. It takes
// no closure, so a Refresh allocates nothing for it (#772).
func (c *Container) refreshTreeInDirection() {
	defer dirhook.Exit(dirhook.Enter(c))
	c.refreshTree()
}

// layoutInDirection is doLayout in the direction c sits in, without a
// closure (#772).
func (c *Container) layoutInDirection() {
	defer dirhook.Exit(dirhook.Enter(c))
	c.doLayout()
}

func (c *Container) doLayout() {
	if c.layout == nil {
		return
	}
	c.layout.Layout(c.objects, c.size)
}

// repaint instructs the containing canvas to redraw, even if nothing changed.
// This method is a duplicate of what is in `canvas/canvas.go` to avoid a dependency loop or public API.
func repaint(obj *Container) {
	app := CurrentApp()
	if app == nil || app.Driver() == nil {
		return
	}

	c := tree.Canvas(obj)
	if c != nil {
		// Showing or hiding changes the layout around obj: let the min-size
		// pass know, as a refresh would (#487).
		measureAgain(obj)
		if m, ok := c.(interface{ MarkPlacementDirty(core.CanvasObject) }); ok {
			m.MarkPlacementDirty(obj)
		}
		if paint, ok := c.(interface{ SetDirty() }); ok {
			paint.SetDirty()
		}
	}
}

// placed tells the canvas showing c that c was resized or its objects
// changed, which a partial repaint learns of from this alone (#599).
func placed(c *Container) {
	app := CurrentApp()
	if app == nil || app.Driver() == nil {
		return
	}
	if cv := tree.Canvas(c); cv != nil {
		if m, ok := cv.(interface{ MarkPlacementDirty(core.CanvasObject) }); ok {
			m.MarkPlacementDirty(c)
		}
	}
}

// WidthForHeight is the width c would like at height, as its [Container.Layout]
// answers it, or 0 when that has no answer: see [core.WidthForHeighter].
//
// Since: 2.0
func (c *Container) WidthForHeight(height float32) float32 {
	own.Check()
	if l, ok := c.layout.(core.WidthForHeightLayout); ok {
		return l.WidthForHeight(c.objects, height)
	}
	return 0
}

// measureAgain makes the next min-size pass ask obj for its smallest size, and lay
// out what holds it if that is another.
func measureAgain(obj *Container) {
	if m, ok := tree.Canvas(obj).(interface{ MarkMinSizeDirty(core.CanvasObject) }); ok {
		m.MarkMinSizeDirty(obj)
	}
}
