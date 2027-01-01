package memcanvas

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/kids"
	inttheme "github.com/belluikit/bellui/v2/internal/theme"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/internal/uidir"
	"github.com/belluikit/bellui/v2/theme"
)

// EnsureMinSize brings everything on the canvas up to date, as a frame does before
// it is painted. What holds an object whose smallest size changed is laid out again,
// and the canvas grows to fit its content, unless it has a FixedSize. It reports
// whether the content's or an overlay's own smallest size changed.
//
// It gives the sizes that common.Canvas.EnsureMinSize does for a window. That one
// remembers what to skip; this one measures all that is visible (#2260).
func (c *Canvas) EnsureMinSize() bool {
	tree.Settle()
	content := c.Content()
	if content == nil {
		c.minSizes = nil
		return false
	}
	changed := c.layOutChanged()
	tree.Settle()
	if !changed || c.FixedSize {
		return changed
	}
	least := content.MinSize()
	if c.Padded() {
		least = least.Add(geo.NewSquareSize(theme.Padding() * 2))
	}
	if size := c.Size(); size.Width < least.Width || size.Height < least.Height {
		c.doResize(size.Max(least))
	}
	return changed
}

// layOutChanged lays out what holds an object whose smallest size changed since the
// last time, and reports whether a root's did.
func (c *Canvas) layOutChanged() (rootChanged bool) {
	was := c.minSizes
	c.minSizes = make(map[core.CanvasObject]geo.Size, len(was))
	stale := map[core.CanvasObject]bool{} // those that hold an object that changed

	tree.Begin()
	defer tree.End()
	defer uidir.Restore(uidir.Mark())
	uidir.Push(driver.RootDirection(c.Direction()))

	enter := func(o core.CanvasObject, _, _ geo.Position, _ geo.Size) bool {
		if th, ok := o.(themed); ok {
			inttheme.PushRenderingTheme(th.ContentTheme())
		}
		driver.PushDirectionScope(o)
		return false
	}
	leave := func(o core.CanvasObject, _ geo.Position, parent core.CanvasObject) {
		if stale[o] {
			layOut(o)
		}
		least := o.MinSize()
		c.minSizes[o] = least
		if old, ok := was[o]; !ok || old != least {
			tree.Remeasured(o)
			if parent != nil {
				stale[parent] = true
			} else {
				rootChanged = true
				c.fitRoot(o, least)
			}
		}
		if _, ok := o.(themed); ok {
			inttheme.PopRenderingTheme()
		}
		driver.PopDirectionScope(o)
	}
	for _, root := range c.ObjectTrees() {
		driver.WalkVisibleObjectTree(root, enter, leave)
	}
	return rootChanged
}

// fitRoot gives the content or an overlay the size it needs at least. One as large
// as the canvas is only laid out again: it grows with the canvas.
func (c *Canvas) fitRoot(o core.CanvasObject, least geo.Size) {
	size := o.Size()
	if want := least.Max(size); want != size && size != c.Size() {
		o.Resize(want)
		return
	}
	layOut(o)
}

// themed is a container.ThemeOverride. That package can't be imported: its tests
// import this one.
type themed interface{ ContentTheme() bellui.Theme }

func layOut(o core.CanvasObject) {
	switch o := o.(type) {
	case *bellui.Container:
		if o.Layout() != nil {
			o.Layout().Layout(kids.Of(o), o.Size())
		}
	case core.Widget:
		cache.Renderer(o).Layout(o.Size())
		tree.Mark(o) // the layout may have changed its children
	}
}
