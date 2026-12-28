package glfw

import (
	"image"
	"math"

	"github.com/belluikit/bellui/v2/internal/cache"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal"
	"github.com/belluikit/bellui/v2/internal/app"
	"github.com/belluikit/bellui/v2/internal/async"
	"github.com/belluikit/bellui/v2/internal/build"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/driver/common"
	"github.com/belluikit/bellui/v2/internal/gpu"
	"github.com/belluikit/bellui/v2/internal/scale"
	"github.com/belluikit/bellui/v2/internal/uidir"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

// Declare conformity with Canvas interface
var _ core.Canvas = (*glCanvas)(nil)

type glCanvas struct {
	common.Canvas

	content        core.CanvasObject
	menu           core.CanvasObject
	padded         bool
	selectableMode bellui.SelectableMode
	size           geo.Size

	onTypedRune func(rune)
	onTypedKey  func(*event.KeyEvent)
	onKeyDown   func(*event.KeyEvent)
	onKeyUp     func(*event.KeyEvent)
	// shortcut    bellui.ShortcutHandler

	scale, detectedScale, texScale float32

	context         driver.WithContext
	webExtraWindows *container.MultipleWindows
}

// Capture paints a fresh frame and returns it. Any goroutine may call it. The
// paint and read-back run on the main thread, which owns the window's GL
// context and paints the window every frame. Run on the caller's thread, the
// GL calls could find no context current, or race the render loop (#562).
func (c *glCanvas) Capture() image.Image {
	if async.IsMainGoroutine() {
		return c.capture()
	}
	var img image.Image
	runOnMain(func() { img = c.capture() })
	return img
}

func (c *glCanvas) capture() image.Image {
	var img image.Image
	w := c.context.(*window)
	// A painter that counts its frames tells whether the one painted for the
	// capture began: on macOS a window the system reports occluded gets no
	// surface and begins none, and what the painter still holds is an
	// earlier frame or nothing. Capture returns nil then (#631).
	counter, counts := c.Painter().(interface{ FramesBegun() uint64 })
	var before uint64
	if counts {
		before = counter.FramesBegun()
	}
	began := func() bool { return !counts || counter.FramesBegun() != before }

	// Capture must contain overlays and menus (pre-rebrand tracker #473). Both painters scrape
	// rendered frames rather than re-rendering for capture, and on a static
	// scene no frame may have rendered since the request — the WebGPU
	// fallback then reads the persistent canvas FBO, which excludes the
	// overlay and menu passes. So force a fresh full paint and read that
	// exact frame, per backend.
	if ec, ok := c.Painter().(interface{ EnableCapture() }); ok {
		// WebGPU: arm the per-frame capture copy, then repaint — EndFrame
		// copies the presented surface texture, which Capture reads back.
		ec.EnableCapture()
		c.SetDirty()
		w.driver.repaintWindow(w)
		if !began() {
			return nil
		}
		w.RunWithContext(func() {
			img = c.Painter().Capture(c)
		})
		return img
	}

	// GL: paint into the back buffer and read it before any swap — reading
	// the front buffer races the presentation pipeline and can return a
	// stale frame. Prepare it as repaintWindow does: without that, a capture
	// taken right after a change drew each RepaintBoundary from its old image,
	// as the refreshes that dirty it were still queued (#565).
	prepareFrame(w)
	w.RunWithContext(func() {
		if bc, ok := c.Painter().(interface {
			CaptureBack(core.Canvas) image.Image
		}); ok {
			updateGLContext(w)
			c.paint(c.Size())
			img = bc.CaptureBack(c)
		} else {
			img = c.Painter().Capture(c)
		}
	})
	// The pre-capture paint consumed the dirty state without presenting;
	// mark the canvas dirty again so the regular draw loop presents the
	// (visually identical) frame normally.
	c.SetDirty()
	return img
}

func (c *glCanvas) Content() core.CanvasObject {
	return c.content
}

func (c *glCanvas) DismissMenu() bool {
	if c.menu != nil && c.menu.(*MenuBar).IsActive() {
		c.menu.(*MenuBar).Toggle()
		return true
	}
	return false
}

func (c *glCanvas) InteractiveArea() (geo.Position, geo.Size) {
	if area, ok := c.pageArea(); ok {
		return area.Pos, area.Size
	}
	return geo.Position{}, c.Size()
}

// PopUpRoom implements driver.PopUpRoom.
func (c *glCanvas) PopUpRoom() geo.Rectangle {
	if room, ok := c.pageRoom(); ok {
		return room
	}
	return geo.Rectangle{Size: c.Size()}
}

// FindObjectAtPositionMatching is the dispatch hit-walk: overlays, then the
// menu, then the content, preferring the spatial index when it is current.
// It also serves the public driver.ObjectAtPositionMatching through the
// canvas capability assertion (#245), so it must stay equivalent to what tap
// and mouse dispatch use.
func (c *glCanvas) FindObjectAtPositionMatching(mouse geo.Position, matches func(object core.CanvasObject) bool) (core.CanvasObject, geo.Position, int) {
	obj, pos, layer, _ := c.FindEnabledObjectAtPositionMatching(mouse, matches)
	return obj, pos, layer
}

// FindEnabledObjectAtPositionMatching is FindObjectAtPositionMatching that
// also reports whether the object found lies inside a disabled widget, and
// so takes no press, tap, hover or drag (driver.InertUnder, #1378).
func (c *glCanvas) FindEnabledObjectAtPositionMatching(mouse geo.Position, matches func(object core.CanvasObject) bool) (core.CanvasObject, geo.Position, int, bool) {
	overlay := c.Overlays().Top()
	// The spatial index is rebuilt during the paint walk, so between a content
	// change and the next frame it does not reflect the current tree — only
	// treat it as authoritative while the canvas is clean (pre-rebrand tracker #590).
	if overlay == nil {
		if idx := c.SpatialIndex(); idx != nil && !c.IsDirty() {
			if obj, pos, ok, inert := idx.FindEnabledObjectAtPositionMatching(mouse, matches); ok {
				return obj, pos, 0, inert
			}
			return nil, geo.Position{}, 0, false
		}
	}
	found, pos, layer, inert := driver.FindEnabledObjectAtPositionMatching(mouse, matches, c.Overlays().List(), c.menu, c.Content())
	if found == nil && c.popUpShownAt(mouse) {
		// An overlay is as large as the canvas, and this is a pop-up's shadow or
		// a scrim, shown outside of it.
		if o := c.blockingOverlay(); o != nil && matches(o) {
			return o, mouse, 0, false
		}
	}
	return found, pos, layer, inert
}

// blockingOverlay is the topmost overlay that keeps input from what is under
// it, as a menu or a dialog does and a toast doesn't.
func (c *glCanvas) blockingOverlay() core.CanvasObject {
	list := c.Overlays().List()
	for i := len(list) - 1; i >= 0; i-- {
		if !driver.OverlayPassesInput(list[i]) {
			return list[i]
		}
	}
	return nil
}

func (c *glCanvas) MinSize() geo.Size {
	return c.canvasSize(c.content.MinSize())
}

func (c *glCanvas) OnKeyDown() func(*event.KeyEvent) {
	return c.onKeyDown
}

func (c *glCanvas) OnKeyUp() func(*event.KeyEvent) {
	return c.onKeyUp
}

func (c *glCanvas) OnTypedKey() func(*event.KeyEvent) {
	return c.onTypedKey
}

func (c *glCanvas) OnTypedRune() func(rune) {
	return c.onTypedRune
}

func (c *glCanvas) Padded() bool {
	return c.padded
}

func (c *glCanvas) SelectableMode() bellui.SelectableMode {
	return c.selectableMode
}

func (c *glCanvas) SetSelectableMode(mode bellui.SelectableMode) {
	cache.NoteSelectableMode(mode)
	c.selectableMode = mode
}

func (c *glCanvas) PixelCoordinateForPosition(pos geo.Position) (int, int) {
	multiple := c.scale * c.texScale
	scaleInt := func(x float32) int {
		return int(math.Round(float64(x * multiple)))
	}

	return scaleInt(pos.X), scaleInt(pos.Y)
}

func (c *glCanvas) Resize(size geo.Size) {
	// This might not be the ideal solution, but it effectively avoid the first frame to be blurry due to the
	// rounding of the size to the loower integer when scale == 1. It does not affect the other cases as far as we tested.
	// This can easily be seen with a simple hello-world app and a scale == 1 as the text will happear blurry without the following line.
	nearestSize := geo.NewSize(float32(math.Ceil(float64(size.Width))), float32(math.Ceil(float64(size.Height))))

	c.size = nearestSize

	for _, overlay := range c.Overlays().List() {
		if p, ok := overlay.(*widget.PopUp); ok {
			// TODO: remove this when pre-rebrand tracker #707 is being addressed.
			// “Notifies” the PopUp of the canvas size change.
			p.Refresh()
		} else {
			overlay.Resize(nearestSize)
		}
	}
	c.placeExtraWindows()

	content := c.content
	contentSize := c.contentSize(nearestSize)
	contentPos := c.contentPos()
	menu := c.menu
	menuHeight := c.menuHeight()

	content.Resize(contentSize)
	content.Move(contentPos)

	if menu != nil {
		menu.Refresh()
		menu.Resize(geo.NewSize(nearestSize.Width, menuHeight))
	}
}

// placeExtraWindows spreads the app's further windows, on a web page, over all
// the room there is for them.
func (c *glCanvas) placeExtraWindows() {
	if c.webExtraWindows != nil {
		room := c.PopUpRoom()
		c.webExtraWindows.Move(room.Pos)
		c.webExtraWindows.Resize(room.Size)
	}
}

func (c *glCanvas) Scale() float32 {
	return c.scale
}

func (c *glCanvas) SetContent(content core.CanvasObject) {
	// Lay it out in the space the canvas has, or its min size where that is
	// larger, then ask again what its true min is: a layout that wraps
	// reports it only once laid out. Not at its min size alone: content
	// whose rows wrap is at its tallest at its narrowest, and the window
	// grew to that height and kept it (#1349).
	content.Resize(c.contentSize(c.size.Max(c.canvasSize(content.MinSize()))))

	newSize := c.size.Max(c.canvasSize(content.MinSize()))

	c.setContent(content)

	c.Resize(newSize)
	c.SetDirty()
}

func (c *glCanvas) SetOnKeyDown(typed func(*event.KeyEvent)) {
	c.onKeyDown = typed
}

func (c *glCanvas) SetOnKeyUp(typed func(*event.KeyEvent)) {
	c.onKeyUp = typed
}

func (c *glCanvas) SetOnTypedKey(typed func(*event.KeyEvent)) {
	c.onTypedKey = typed
}

func (c *glCanvas) SetOnTypedRune(typed func(rune)) {
	c.onTypedRune = typed
}

func (c *glCanvas) SetPadded(padded bool) {
	c.padded = padded

	c.placeContent()
}

// placeContent fits the content, and the menu bar above it, to the size the
// canvas has. Call it when what surrounds the content changes: its padding,
// the theme that sets the padding, or the menu bar. Moving the content alone
// left it at its old size until the window was resized (#2030).
func (c *glCanvas) placeContent() {
	if c.content == nil {
		return
	}
	if !c.size.IsZero() { // no size yet: the first Resize fits the content
		c.content.Resize(c.contentSize(c.size))
	}
	c.content.Move(c.contentPos())

	if c.menu != nil && !c.size.IsZero() {
		c.menu.Resize(geo.NewSize(c.size.Width, c.menuHeight()))
	}
}

func (c *glCanvas) reloadScale() {
	w := c.context.(*window)
	windowVisible := w.visible
	if !windowVisible {
		return
	}

	c.scale = w.calculatedScale()
	c.SetDirty()

	// Invalidate all boundary FBOs since pixel dimensions change with scale.
	if bp, ok := c.Painter().(gpu.BoundaryPainter); ok {
		bp.InvalidateAllBoundaries()
	}

	w.RunWithContext(w.RescaleContext) // it frees textures
}

func (c *glCanvas) Size() geo.Size {
	return c.size
}

func (c *glCanvas) ToggleMenu() {
	if c.menu != nil {
		c.menu.(*MenuBar).Toggle()
	}
}

func (c *glCanvas) buildMenu(w *window, m *bellui.MainMenu) {
	c.setMenuOverlay(nil)
	if m == nil {
		return
	}
	if build.HasNativeMenu {
		setupNativeMenu(w, m)
	} else {
		c.setMenuOverlay(buildMenuOverlay(m, w))
	}
}

// canvasSize computes the needed canvas size for the given content size
func (c *glCanvas) canvasSize(contentSize geo.Size) geo.Size {
	canvasSize := contentSize.Add(geo.NewSize(0, c.menuHeight()))
	if c.Padded() {
		return canvasSize.Add(geo.NewSquareSize(theme.Padding() * 2))
	}
	return canvasSize
}

func (c *glCanvas) contentPos() geo.Position {
	contentPos := geo.NewPos(0, c.menuHeight())
	if c.Padded() {
		return contentPos.Add(geo.NewSquareOffsetPos(theme.Padding()))
	}
	return contentPos
}

func (c *glCanvas) contentSize(canvasSize geo.Size) geo.Size {
	contentSize := geo.NewSize(canvasSize.Width, canvasSize.Height-c.menuHeight())
	if c.Padded() {
		return contentSize.Subtract(geo.NewSquareSize(theme.Padding() * 2))
	}
	return contentSize
}

func (c *glCanvas) menuHeight() float32 {
	if c.menu == nil {
		return 0 // no menu or native menu -> does not consume space on the canvas
	}

	return c.menu.MinSize().Height
}

func (c *glCanvas) overlayChanged() {
	c.SetDirty()
}

// boundaryEntry tracks state for a RepaintBoundary during the paint walk.
type boundaryEntry struct {
	obj                    core.CanvasObject
	state                  gpu.BoundaryFBO
	wasDirty               bool
	invWT                  geo.Matrix           // inverse of boundary's worldTransform
	origin                 geo.Position         // boundary's texture origin: its canvas position snapped to a device pixel
	phase                  common.BoundaryPhase // sub-pixel phase the texture is rendered at
	size                   geo.Size             // boundary's logical size
	canvasPixW, canvasPixH int                  // for restoring viewport

	// outerClips is the clip stack in force outside a dirty boundary. Its
	// rects are in the enclosing target's space, so the subtree is rendered
	// with a stack of its own and these apply to the blit instead (#559).
	outerClips *internal.ClipStack
}

// clearCanvasFBO prepares the bound canvas FBO for this frame and returns the
// dirty region to redraw. Partial repaint off (build.PartialRepaint), or the
// first frame: full clear, no region. On: clear just the changed region, or
// full-clear when it covers most of the
// canvas; an empty region (nothing changed) draws nothing and re-presents the
// retained FBO.
func (c *glCanvas) clearCanvasFBO(drp gpu.DirtyRegionPainter, size geo.Size) (partial bool, drPos geo.Position, drSize geo.Size) {
	if build.PartialRepaint && !drp.CanvasFBONeedsFullClear() {
		pos, sz, set := c.PartialDirtyRegion()
		// A refreshed object can sit (partly) outside the canvas — e.g. content
		// scrolled out of a container. Clamp the dirty region to the canvas so the
		// region clip stays in bounds; if nothing on-canvas changed, retain.
		pos, sz = common.ClampRegionToCanvas(pos, sz, size)
		set = set && sz.Width > 0 && sz.Height > 0
		switch {
		case !set:
			return true, geo.Position{}, geo.Size{}
		case common.RegionCoversCanvas(sz, size):
			c.Painter().Clear()
			return false, geo.Position{}, geo.Size{}
		default:
			// Clear just the dirty region; the surrounding canvas FBO is retained.
			// The region clip stays active through the content walk (see paint) so
			// redrawn objects that overlap the region — notably full-canvas
			// backgrounds — don't paint over the retained pixels of culled siblings.
			c.Painter().StartClipping(pos, sz)
			c.Painter().Clear()
			return true, pos, sz
		}
	}
	c.Painter().Clear()
	drp.MarkCanvasFBOCleared()
	c.MarkFullRepaint()
	return false, geo.Position{}, geo.Size{}
}

func (c *glCanvas) paint(size geo.Size) {
	clips := &internal.ClipStack{}
	if c.Content() == nil {
		return
	}

	// --- Canvas FBO setup ---
	drp, hasDRP := c.Painter().(gpu.DirtyRegionPainter)

	canvasPixW := int(float32(scale.ToScreenCoordinate(c, size.Width)) * c.texScale)
	canvasPixH := int(float32(scale.ToScreenCoordinate(c, size.Height)) * c.texScale)

	// partialRepaint and drPos/drSize drive shouldSkipForDirtyRegion below.
	partialRepaint := false
	var drPos geo.Position
	var drSize geo.Size

	if hasDRP {
		drp.EnsureCanvasFBO(canvasPixW, canvasPixH)
		drp.BindCanvasFBO()
		// Partial repaint is on by default on desktop (build.PartialRepaint,
		// #496): only the dirty region is cleared and redrawn. Off, every frame
		// is a full clear and redraw.
		partialRepaint, drPos, drSize = c.clearCanvasFBO(drp, size)
	} else {
		c.Painter().SetOutputSize(canvasPixW, canvasPixH)
		c.Painter().Clear()
	}
	// Without a frame every draw is refused, and a rounded clip's stencil
	// writes are logged as dropped. The window is painted again once the
	// surface gives a frame (noteFrameBegan, #864); hit-testing still follows
	// the content (#1019).
	if !gpu.FrameOpen(c.Painter()) {
		c.RebuildSpatialIndex()
		return
	}

	// Check if the painter supports boundary FBO caching.
	bp, hasBoundary := c.Painter().(gpu.BoundaryPainter)

	walk := &glPaintWalk{
		c:              c,
		clips:          clips,
		size:           size,
		bp:             bp,
		hasBoundary:    hasBoundary,
		partialRepaint: partialRepaint,
		drPos:          drPos,
		drSize:         drSize,
		canvasPixW:     canvasPixW,
		canvasPixH:     canvasPixH,
	}

	// Scope the whole paint pass to this canvas' direction so paint-time
	// alignment and text base direction match the layout pass (a no-op for the
	// default DirectionAuto, which defers to the global setting). Restore
	// truncates the stack back to its pre-walk depth even if a paint panic
	// unwinds past the per-node PushDirectionScope/PopDirectionScope Pops below.
	defer uidir.Restore(uidir.Mark())
	uidir.Push(c.Direction())
	defer uidir.Pop(c.Direction())

	// Paint content into the FBO (or default framebuffer if no FBO).
	//
	// For a partial repaint, the dirty-region clip established by clearCanvasFBO
	// stays active through the whole content walk: object culling alone is not
	// enough, because a redrawn object that overlaps the dirty region (e.g. a
	// full-canvas background) would otherwise paint over the retained pixels of
	// culled siblings outside the region. Seed the clip stack with the dirty region
	// so nested clips intersect with it and restore to it (not full) on exit.
	dirtyClip := partialRepaint && drSize.Width > 0 && drSize.Height > 0
	if dirtyClip {
		clips.Push(drPos, drSize)
	}
	// Clip-owners scrolled out of view are visited without their subtrees
	// (#464); every walk that must reach all objects still does.
	c.WalkContentTreesCulled(walk.cull, walk.draw, walk.afterDraw)
	if dirtyClip {
		c.Painter().StopClipping()
		clips.Pop()
	}

	// Blit canvas FBO to the default framebuffer, then paint overlays
	// directly on top so they aren't trapped inside the FBO.
	if hasDRP {
		drp.UnbindAndBlitCanvasFBO(canvasPixW, canvasPixH)
	}
	// The surface keeps nothing from the last frame, so overlays are drawn
	// whole every frame, whatever the dirty region.
	walk.partialRepaint = false
	if !c.popUpsApart() { // else they are painted after this frame (paintPopUps)
		c.WalkOverlayTrees(walk.draw, walk.afterDraw)
	}

	c.RebuildSpatialIndex()
}

// glPaintWalk bundles the mutable and captured state for a single paint pass so
// the before/after-children callbacks can live as methods instead of closures.
type glPaintWalk struct {
	c     *glCanvas
	clips *internal.ClipStack
	size  geo.Size

	bp          gpu.BoundaryPainter
	hasBoundary bool

	partialRepaint bool
	drPos          geo.Position
	drSize         geo.Size

	canvasPixW, canvasPixH int

	// origin is the canvas position the painter's surface begins at, zero
	// except for a pop-up on a surface of its own.
	origin geo.Position

	// bStack is the boundary stack for RepaintBoundary FBO management.
	bStack []boundaryEntry

	// opacity is the group opacity of the subtree being drawn: disabled
	// widgets and core.OpacityGroup objects.
	opacity driver.OpacityStack
}

// insideCleanBoundary reports whether we are inside a clean (non-dirty) boundary.
func (w *glPaintWalk) insideCleanBoundary() bool {
	return len(w.bStack) > 0 && !w.bStack[len(w.bStack)-1].wasDirty
}

// cull is the paint walk's driver.CullFunc: common.CullOffClip, except while
// a boundary renders into its texture. Its cache must hold the whole subtree,
// so only the clips opened inside the boundary cull: content culled because it
// was off screen when the boundary rendered stayed missing once scrolled into
// view (#564). The walk's clip includes the clips outside the boundary (#566),
// so the cull goes by the boundary's own clip stack instead, which is in the
// texture's space. A scroll in the boundary still skips its hidden rows.
func (w *glPaintWalk) cull(obj core.CanvasObject, pos, clipPos geo.Position, clipSize geo.Size) bool {
	if ab := w.activeBoundary(); ab != nil && ab.wasDirty {
		top := w.clips.Top()
		if top == nil {
			return false
		}
		clipPos, clipSize = top.Rect()
		clipPos = clipPos.Add(ab.origin)
	}
	return w.c.CullOffClip(obj, pos, clipPos, clipSize)
}

// activeBoundary returns the active boundary entry (topmost dirty boundary), or nil.
func (w *glPaintWalk) activeBoundary() *boundaryEntry {
	if len(w.bStack) == 0 {
		return nil
	}
	return &w.bStack[len(w.bStack)-1]
}

// shouldSkipForDirtyRegion wraps the common.dirtyRect check with the
// partialRepaint guard so callers just ask "should I skip this object?".
func (w *glPaintWalk) shouldSkipForDirtyRegion(pos geo.Position, objSize geo.Size) bool {
	return w.partialRepaint && !common.InDirtyRegion(pos, objSize, w.drPos, w.drSize)
}

// skipObjectForDirtyRegion is shouldSkipForDirtyRegion for obj with world
// transform wt, by where it draws rather than its bounds (#602), and where its
// transform puts that (#997).
func (w *glPaintWalk) skipObjectForDirtyRegion(obj core.CanvasObject, wt geo.Matrix) bool {
	if !w.partialRepaint {
		return false
	}
	pos, size := common.PaintBoundsAt(obj, wt)
	return w.shouldSkipForDirtyRegion(pos, size)
}

// enterBoundary handles a RepaintBoundary node on the way down. It reports
// whether the node was a boundary (in which case the boundary widget itself is
// not painted).
func (w *glPaintWalk) enterBoundary(node *common.RenderCacheNode, pos geo.Position) bool {
	obj := node.Obj()
	if !w.hasBoundary || !node.CachesAsBoundary() {
		return false
	}

	g := common.BoundaryGeometryFor(pos, obj.Size(), w.c.Scale()*w.c.texScale)
	pixW, pixH, objSize := g.PixW, g.PixH, g.Size

	if pixW > 0 && pixH > 0 {
		if w.bp.IsBoundaryClean(obj) && node.BoundaryRenderedAt(g.Phase) {
			// Clean boundary: push skip entry, children will be skipped.
			cleanState := w.bp.EnsureBoundaryFBO(obj, pixW, pixH, objSize)

			// If doing partial repaint and the boundary doesn't
			// intersect the dirty region, skip the blit too.
			w.bStack = append(w.bStack, boundaryEntry{
				obj:      obj,
				state:    cleanState,
				wasDirty: false,
				origin:   g.Origin,
				size:     objSize,
			})
			return true
		}

		// Dirty boundary: create/get FBO, bind it, render subtree into it.
		// Outer clips are in the enclosing target's space: render the subtree
		// with a clip stack of its own, and stop the scissor before the bind,
		// whose clear GL would scissor too (#559).
		state := w.bp.EnsureBoundaryFBO(obj, pixW, pixH, objSize)
		outerClips := w.clips
		w.clips = &internal.ClipStack{}
		w.c.Painter().StopClipping()
		w.bp.BindBoundaryFBO(state)
		w.opacity.EnterBoundary(w.c.Painter())

		invWT, ok := node.WorldTransform().Inverse()
		if !ok {
			invWT = geo.Identity()
		}
		// Content is drawn relative to the snapped origin, which keeps its
		// sub-pixel offset from the pixel grid.
		invWT = geo.NewTranslation(pos.X-g.Origin.X, pos.Y-g.Origin.Y).Multiply(invWT)

		w.bStack = append(w.bStack, boundaryEntry{
			obj:        obj,
			state:      state,
			wasDirty:   true,
			invWT:      invWT,
			origin:     g.Origin,
			phase:      g.Phase,
			size:       objSize,
			canvasPixW: w.canvasPixW,
			canvasPixH: w.canvasPixH,
			outerClips: outerClips,
		})
	}
	// Don't paint the boundary widget itself — it's just a container.
	return true
}

func (w *glPaintWalk) draw(node *common.RenderCacheNode, _ geo.Position) {
	obj := node.Obj()
	// Where the object is drawn from: the walk position, moved by any transform
	// on it or above it (#997).
	pos := node.PaintOrigin()

	// Scope the subtree's paint to a container DirectionScope's direction, the
	// paint-time mirror of the EnsureMinSize layout hook. Done before any early
	// return so it always pairs with the pop in afterDraw (walkTree invokes both
	// callbacks for every node regardless of boundary/dirty-region skips).
	// The group opacity pairs the same way.
	driver.PushDirectionScope(obj)
	w.opacity.Push(w.c.Painter(), obj)

	// --- RepaintBoundary handling ---
	if w.enterBoundary(node, pos) {
		return
	}

	// If inside a clean boundary, skip all draw calls.
	if w.insideCleanBoundary() {
		return
	}

	// Determine effective pos, frame, and transform for rendering.
	paintPos := pos.Subtract(w.origin)
	paintFrame := w.size
	paintTransform := node.WorldTransform()
	paintTransform.TX -= w.origin.X
	paintTransform.TY -= w.origin.Y
	if ab := w.activeBoundary(); ab != nil && ab.wasDirty {
		// Inside a dirty boundary: adjust coordinates to FBO space, where the
		// object's origin is where the boundary-relative transform puts it.
		paintFrame = ab.size
		paintTransform = ab.invWT.Multiply(node.WorldTransform())
		paintPos = geo.NewPos(paintTransform.TX, paintTransform.TY)
	}
	// Set before the clips: a rounded clip stamps its shape with the
	// transform the painter holds, which must be this object's and not the
	// last one drawn.
	w.c.Painter().SetTransform(paintTransform)

	// Establish this object's clips BEFORE the dirty-region cull check, so a
	// clip-owner (scroll/ClipToBounds/Card) that is itself outside the dirty region
	// still constrains its descendants. Otherwise a culled clip-owner skips its clip
	// push while its children — which may extend into the dirty region — get drawn
	// unclipped, leaking content past the viewport (pre-rebrand tracker #333). The clip is intersected
	// with the seeded dirty-region clip, so a clip-owner outside the region yields an
	// empty clip and its children draw nothing. A clip-owner the paint walk
	// culled has no children to constrain, and gets no clip (#481).
	clips := common.PaintClips(node)
	if clips.Rect {
		inner := w.clips.Push(common.WorldBox(paintTransform, obj.Size()))
		w.c.Painter().StartClipping(inner.Rect())
	}
	if clips.Rounded {
		w.c.Painter().StartRoundedClipping(paintPos, obj.Size(), clips.Radius)
	}
	if clips.Path != nil {
		if clipPath, is := clips.Path.(*canvas.Path); is {
			w.c.Painter().StartPathClipping(clipPath, paintPos, obj.Size())
		}
	}

	// Dirty-region culling: skip the object's own draw calls when it is entirely
	// outside the dirty region. Only applies when not inside a boundary FBO
	// (boundary FBOs manage their own dirty state). Clips were already established
	// above so descendants stay correctly clipped; afterDraw tears them down.
	if w.activeBoundary() == nil && w.skipObjectForDirtyRegion(obj, paintTransform) {
		return
	}

	if paintFrame.Width <= 0 || paintFrame.Height <= 0 || w.opacity.Transparent() {
		return
	}
	w.c.Painter().Paint(obj, paintPos, paintFrame)
}

// exitBoundary handles a RepaintBoundary node on the way up. It reports whether
// the node closed the topmost boundary entry.
func (w *glPaintWalk) exitBoundary(node *common.RenderCacheNode, pos geo.Position) bool {
	obj := node.Obj()
	if !(w.hasBoundary && node.IsBoundary() && len(w.bStack) > 0 && w.bStack[len(w.bStack)-1].obj == obj) {
		return false
	}

	entry := w.bStack[len(w.bStack)-1]
	w.bStack = w.bStack[:len(w.bStack)-1]

	if entry.wasDirty && entry.state != nil {
		// Finished rendering subtree into FBO. Unbind and mark clean.
		w.bp.UnbindBoundaryFBO(entry.canvasPixW, entry.canvasPixH)
		entry.state.SetDirty(false)
		node.SetBoundaryRenderedAt(entry.phase)
		w.clips = entry.outerClips
		w.applyClip()
		w.opacity.ExitBoundary(w.c.Painter())
	}

	// Blit the boundary's cached FBO texture at its snapped origin, where it
	// lands pixel for pixel, unless doing partial repaint and the boundary is
	// outside the dirty region, or the ancestors' opacity hides it.
	if !w.shouldSkipForDirtyRegion(entry.origin, entry.size) && !w.opacity.Transparent() {
		w.bp.BlitBoundaryTexture(entry.state, entry.origin.Subtract(w.origin), w.size)
	}
	return true
}

// applyClip sets the painter's scissor to the top of the clip stack, or
// clears it when the stack is empty.
func (w *glPaintWalk) applyClip() {
	if top := w.clips.Top(); top != nil {
		w.c.Painter().StartClipping(top.Rect())
	} else {
		w.c.Painter().StopClipping()
	}
}

func (w *glPaintWalk) afterDraw(node *common.RenderCacheNode, _ geo.Position) {
	obj := node.Obj()
	pos := node.PaintOrigin() // as draw has it

	// Pop the DirectionScope pushed in draw (before any early return, to pair).
	// The group opacity pops last, after a boundary's blit, which is drawn with
	// the opacity the boundary itself was pushed with.
	driver.PopDirectionScope(obj)
	defer w.opacity.Pop(w.c.Painter())

	// --- RepaintBoundary exit handling ---
	if w.exitBoundary(node, pos) {
		return
	}

	// If inside a clean boundary, skip afterPaint too.
	if w.insideCleanBoundary() {
		return
	}

	culled := w.activeBoundary() == nil && w.skipObjectForDirtyRegion(node.Obj(), node.WorldTransform())

	// Tear down clips even when the object was culled: draw establishes them
	// unconditionally for clip-owners so descendants stay clipped (pre-rebrand tracker #333), so the
	// push/pop must stay paired regardless of culling.
	clips := common.PaintClips(node)
	if clips.Rounded {
		w.c.Painter().StopRoundedClipping()
	}
	if clips.Path != nil {
		w.c.Painter().StopPathClipping()
	}
	if clips.Rect {
		w.clips.Pop()
		w.applyClip()
	}

	if !culled && build.Mode == bellui.BuildDebug {
		w.c.DrawDebugOverlay(obj, pos.Subtract(w.origin), w.size)
	}
}

func (c *glCanvas) setContent(content core.CanvasObject) {
	c.content = content
	c.SetContentTreeAndFocusMgr(content)
}

func (c *glCanvas) setMenuOverlay(b core.CanvasObject) {
	c.menu = b
	c.SetMenuTreeAndFocusMgr(b)

	if c.menu != nil && !c.size.IsZero() {
		c.menu.Refresh()
		c.placeContent()
	}
}

func (c *glCanvas) applyThemeOutOfTreeObjects() {
	if c.menu != nil {
		app.ApplyThemeTo(c.menu, c) // Ensure our menu gets the theme change message as it's out-of-tree
	}

	c.placeContent() // the theme sets the padding and the menu bar's height
}

func newCanvas() *glCanvas {
	c := &glCanvas{scale: 1.0, texScale: 1.0, padded: true}
	connectKeyboard(c)
	c.Initialize(c, c.overlayChanged)
	c.setContent(&canvas.Rectangle{FillColor: theme.Color(theme.ColorNameBackground)})
	return c
}
