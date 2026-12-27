package common

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/internal/build"
	"github.com/belluikit/bellui/v2/layout"
)

// The partial-repaint region is found by walking from the nodes whose objects
// reported a change since the last region, not from the roots: moving,
// resizing or hiding an object reports it (MarkPlacementDirty), and so does a
// refresh (FreeDirtyTextures). Before #599 every region walked every visible
// node, which on a phone cost as much as a millisecond per frame in a scroll
// of cards where one small object changed.
//
// What no node can report makes the next region walk everything, as all of
// them did before: showing a hidden object, which has no node (paintgen), a
// tree replaced (placeAll), and an object that cannot report at all, such as
// an app's own CanvasObject type, at a tree's root (foreignRoot). Such an
// object deeper in a tree has its parent walked by every region instead
// (foreignParents), so an app sees no change in what repaints.
//
// Setting an object's Hidden field reports nothing either, only the refresh
// that follows it (#619). Shown that way, a hidden object has no node to
// refresh, so the walks record the node each hidden object was skipped under
// (hiddenUnder) and its refresh walks that one. Hidden that way, the refresh
// may reach only objects below it, so a region walks from above the highest
// hidden ancestor of what it walks from.

// regionWalk says which trees a PartialDirtyRegion walk is in.
type regionWalk uint8

const (
	regionNone    regionWalk = iota // not in a region walk
	regionContent                   // the content, window head and menu trees
	regionOverlay                   // the overlay trees, which it walks whole
)

// placement says whether an object reports its moves to its canvas.
type placement uint8

const (
	placementUnknown placement = iota
	placementReported
	placementForeign
)

// reportsPlacement reports whether obj tells its canvas when it is moved,
// resized or hidden: Bellui's containers, canvas objects and widgets do; a
// type that implements CanvasObject itself may not. A type missing here is
// walked as if it did not, which costs time, never pixels.
func reportsPlacement(obj core.CanvasObject) bool {
	switch obj.(type) {
	case *layout.Spacer:
		// Reports nothing, and draws nothing: where it is changes no pixel.
		return true
	case *bellui.Container,
		*canvas.Arc, *canvas.BackdropBlur, *canvas.BoxShadow, *canvas.Circle,
		//lint:ignore SA1019 deprecated, but the GL painter draws it and the others must handle it (#1625)
		*canvas.GLView, *canvas.Image, *canvas.Line, *canvas.LinearGradient,
		*canvas.Path, *canvas.Polygon, *canvas.RadialGradient, *canvas.Raster,
		*canvas.Rectangle, *canvas.Ripple, *canvas.Scene3D, *canvas.StyledText,
		*canvas.Text, *canvas.TextOnPath:
		return true
	}
	// A widget built on widget.BaseWidget, or the internal one, reports
	// through it.
	_, ok := obj.(interface{ ExtendBaseWidget(core.Widget) })
	return ok
}

// MarkPlacementDirty records that obj may have moved, been resized or been
// hidden, so the next partial-repaint region walks from its node. An object
// with no node is not drawn, or is under one a walk reaches anyway: a new
// object is added through a container or widget that reports, and a shown one
// through paintgen. Safe from any goroutine.
func (c *Canvas) MarkPlacementDirty(obj core.CanvasObject) {
	if !build.PartialRepaint {
		return
	}
	if node, ok := c.nodeMap.Load(obj); ok {
		c.queuePlaced(node)
	}
}

// queuePlaced queues node for the next region walk, once.
func (c *Canvas) queuePlaced(node *RenderCacheNode) {
	c.placed.add(node, &node.placeQueued)
}

// takePlaced returns the nodes queued since it was last called, and clears
// their queued marks.
func (c *Canvas) takePlaced() []*RenderCacheNode {
	taken := c.placed.take()
	for _, n := range taken {
		n.placeQueued.Store(false)
	}
	return taken
}

// regionRootsFor returns the nodes a region walk must start from, for the
// queued nodes placed and the parents of objects that do not report: each
// still in the tree, visible and drawn, and none below another. all is true
// when only a walk of everything will do.
func (c *Canvas) regionRootsFor(placed []*RenderCacheNode) (roots []*RenderCacheNode, all bool) {
	c.regionPass++
	pass := c.regionPass
	roots = c.regionRoots[:0]
	add := func(n *RenderCacheNode) bool {
		if cur, ok := c.nodeMap.Load(n.obj); !ok || cur != n {
			return true // left the tree, which cleared where it was drawn
		}
		// A hidden object's parent walks without it, clearing where it was.
		// So does a hidden ancestor's, hidden by its Hidden field, which
		// reports nothing, and found when something below it is refreshed
		// (#619).
		var hidden *RenderCacheNode
		for a := n; a != nil; a = a.parent {
			if !a.obj.Visible() {
				hidden = a
			}
		}
		if hidden != nil {
			if hidden.parent == nil {
				// An overlay is walked whole; a hidden content root, never
				// expected, falls back to walking everything.
				return !c.isContentRoot(hidden)
			}
			n = hidden.parent
		}
		if n.regionPass != pass {
			n.regionPass = pass
			roots = append(roots, n)
		}
		return true
	}
	for i, n := range placed {
		if !add(n) {
			all = true
		}
		placed[i] = nil
	}
	for n := range c.foreignParents {
		if cur, ok := c.nodeMap.Load(n.obj); !ok || cur != n || !c.isContentRoot(rootOf(n)) {
			delete(c.foreignParents, n)
			n.inForeign = false
			continue
		}
		if !add(n) {
			all = true
		}
	}

	// Keep the roots no other root is above, and that are drawn.
	kept := roots[:0]
	for _, n := range roots {
		if c.drawnAlone(n, pass) {
			kept = append(kept, n)
		}
	}
	c.regionRoots = kept
	return kept, all
}

// drawnAlone reports whether n is drawn, under no culled or hidden ancestor,
// and no ancestor of it was chosen as a root in pass: a walk from that
// ancestor covers n. A node of an overlay, which the region walks whole, or
// of a tree the canvas no longer shows, is not: a walk from it would take it
// for content.
func (c *Canvas) drawnAlone(n *RenderCacheNode, pass uint64) bool {
	top := n
	for p := n.parent; p != nil; p = p.parent {
		if p.regionPass == pass || p.childrenCulled || !p.obj.Visible() {
			return false
		}
		top = p
	}
	return c.isContentRoot(top)
}

// isContentRoot reports whether n is the root of the content, window head or
// menu tree the canvas shows: the trees a region walks from reported nodes.
func (c *Canvas) isContentRoot(n *RenderCacheNode) bool {
	return n == c.contentTree.root ||
		(c.mWindowHeadTree != nil && n == c.mWindowHeadTree.root) ||
		(c.menuTree != nil && n == c.menuTree.root)
}

// rootOf returns the root of n's tree.
func rootOf(n *RenderCacheNode) *RenderCacheNode {
	for n.parent != nil {
		n = n.parent
	}
	return n
}

// noteRefreshed records for the next region that obj was refreshed, and
// returns its node. An object with no node is not drawn, is new to the tree,
// and the walk that adds its node reports it (addChild), or was shown by its
// Hidden field (noteShown).
func (c *Canvas) noteRefreshed(obj core.CanvasObject) (*RenderCacheNode, bool) {
	node, ok := c.nodeMap.Load(obj)
	if build.PartialRepaint {
		if ok {
			c.notePaintRefresh(node)
		} else {
			c.noteShown(obj)
		}
	}
	return node, ok
}

// hiddenAt is where a walk last skipped a hidden object: under parent, in the
// full walk numbered walkGen.
type hiddenAt struct {
	parent  *RenderCacheNode
	walkGen uint64
}

// noteHidden records that a walk skipped obj, hidden, under parent. A hidden
// object has no node, so when it is shown by setting its Hidden field and
// refreshed, rather than by Show (counted by paintgen), only this says where
// (noteShown). Only the top of a hidden subtree is recorded: a walk skips
// what is below it. The full walk keeps the entries it records again and
// drops the rest (WalkTrees).
func (c *Canvas) noteHidden(parent *RenderCacheNode, obj core.CanvasObject) {
	if parent == nil {
		return
	}
	if at, ok := c.hiddenUnder.Load(obj); ok && at.parent == parent && at.walkGen == c.walkGen {
		return // storing over a key allocates (mapNode)
	}
	c.hiddenUnder.Store(obj, hiddenAt{parent, c.walkGen})
}

// noteShown queues for the next region walk the node a hidden object was
// skipped under, if obj is one and is now visible: it was shown by its Hidden
// field, and refreshed. Safe from any goroutine.
func (c *Canvas) noteShown(obj core.CanvasObject) {
	if !build.PartialRepaint {
		return
	}
	at, ok := c.hiddenUnder.Load(obj)
	if !ok || !obj.Visible() {
		return
	}
	c.hiddenUnder.Delete(obj)
	c.queuePlaced(at.parent) // regionRootsFor drops it if it left the tree
}

// notePlacement records for a region walk what node's object reports, and
// marks its parent if it does not report.
func (c *Canvas) notePlacement(node *RenderCacheNode) {
	node.foreignChild = false
	if node.placement == placementUnknown {
		node.placement = placementReported
		if !reportsPlacement(node.obj) {
			node.placement = placementForeign
		}
	}
	if node.placement != placementForeign {
		return
	}
	if node.parent == nil {
		c.foreignRoot = true
	} else {
		node.parent.foreignChild = true
	}
}

// noteHiddenChild marks parent when a region walk skips a hidden child of it
// that does not report placement, and so would not report being shown.
func noteHiddenChild(parent *RenderCacheNode, obj core.CanvasObject) {
	if parent != nil && !reportsPlacement(obj) {
		parent.foreignChild = true
	}
}

// noteForeignChildren keeps node in foreignParents while a region walk finds
// a child of it that does not report.
func (c *Canvas) noteForeignChildren(node *RenderCacheNode) {
	if node.foreignChild == node.inForeign || node.childrenSkipped {
		return
	}
	node.inForeign = node.foreignChild
	if node.inForeign {
		if c.foreignParents == nil {
			c.foreignParents = make(map[*RenderCacheNode]struct{})
		}
		c.foreignParents[node] = struct{}{}
	} else {
		delete(c.foreignParents, node)
	}
}

// RegionVisits reports how many nodes the last PartialDirtyRegion visited.
func (c *Canvas) RegionVisits() int { return c.regionVisits }
