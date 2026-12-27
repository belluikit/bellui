package common

import (
	"github.com/belluikit/bellui/internal/tree"
	"github.com/belluikit/bellui/internal/v2mode"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/internal"
	"github.com/belluikit/bellui/internal/async"
	"github.com/belluikit/bellui/internal/cache"
)

type deduplicatedObjectQueue struct {
	queue *async.CanvasObjectQueue

	// dedup holds the objects in the queue. A plain map, not a sync.Map: every
	// refresh adds and removes one, and a sync.Map allocates a node per store,
	// which was over a quarter of a labels frame's garbage. A map reuses its
	// slots once grown.
	mu    sync.Mutex
	dedup map[core.CanvasObject]struct{}
}

// In adds an object to the queue if it is not already present.
func (q *deduplicatedObjectQueue) In(obj core.CanvasObject) {
	q.mu.Lock()
	if _, exists := q.dedup[obj]; exists {
		q.mu.Unlock()
		return
	}
	if q.dedup == nil {
		q.dedup = make(map[core.CanvasObject]struct{})
	}
	q.dedup[obj] = struct{}{}
	q.mu.Unlock()

	q.queue.In(obj)
}

// Out removes and returns the next object from the queue.
func (q *deduplicatedObjectQueue) Out() core.CanvasObject {
	out := q.queue.Out()
	if out == nil {
		return nil
	}
	q.mu.Lock()
	delete(q.dedup, out)
	q.mu.Unlock()
	return out
}

// Len returns the number of elements in the queue.
func (q *deduplicatedObjectQueue) Len() uint64 {
	return q.queue.Len()
}

type renderCacheTree struct {
	root *RenderCacheNode
}

// RenderCacheNode represents a node in a render cache tree.
type RenderCacheNode struct {
	// structural data
	firstChild  *RenderCacheNode
	nextSibling *RenderCacheNode
	obj         core.CanvasObject
	parent      *RenderCacheNode
	// cache data
	minSize geo.Size
	// minSizeChanged marks that a child's min size changed during the current
	// EnsureMinSize walk, so this node must re-run its layout when the
	// post-order walk reaches it. A per-node flag, not a single shared
	// pending pointer: several subtrees can report changes in one walk, and a
	// later change must not cancel an earlier sibling's pending update (pre-rebrand tracker #1039).
	minSizeChanged bool
	// measured, measuredSize and minSizeDirty decide whether EnsureMinSize must
	// ask the object for its min size again (#464): a node is measured once,
	// and again when its object was refreshed (minSizeDirty, set from any
	// goroutine), its size changed, or a child's min size changed.
	measured     bool
	measuredSize geo.Size
	minSizeDirty atomic.Bool
	// descDirty marks that this node or a descendant was refreshed since the
	// last min-size pass, which must then visit it; a pass that walks only
	// changed paths skips the rest (#487). Main thread only.
	descDirty bool
	// queued marks the node as waiting in Canvas.dirtyNodes, so a node refreshed
	// many times is queued once.
	queued         atomic.Bool
	worldTransform geo.Matrix   // accumulated affine transform from root to this node
	clipPos        geo.Position // effective clip region origin (the clipping ancestors' bounds intersected)
	clipSize       geo.Size     // effective clip region size
	isBoundary     bool         // true if this node is a RepaintBoundary
	// boundarySettled says isBoundary is known: the object is not a widget, or
	// its renderer existed when it was checked. Reset once per full walk.
	boundarySettled bool
	walkGen         uint64 // Canvas.walkGen of the last full walk that reached this node
	mappedGen       uint64 // 1 + the Canvas.walkGen in which the node map was last confirmed to hold this node

	// canvasReg is the object's entry in the canvas map, kept so the min-size
	// walk can skip looking it up while it is current (#487).
	canvasReg cache.CanvasRegistration

	// cullGen is the theme-cache generation, plus one, that cullClip and
	// cullReach were measured at: whether the object owns a clip, and how far
	// its own shadow reaches. Zero when not measured; a refresh of the object
	// clears it (MarkMinSizeDirty). They spare CullOffClip three renderer
	// lookups for every off-screen clip-owner every frame (#599).
	cullGen   atomic.Uint64
	cullClip  bool
	cullReach float32

	// partial-repaint bookkeeping: the world-space bounds this node occupied at
	// the previous paint, so a move/resize can clear where it left as well as
	// where it lands. Only maintained when the partialrepaint build tag is set.
	lastPaintPos  geo.Position
	lastPaintSize geo.Size
	lastPaintSet  bool
	// paintRefreshed marks the object as refreshed since the last
	// PartialDirtyRegion walk, which clears it. Main thread only.
	paintRefreshed bool
	// childrenCulled says the last PartialDirtyRegion walk visited this
	// clip-owner without its children, as the paint walk did: they drew
	// nothing, and their bounds are forgotten.
	childrenCulled bool
	// paintCulled says the last walk to visit this node skipped its children:
	// the paint walk's cull found a clip-owner off its clip (#464). The paint
	// walks then set up no clip for it, and the spatial index skips the
	// children too where nothing on the canvas can reach them (#481).
	paintCulled bool
	// childrenSkipped says the last walk to visit this node skipped its
	// children, by its cull or its nodeCull: their nodes are kept for when
	// a walk reaches them again.
	childrenSkipped bool

	// placeQueued marks the node as waiting in Canvas.placed. regionPass is
	// the Canvas.regionPass that chose to walk from it.
	placeQueued atomic.Bool
	regionPass  uint64
	// walkPos is where the last walk to visit the node found its object on the
	// canvas, before transforms, and noCullBelow says that walk culled nothing
	// below it, as it or an ancestor has a transform. A walk from a child
	// starts from them (walkTreeFrom).
	walkPos     geo.Position
	noCullBelow bool
	// placement says whether the object reports its moves (reportsPlacement):
	// placementUnknown until a region walk asks. foreignChild says the last
	// region walk through the node found a child that does not, and
	// inForeign that the node is in Canvas.foreignParents.
	placement    placement
	foreignChild bool
	inForeign    bool

	// boundaryPhase is the sub-pixel phase a RepaintBoundary's texture was last
	// rendered at, when boundaryPhaseSet (BoundaryGeometry, #570).
	boundaryPhase    BoundaryPhase
	boundaryPhaseSet bool
}

// IsBoundary returns true if this node is a RepaintBoundary.
func (r *RenderCacheNode) IsBoundary() bool {
	return r.isBoundary
}

// CachesAsBoundary reports whether the paint walks draw this node through its
// RepaintBoundary texture: it is a boundary, and its world transform at most
// moves it. The texture is blitted axis-aligned and unscaled, so under a
// rotation, a scale or a skew, on the boundary or above it, the walks draw the
// subtree directly instead, and use the texture again once the transform is
// back to a move (#1003).
func (r *RenderCacheNode) CachesAsBoundary() bool {
	m := r.worldTransform
	return r.isBoundary && m.A == 1 && m.B == 0 && m.C == 0 && m.D == 1
}

// Obj returns the node object.
func (r *RenderCacheNode) Obj() core.CanvasObject {
	return r.obj
}

// Parent returns the parent node, or nil for root nodes.
func (r *RenderCacheNode) Parent() *RenderCacheNode {
	return r.parent
}

// WorldTransform returns the composed affine transform from root to this node.
// It incorporates all ancestor transforms plus this node's local transform.
func (r *RenderCacheNode) WorldTransform() geo.Matrix {
	return r.worldTransform
}

// PaintOrigin is where the node's object is drawn from: its world transform's
// image of the object's origin, (0, 0) in its own coordinates (#997). With no
// transform above or on it, that is the walk position. A transform's
// translation, a pivot's and a transformed ancestor's all move it; a painter
// applies the transform's linear part about it.
func (r *RenderCacheNode) PaintOrigin() geo.Position {
	return geo.NewPos(r.worldTransform.TX, r.worldTransform.TY)
}

// dirtyRect tracks a rectangular dirty region using position + size.
// When set is false, the region is undefined (full repaint needed).
type dirtyRect struct {
	pos  geo.Position
	size geo.Size
	set  bool // true if a valid region has been computed
}

// Union expands the dirty region to include the given rectangle.
func (d *dirtyRect) Union(pos geo.Position, size geo.Size) {
	if !d.set {
		d.pos = pos
		d.size = size
		d.set = true
		return
	}

	// Compute union of two axis-aligned rectangles.
	minX := geo.Min(d.pos.X, pos.X)
	minY := geo.Min(d.pos.Y, pos.Y)
	maxX := geo.Max(d.pos.X+d.size.Width, pos.X+size.Width)
	maxY := geo.Max(d.pos.Y+d.size.Height, pos.Y+size.Height)
	d.pos = geo.NewPos(minX, minY)
	d.size = geo.NewSize(maxX-minX, maxY-minY)
}

// Intersects returns true if the given rectangle overlaps the dirty region.
func (d *dirtyRect) Intersects(pos geo.Position, size geo.Size) bool {
	if !d.set {
		return true // no region set means everything is dirty
	}
	return pos.X < d.pos.X+d.size.Width &&
		pos.X+size.Width > d.pos.X &&
		pos.Y < d.pos.Y+d.size.Height &&
		pos.Y+size.Height > d.pos.Y
}

// Reset clears the dirty region.
func (d *dirtyRect) Reset() {
	d.set = false
}

type overlayStack struct {
	internal.OverlayStack

	renderCaches []*renderCacheTree
	// forget is the canvas's forgetNodes: a removed overlay's nodes are
	// forgotten like a removed object's, so under partial repaint where it was
	// painted is repainted. Without it the overlay stayed on screen wherever
	// nothing beneath it repainted (#826).
	forget func(*RenderCacheNode)
	// removed is told of each overlay taken off the stack.
	removed func(core.CanvasObject)
}

func (o *overlayStack) Add(overlay core.CanvasObject) {
	if overlay == nil {
		return
	}

	o.renderCaches = append(o.renderCaches, &renderCacheTree{root: &RenderCacheNode{obj: overlay}})
	o.OverlayStack.Add(overlay)
}

func (o *overlayStack) Remove(overlay core.CanvasObject) {
	if overlay == nil || len(o.List()) == 0 {
		return
	}

	o.OverlayStack.Remove(overlay)
	overlayCount := len(o.List())

	for i := overlayCount; i < len(o.renderCaches); i++ {
		if o.forget != nil && o.renderCaches[i] != nil {
			o.forget(o.renderCaches[i].root)
			if v2mode.Tree {
				tree.SetRoot(o.renderCaches[i].root.obj, nil)
			}
		}
		if o.removed != nil && o.renderCaches[i] != nil {
			o.removed(o.renderCaches[i].root.obj)
		}
		o.renderCaches[i] = nil // release memory reference to removed element
	}

	o.renderCaches = o.renderCaches[:overlayCount]
}

// RemoveOnly deletes one overlay and keeps the overlays above it, with their
// render caches (#1038).
func (o *overlayStack) RemoveOnly(overlay core.CanvasObject) {
	i := o.Index(overlay)
	if i == -1 {
		return
	}
	o.OverlayStack.RemoveOnly(overlay)
	if o.forget != nil && o.renderCaches[i] != nil {
		o.forget(o.renderCaches[i].root)
		if v2mode.Tree {
			tree.SetRoot(o.renderCaches[i].root.obj, nil)
		}
	}
	if o.removed != nil {
		o.removed(overlay)
	}
	o.renderCaches = slices.Delete(o.renderCaches, i, i+1)
}

// nodeQueue holds nodes queued from any goroutine for the main thread to
// drain, each node once until drained: the flag add is given says it is
// queued, and whoever takes the node clears it.
type nodeQueue struct {
	mu    sync.Mutex
	nodes []*RenderCacheNode
	taken []*RenderCacheNode // the buffer take returned last, reused
}

// add queues node unless queued says it already is.
func (q *nodeQueue) add(node *RenderCacheNode, queued *atomic.Bool) {
	if queued.Swap(true) {
		return
	}
	q.mu.Lock()
	q.nodes = append(q.nodes, node)
	q.mu.Unlock()
}

// take returns the nodes queued since it was last called. The next take hands
// the slice back to add, so the caller is done with it by then, and clears it
// first: its nodes, and through them their trees, would otherwise stay until
// add wrote over them, which an idle app does not (#1075).
func (q *nodeQueue) take() []*RenderCacheNode {
	q.mu.Lock()
	taken := q.nodes
	clear(q.taken[:cap(q.taken)])
	q.nodes = q.taken[:0]
	q.taken = taken
	q.mu.Unlock()
	return taken
}
