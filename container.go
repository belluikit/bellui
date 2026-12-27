package bellui

import (
	"github.com/belluikit/bellui/internal/tree"
	"sync"

	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/internal/dirhook"
	"github.com/belluikit/bellui/internal/layoutgen"
	"github.com/belluikit/bellui/internal/paintgen"
	"github.com/belluikit/bellui/internal/v2mode"
)

// Declare conformity to [core.CanvasObject]
var _ core.CanvasObject = (*Container)(nil)

// Container is a [core.CanvasObject] that contains a collection of child objects.
// The layout of the children is set by the specified Layout.
type Container struct {
	v2node   tree.Node
	v2mu     sync.RWMutex
	size     geo.Size     // The current size of the Container
	position geo.Position // The current position of the Container
	Hidden   bool         // Is this Container hidden

	Layout       core.Layout         // The Layout algorithm for arranging child [core.CanvasObject]s
	Objects      []core.CanvasObject // The set of [core.CanvasObject]s this container holds
	ClipToBounds bool                // When true, children are clipped to the container's bounds

	// ClipCornerRadius rounds the corners of the clip ClipToBounds sets up,
	// so children are cut to a rounded rectangle, as a Card cuts its content.
	// It has no effect without ClipToBounds, and 0 keeps square corners.
	//
	// Since: 1.3
	ClipCornerRadius float32
}

// Add appends the specified object to the items this container manages.
// It is safe to call from any goroutine.
//
// Since: 1.0
func (c *Container) Add(add core.CanvasObject) {
	RunOnMain(func() {
		if add == nil {
			return
		}
		c.Objects = append(c.Objects, add)
		if v2mode.Tree {
			tree.Added(c, add)
		}
		dirhook.Added(c, add) // add may now be in a direction scope (#749)
		c.layout()
		placed(c)
	})
}

// Hide sets this container, and all its children, to be not visible.
func (c *Container) Hide() {
	if c.Hidden {
		return
	}

	c.v2w()
	c.Hidden = true
	c.v2wu()
	layoutgen.Changed()
	repaint(c)
}

// MinSize calculates the minimum size of c.
// This is delegated to the [Container.Layout], if specified, otherwise it will be calculated.
func (c *Container) MinSize() geo.Size {
	if c.Layout != nil {
		return c.Layout.MinSize(c.Objects)
	}

	minSize := geo.NewSize(1, 1)
	for _, child := range c.Objects {
		minSize = minSize.Max(child.MinSize())
	}

	return minSize
}

// Move the container (and all its children) to a new position, relative to its parent.
func (c *Container) Move(pos geo.Position) {
	if c.position == pos {
		return // a relayout moves every child to where it was (#599)
	}
	c.v2w()
	c.position = pos
	c.v2wu()
	repaint(c)
}

// Position gets the current position of c relative to its parent.
func (c *Container) Position() geo.Position {
	c.v2r()
	v := c.position
	c.v2ru()
	return v
}

// Refresh causes this object to be redrawn in its current state
func (c *Container) Refresh() {
	c.v2node.Refreshed()
	if v2mode.Tree {
		tree.Mark(c)
	}
	dirhook.Refreshed(c) // c.Objects may have been assigned (#773)
	if dirhook.InUse() {
		// Outside a layout walk the layout and the children's refreshes run
		// in the direction c sits in, not the global one (#749).
		c.refreshTreeInDirection()
	} else {
		c.refreshTree()
	}

	// this is basically just canvas.Refresh(c) without the package loop
	o := CurrentApp().Driver().CanvasForObject(c)
	if o == nil {
		return
	}
	o.Refresh(c)
}

func (c *Container) refreshTree() {
	c.doLayout()
	for _, child := range c.Objects {
		child.Refresh()
	}
}

// Remove updates the contents of this container to no longer include the specified object.
// This method is not intended to be used inside a loop, to remove all the elements.
// It is much more efficient to call [Container.RemoveAll) instead.
func (c *Container) Remove(rem core.CanvasObject) {
	if len(c.Objects) == 0 {
		return
	}

	for i, o := range c.Objects {
		if o != rem {
			continue
		}
		copy(c.Objects[i:], c.Objects[i+1:])
		c.Objects[len(c.Objects)-1] = nil
		c.Objects = c.Objects[:len(c.Objects)-1]
		if v2mode.Tree {
			tree.Mark(c)
		}
		dirhook.Removed(c, rem) // rem may have left a direction scope (#749)
		c.layout()
		placed(c)
		return
	}
}

// RemoveAll updates the contents of this container to no longer include any objects.
//
// Since: 1.0
func (c *Container) RemoveAll() {
	if v2mode.Tree {
		defer tree.Mark(c)
	}
	removed := c.Objects
	c.Objects = nil
	if dirhook.InUse() {
		for _, o := range removed {
			dirhook.Removed(c, o) // o may have left a direction scope (#749)
		}
	}
	c.layout()
	placed(c)
}

// Resize sets a new size for c.
func (c *Container) Resize(size geo.Size) {
	if c.size == size {
		return
	}

	wider := c.size.Width != size.Width
	c.v2w()
	c.size = size
	c.v2wu()
	c.layout()
	if v2mode.Heights && wider && c.Layout != nil {
		if _, ok := c.Layout.(core.LayoutWidthAsker); !ok {
			c.v2node.NewWidth()
		}
	}
	placed(c)
}

// Show sets this container, and all its children, to be visible.
func (c *Container) Show() {
	if !c.Hidden {
		return
	}

	c.v2w()
	c.Hidden = false
	c.v2wu()
	// A container hidden from the start was never walked, so no canvas knows
	// it: the next min-size pass must walk everything to lay it out (#487),
	// and the next partial repaint everything to find where it shows (#599).
	layoutgen.Changed()
	paintgen.Changed()
	repaint(c)
}

// Size returns the current size c.
func (c *Container) Size() geo.Size {
	c.v2r()
	v := c.size
	c.v2ru()
	return v
}

// Visible returns true if the container is currently visible, false otherwise.
func (c *Container) Visible() bool {
	c.v2r()
	v := !c.Hidden
	c.v2ru()
	return v
}

// layout lays the objects out. Outside a layout walk (Add, Remove, a Resize
// by hand) it runs in the direction c sits in, so a container inside a
// DirectionScope mirrors as the walk would have it (#749).
func (c *Container) layout() {
	if c.Layout == nil {
		return
	}
	if dirhook.InUse() {
		c.layoutInDirection()
		return
	}
	c.Layout.Layout(c.Objects, c.size)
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
	if c.Layout == nil {
		return
	}
	c.Layout.Layout(c.Objects, c.size)
}

// repaint instructs the containing canvas to redraw, even if nothing changed.
// This method is a duplicate of what is in `canvas/canvas.go` to avoid a dependency loop or public API.
func repaint(obj *Container) {
	app := CurrentApp()
	if app == nil || app.Driver() == nil {
		return
	}

	c := app.Driver().CanvasForObject(obj)
	if c == nil && obj.Visible() {
		// Shown, and never placed: hidden since before its window's first
		// frame, so no canvas knows it. Every window gets a frame, or none
		// would run to lay it out (#973, player#278).
		for _, win := range app.Driver().AllWindows() {
			if paint, ok := win.Canvas().(interface{ SetDirty() }); ok {
				paint.SetDirty()
			}
		}
		return
	}
	if c != nil {
		// Showing or hiding changes the layout around obj: let the min-size
		// pass know, as a refresh would (#487).
		if m, ok := c.(interface{ MarkMinSizeDirty(core.CanvasObject) }); ok {
			m.MarkMinSizeDirty(obj)
		}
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
	if cv := app.Driver().CanvasForObject(c); cv != nil {
		if m, ok := cv.(interface{ MarkPlacementDirty(core.CanvasObject) }); ok {
			m.MarkPlacementDirty(c)
		}
	}
}

func (c *Container) v2r() {
	if v2mode.Own {
		v2mode.Check()
	}
	if v2mode.WidgetLocks {
		c.v2mu.RLock()
	}
}

func (c *Container) v2ru() {
	if v2mode.WidgetLocks {
		c.v2mu.RUnlock()
	}
}

func (c *Container) v2w() {
	if v2mode.Own {
		v2mode.Check()
	}
	if v2mode.WidgetLocks {
		c.v2mu.Lock()
	}
}

func (c *Container) v2wu() {
	if v2mode.WidgetLocks {
		c.v2mu.Unlock()
	}
}

// TreeNode is the object's place in the v2 prototype's tree.
func (c *Container) TreeNode() *tree.Node { return &c.v2node }
