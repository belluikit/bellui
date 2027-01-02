// Package memcanvas holds the in-memory, windowless canvas that both the
// software driver ([github.com/belluikit/bellui/v2/driver/software]) and the test
// harness ([github.com/belluikit/bellui/v2/test]) hand out.
//
// It lives here so neither has to import the other. driver/software is linked
// into every desktop and web binary, and bellui/test pulls in testify and
// gopkg.in/yaml.v3 — half a megabyte of code in the wasm build — so a
// production driver importing the test package puts an assertion library in
// every shipped artifact (#304).
package memcanvas

import (
	"image"
	"image/draw"
	"sync"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal"
	intapp "github.com/belluikit/bellui/v2/internal/app"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/driver"
	paint "github.com/belluikit/bellui/v2/internal/painter"
	"github.com/belluikit/bellui/v2/internal/scale"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/internal/uidir"
	internalwidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/theme"
)

// Painter describes a simple type that can render canvases.
// It is aliased as test.SoftwarePainter.
type Painter interface {
	Paint(core.Canvas) image.Image
}

// WindowlessCanvas provides functionality for a canvas to operate without a window.
// It is aliased as both test.WindowlessCanvas and software.WindowlessCanvas.
type WindowlessCanvas interface {
	core.Canvas

	Padded() bool
	Resize(geo.Size)
	SelectableMode() bellui.SelectableMode
	SetPadded(bool)
	SetScale(float32)
	SetSelectableMode(bellui.SelectableMode)
}

// Canvas is the in-memory canvas. Use [WindowlessCanvas] to refer to it
// through an interface; the exported struct methods beyond that interface
// (SetPainter, Hovered, FocusManager, TabEscape, ObjectTrees) exist for the two packages
// that wrap it.
type Canvas struct {
	// FixedSize keeps EnsureMinSize from making the canvas larger than it is, as
	// for a screen or a window that the user can't resize.
	FixedSize bool
	// minSizes are the smallest sizes that EnsureMinSize found last.
	minSizes map[core.CanvasObject]geo.Size

	size    geo.Size
	resized bool
	scale   float32

	// placedSize and placedPos are where doResize last left the content.
	placedSize geo.Size
	placedPos  geo.Position

	content        core.CanvasObject
	overlays       internal.OverlayStack
	focusMgr       *intapp.FocusManager
	tabEscape      driver.TabEscape
	hovered        event.Hoverable
	padded         bool
	selectableMode bellui.SelectableMode
	transparent    bool
	offScreen      bool
	layoutDir      bellui.Direction

	onTypedRune func(rune)
	onTypedKey  func(*event.KeyEvent)

	bellui.ShortcutHandler
	painter      Painter
	propertyLock sync.RWMutex
}

// New returns a single use in-memory canvas.
// This canvas has no painter so calls to Capture() will return a blank image.
func New() *Canvas {
	c := &Canvas{
		focusMgr: intapp.NewFocusManager(nil),
		padded:   true,
		scale:    1.0,
		size:     geo.NewSize(100, 100),
	}
	c.overlays.Canvas = c
	return c
}

// WrappedBy makes outer, which wraps c, the canvas c's objects are on. Call it
// before c is given any.
func (c *Canvas) WrappedBy(outer core.Canvas) { c.overlays.Canvas = outer }

// NewWithPainter creates an in-memory canvas with a specific painter.
// The painter will be used to render in the Capture() call.
func NewWithPainter(painter Painter) *Canvas {
	c := New()
	c.painter = painter

	return c
}

// NewTransparentWithPainter creates an in-memory canvas with a specific painter
// and no background color. The painter will be used to render in the Capture() call.
func NewTransparentWithPainter(painter Painter) *Canvas {
	c := NewWithPainter(painter)
	c.transparent = true

	return c
}

// SetPainter swaps in the painter used by Capture. A nil painter leaves the
// canvas rendering only its background.
func (c *Canvas) SetPainter(painter Painter) {
	c.propertyLock.Lock()
	defer c.propertyLock.Unlock()

	c.painter = painter
}

// Hovered reports the object the pointer was last moved onto, as recorded by
// SetHovered. Drivers synthesising pointer movement use the pair to decide
// whether to send HoverMoved or a HoverOut/HoverIn transition.
func (c *Canvas) Hovered() event.Hoverable {
	c.propertyLock.RLock()
	defer c.propertyLock.RUnlock()

	return c.hovered
}

// SetHovered records the object currently under the pointer. See Hovered.
func (c *Canvas) SetHovered(h event.Hoverable) {
	c.propertyLock.Lock()
	defer c.propertyLock.Unlock()

	c.hovered = h
}

func (c *Canvas) Capture() image.Image {
	cache.Clean()
	tree.CatchUpAll()
	size := c.Size()
	bounds := image.Rect(0, 0, scale.ToScreenCoordinate(c, size.Width), scale.ToScreenCoordinate(c, size.Height))
	img := image.NewNRGBA(bounds)

	c.propertyLock.RLock()
	transparent, painter := c.transparent, c.painter
	c.propertyLock.RUnlock()

	if !transparent {
		draw.Draw(img, bounds, image.NewUniform(theme.Color(theme.ColorNameBackground)), image.Point{}, draw.Src)
	}

	if painter != nil {
		paint.DrawOver(img, bounds, painter.Paint(c), image.Point{})
	}
	tree.Settle()

	return img
}

// SetOffScreen says whether the canvas's window is hidden: see tree.InSight.
func (c *Canvas) SetOffScreen(off bool) {
	c.offScreen = off
	tree.TellSight()
}

// OnScreen reports whether the canvas's window can be seen: see tree.InSight.
func (c *Canvas) OnScreen() bool { return !c.offScreen }

func (c *Canvas) Content() core.CanvasObject {
	c.propertyLock.RLock()
	defer c.propertyLock.RUnlock()

	return c.content
}

func (c *Canvas) Focus(obj event.Focusable) {
	c.FocusManager().Focus(obj)
}

func (c *Canvas) FocusNext() {
	c.FocusManager().FocusNext()
}

func (c *Canvas) FocusPrevious() {
	c.FocusManager().FocusPrevious()
}

func (c *Canvas) Focused() event.Focusable {
	return c.FocusManager().Focused()
}

func (c *Canvas) InteractiveArea() (geo.Position, geo.Size) {
	return geo.NewPos(2, 3), c.Size().SubtractWidthHeight(4, 5)
}

func (c *Canvas) OnTypedKey() func(*event.KeyEvent) {
	c.propertyLock.RLock()
	defer c.propertyLock.RUnlock()

	return c.onTypedKey
}

func (c *Canvas) OnTypedRune() func(rune) {
	c.propertyLock.RLock()
	defer c.propertyLock.RUnlock()

	return c.onTypedRune
}

func (c *Canvas) Overlays() core.OverlayStack {
	c.propertyLock.Lock()
	defer c.propertyLock.Unlock()

	return &c.overlays
}

func (c *Canvas) Padded() bool {
	c.propertyLock.RLock()
	defer c.propertyLock.RUnlock()

	return c.padded
}

func (c *Canvas) PixelCoordinateForPosition(pos geo.Position) (int, int) {
	factor := c.Scale()
	return int(pos.X * factor), int(pos.Y * factor)
}

func (c *Canvas) Refresh(core.CanvasObject) {
}

func (c *Canvas) SelectableMode() bellui.SelectableMode {
	c.propertyLock.RLock()
	defer c.propertyLock.RUnlock()

	return c.selectableMode
}

func (c *Canvas) Resize(size geo.Size) {
	c.propertyLock.Lock()
	c.resized = true
	c.propertyLock.Unlock()

	c.doResize(size)
}

func (c *Canvas) doResize(size geo.Size) {
	c.propertyLock.Lock()
	content := c.content
	padded := c.padded
	dir := c.layoutDir
	c.size = size
	c.propertyLock.Unlock()

	if content == nil {
		return
	}

	// Ensure testcanvas mimics real canvas.Resize behavior.
	// OverlayStack locks internally; copying it would copy its mutex.
	for _, overlay := range c.overlays.List() {
		type popupWidget interface {
			core.CanvasObject
			ShowAtPosition(geo.Position)
		}
		if p, ok := overlay.(popupWidget); ok {
			// TODO: remove this when pre-rebrand tracker #707 is being addressed.
			// “Notifies” the PopUp of the canvas size change.
			p.Refresh()
		} else {
			overlay.Resize(size)
		}
	}

	// Scope layout to the per-canvas direction, mirroring the real drivers'
	// common.Canvas.EnsureMinSize push, so a window-wide SetDirection mirrors
	// containers and resolves leading/trailing alignment on the test canvas too.
	// An automatic canvas pushes the resolved global direction once a
	// direction can differ anywhere, as the real walk does (#760).
	dir = driver.RootDirection(dir)
	uidir.Push(dir)
	defer uidir.Pop(dir)

	if padded {
		padding := theme.Padding()
		content.Resize(size.Subtract(geo.NewSquareSize(padding * 2)))
		content.Move(geo.NewSquareOffsetPos(padding))
	} else {
		content.Resize(size)
		content.Move(geo.NewPos(0, 0))
	}

	placedSize, placedPos := content.Size(), content.Position()
	c.propertyLock.Lock()
	c.placedSize, c.placedPos = placedSize, placedPos
	c.propertyLock.Unlock()
}

// RefitContent fits the content to the canvas again, at the size the canvas
// has. The test driver calls it after a theme change, which can alter the
// padding (#2030). Content that a test sized or moved by hand stays where the
// test put it.
func (c *Canvas) RefitContent() {
	c.propertyLock.RLock()
	content, size, placedSize, placedPos := c.content, c.size, c.placedSize, c.placedPos
	c.propertyLock.RUnlock()

	// Not under the lock: asking can refresh the content, which asks the canvas.
	if content != nil && content.Size() == placedSize && content.Position() == placedPos {
		c.doResize(size)
	}
}

// Direction returns the per-canvas user-interface direction set by
// [canvas.SetDirection]. The default [bellui.DirectionAuto] defers to the
// process-global [bellui.SetLayoutDirection]. It is the test-canvas counterpart of
// the optional direction interface implemented by the real drivers' canvas, so
// the software painter scopes paint to it.
func (c *Canvas) Direction() bellui.Direction {
	c.propertyLock.RLock()
	defer c.propertyLock.RUnlock()

	return c.layoutDir
}

// SetDirection overrides the user-interface direction for this canvas' whole
// content, regardless of the process-global setting, and re-lays-out the content
// so the change applies. Passing [bellui.DirectionAuto] restores the global
// setting. It mirrors the real drivers' Canvas.SetDirection for tests.
func (c *Canvas) SetDirection(d bellui.Direction) {
	d = uidir.Layout(d)
	c.propertyLock.Lock()
	if c.layoutDir == d {
		c.propertyLock.Unlock()
		return
	}
	c.layoutDir = d
	size := c.size
	content := c.content
	c.propertyLock.Unlock()
	if d != bellui.DirectionAuto {
		uidir.NoteDirectedCanvas()
	}

	c.doResize(size)
	// An unchanged size lays nothing out again, so refresh the content under
	// the new direction, as the real canvas does (#696).
	if content != nil {
		uidir.Push(d)
		defer uidir.Pop(d)
		content.Refresh()
	}
}

func (c *Canvas) Scale() float32 {
	c.propertyLock.RLock()
	defer c.propertyLock.RUnlock()

	return c.scale
}

func (c *Canvas) SetContent(content core.CanvasObject) {
	defer tree.Settle() // this canvas has no frame that would
	c.propertyLock.Lock()
	was := c.content
	c.content = content
	focused := c.focusMgr.Focused()
	c.focusMgr = intapp.NewFocusManager(c.content)
	resized := c.resized
	c.propertyLock.Unlock()
	if was != content {
		tree.ClearRoot(was, c.overlays.Canvas)
	}
	tree.SetRoot(content, c.overlays.Canvas)
	internalwidget.HideRevealedIn(focused) // it isn't told that it lost the focus (#1952)

	if content == nil {
		return
	}

	minSize := content.MinSize()
	if c.Padded() {
		minSize = minSize.Add(geo.NewSquareSize(theme.Padding() * 2))
	}

	if resized {
		c.doResize(c.Size().Max(minSize))
	} else {
		c.doResize(minSize)
	}
}

func (c *Canvas) SetOnTypedKey(handler func(*event.KeyEvent)) {
	c.propertyLock.Lock()
	defer c.propertyLock.Unlock()

	c.onTypedKey = handler
}

func (c *Canvas) SetOnTypedRune(handler func(rune)) {
	c.propertyLock.Lock()
	defer c.propertyLock.Unlock()

	c.onTypedRune = handler
}

func (c *Canvas) SetPadded(padded bool) {
	c.propertyLock.Lock()
	c.padded = padded
	c.propertyLock.Unlock()

	c.doResize(c.Size())
}

func (c *Canvas) SetSelectableMode(mode bellui.SelectableMode) {
	c.propertyLock.Lock()
	defer c.propertyLock.Unlock()

	cache.NoteSelectableMode(mode)
	c.selectableMode = mode
}

func (c *Canvas) SetScale(scale float32) {
	c.propertyLock.Lock()
	defer c.propertyLock.Unlock()

	c.scale = scale
}

func (c *Canvas) Size() geo.Size {
	c.propertyLock.RLock()
	defer c.propertyLock.RUnlock()

	return c.size
}

func (c *Canvas) Unfocus() {
	c.FocusManager().Focus(nil)
}

// TabEscape returns the canvas's way out of a widget that keeps Tab, for a
// driver synthesising key presses.
func (c *Canvas) TabEscape() *driver.TabEscape { return &c.tabEscape }

// FocusManager returns the focus manager governing the canvas: the topmost
// overlay's when one is shown, otherwise the content's.
func (c *Canvas) FocusManager() *intapp.FocusManager {
	c.propertyLock.RLock()
	defer c.propertyLock.RUnlock()
	if focusMgr := c.overlays.TopFocusManager(); focusMgr != nil {
		return focusMgr
	}
	return c.focusMgr
}

// ObjectTrees returns the canvas content followed by every overlay, the roots
// a driver walks to resolve absolute positions.
func (c *Canvas) ObjectTrees() []core.CanvasObject {
	content, overlays := c.Content(), c.Overlays().List()
	trees := make([]core.CanvasObject, 0, len(overlays)+1)
	if content != nil {
		trees = append(trees, content)
	}
	trees = append(trees, overlays...)
	return trees
}
