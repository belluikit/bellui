package common

import (
	"fmt"
	"image/color"
	"math/rand"
	"runtime"
	"testing"
	"weak"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"
	internalwidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// treeFrame does to the tree what a frame of c does.
func treeFrame(c *Canvas) {
	c.minSizeFull.Store(true)
	c.EnsureMinSize()
	c.MarkFullRepaint()
}

func showInTree(c *Canvas, o core.CanvasObject) {
	c.impl.(*markingCanvas).SetContent(o)
	c.SetContentTreeAndFocusMgr(o)
}

// TestTreeAnswersRightAfterAChange pins that an object's canvas and parent are
// known at once after a change, with no frame in between.
func TestTreeAnswersRightAfterAChange(t *testing.T) {
	test.NewTempApp(t)
	c := walkedCanvas(container.NewVBox())
	in := func(o core.CanvasObject) bool { return tree.Canvas(o) == core.Canvas(c.impl) }

	row := widget.NewLabel("row")
	a, b := container.NewVBox(), container.NewVBox()
	assert.Nil(t, tree.Canvas(a), "nothing has shown it")
	showInTree(c, container.NewVBox(a, container.NewVScroll(b)))
	assert.True(t, in(a), "content just set")
	assert.True(t, in(b), "content just set, in a widget no frame has drawn")

	a.Add(row)
	assert.True(t, in(row), "just added")
	assert.Same(t, a, tree.Parent(row))

	a.Remove(row)
	assert.Nil(t, tree.Canvas(row), "just removed")
	assert.Nil(t, tree.Parent(row))

	b.Add(row)
	assert.True(t, in(row), "moved")
	assert.Same(t, b, tree.Parent(row))

	b.RemoveAll()
	assert.Nil(t, tree.Canvas(row), "removed with the others")

	b.SetObjects(row)
	assert.True(t, in(row), "set")

	showInTree(c, widget.NewLabel("next"))
	assert.Nil(t, tree.Canvas(row), "its screen was replaced")
}

// swapWidget shows one of two objects, and its renderer is one of Bellui's.
type swapWidget struct {
	widget.BaseWidget
	one, two core.CanvasObject
	second   bool
	r        *widget.Renderer
}

func newSwapWidget(one, two core.CanvasObject) *swapWidget {
	w := &swapWidget{one: one, two: two}
	w.ExtendBaseWidget(w)
	return w
}

func (w *swapWidget) shown() core.CanvasObject {
	if w.second {
		return w.two
	}
	return w.one
}

func (w *swapWidget) CreateRenderer() core.WidgetRenderer {
	w.r = widget.NewRenderer(w.shown())
	w.r.Refresh(func() { w.r.SetObjects([]core.CanvasObject{w.shown()}) })
	return w.r.Build()
}

// TestTreeSeesARenderersChildrenChange pins that the tree hears of children a
// renderer changes: in Refresh, and by SetObjects outside it.
func TestTreeSeesARenderersChildrenChange(t *testing.T) {
	test.NewTempApp(t)
	one, two := widget.NewLabel("one"), widget.NewLabel("two")
	w := newSwapWidget(one, two)
	c := walkedCanvas(container.NewVBox(w))
	require.Same(t, w, tree.Parent(one))

	w.second = true
	w.Refresh()
	assert.Same(t, w, tree.Parent(two), "after Refresh")
	assert.Equal(t, core.Canvas(c.impl), tree.Canvas(two))
	assert.Nil(t, tree.Parent(one))

	w.r.SetObjects([]core.CanvasObject{one})
	assert.Same(t, w, tree.Parent(one), "after SetObjects alone")
	assert.Nil(t, tree.Parent(two))

	cache.DestroyRenderer(w)
	assert.Nil(t, tree.Parent(one), "its renderer is gone, and its children with it")
}

// pickRenderer shows one of two objects. Which one changes in Layout, with the
// width, and in Refresh, and neither tells anyone.
type pickRenderer struct {
	internalwidget.BaseRenderer
	one, two, now core.CanvasObject
	second        *bool
}

func newPickRenderer(one, two core.CanvasObject, second *bool) *pickRenderer {
	return &pickRenderer{one: one, two: two, now: one, second: second}
}

func (r *pickRenderer) pick(second bool) {
	r.now = r.one
	if second {
		r.now = r.two
	}
}

func (r *pickRenderer) Layout(s geo.Size)            { r.pick(s.Width > 100) }
func (r *pickRenderer) MinSize() geo.Size            { return geo.NewSize(10, 10) }
func (r *pickRenderer) Objects() []core.CanvasObject { return []core.CanvasObject{r.now} }
func (r *pickRenderer) Refresh()                     { r.pick(*r.second) }

// pickWidget is a widget as an app writes one, and pickInternal is one of
// Bellui's own, which has a different base.
type pickWidget struct {
	widget.BaseWidget
	one, two core.CanvasObject
	second   bool
}

func (w *pickWidget) CreateRenderer() core.WidgetRenderer {
	return newPickRenderer(w.one, w.two, &w.second)
}

type pickInternal struct {
	internalwidget.Base
	one, two core.CanvasObject
	second   bool
}

func (w *pickInternal) CreateRenderer() core.WidgetRenderer {
	return newPickRenderer(w.one, w.two, &w.second)
}

// TestTreeSeesWhatLayoutAndRefreshChange pins that the tree hears of children
// that a renderer changes in Layout or Refresh with no call of its own, for
// both widget bases.
func TestTreeSeesWhatLayoutAndRefreshChange(t *testing.T) {
	one, two := canvas.NewRectangle(color.Black), canvas.NewRectangle(color.White)
	app := &pickWidget{one: one, two: two}
	app.ExtendBaseWidget(app)
	own := &pickInternal{one: one, two: two}
	own.ExtendBaseWidget(own)
	for name, w := range map[string]struct {
		core.Widget
		second *bool
	}{"an app's widget": {app, &app.second}, "Bellui's own": {own, &own.second}} {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			cache.Renderer(w.Widget)
			w.Resize(geo.NewSize(50, 50))
			require.Same(t, w.Widget, tree.Parent(one))

			w.Resize(geo.NewSize(200, 50))
			assert.Same(t, w.Widget, tree.Parent(two), "after Layout")
			assert.Nil(t, tree.Parent(one))

			w.Refresh() // second is not set
			assert.Same(t, w.Widget, tree.Parent(one), "after Refresh")
			assert.Nil(t, tree.Parent(two))
			cache.DestroyRenderer(w.Widget)
		})
	}
}

// baseWidget's renderer is one of Bellui's own, on the internal base.
type baseWidget struct {
	internalwidget.Base
	child core.CanvasObject
	r     *baseRenderer
}

type baseRenderer struct{ internalwidget.BaseRenderer }

func (r *baseRenderer) Layout(geo.Size)   {}
func (r *baseRenderer) MinSize() geo.Size { return geo.NewSize(10, 10) }
func (r *baseRenderer) Refresh()          {}

func (w *baseWidget) CreateRenderer() core.WidgetRenderer {
	w.r = &baseRenderer{internalwidget.NewBaseRenderer([]core.CanvasObject{w.child})}
	return w.r
}

func newBaseWidget(child core.CanvasObject) *baseWidget {
	w := &baseWidget{child: child}
	w.ExtendBaseWidget(w)
	cache.Renderer(w)
	return w
}

// TestTreeSeesTheInternalBaseRenderersChange is SetObjects outside Refresh, on
// the renderer base that Bellui's own widgets share.
func TestTreeSeesTheInternalBaseRenderersChange(t *testing.T) {
	test.NewTempApp(t)
	one, two := canvas.NewRectangle(color.Black), canvas.NewRectangle(color.White)
	w := newBaseWidget(one)
	require.Same(t, w, tree.Parent(one))
	w.r.SetObjects([]core.CanvasObject{two})
	assert.Same(t, w, tree.Parent(two))
	assert.Nil(t, tree.Parent(one))
}

// TestTreeForgetsARenderersChildren pins that a widget has no children in the
// tree once its renderer is gone, whichever way it went.
func TestTreeForgetsARenderersChildren(t *testing.T) {
	for name, drop := range map[string]func(*testing.T, core.Widget){
		"destroyed": func(_ *testing.T, w core.Widget) { cache.DestroyRenderer(w) },
		"left its canvas": func(_ *testing.T, w core.Widget) {
			c := test.NewCanvas()
			tree.SetRoot(w, c)
			tree.Settle()
			tree.ClearRoot(w, c)
			tree.Settle()
		},
		"its canvas closed": func(_ *testing.T, w core.Widget) {
			c := test.NewCanvas()
			c.SetContent(w)
			cache.CleanCanvas(c)
		},
	} {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			child := canvas.NewRectangle(color.Black)
			w := newBaseWidget(child)
			require.Same(t, w, tree.Parent(child))
			drop(t, w)
			_, has := cache.CachedRenderer(w)
			require.False(t, has, "its renderer is gone")
			assert.Nil(t, tree.Parent(child))
		})
	}
}

// quietWidget's renderer changes its children where nothing hears of it.
type quietWidget struct {
	widget.BaseWidget
	child core.CanvasObject
}

func (w *quietWidget) CreateRenderer() core.WidgetRenderer { return &quietRenderer{w} }

type quietRenderer struct{ w *quietWidget }

func (r *quietRenderer) Destroy()                     {}
func (r *quietRenderer) Layout(geo.Size)              {}
func (r *quietRenderer) MinSize() geo.Size            { return geo.NewSize(10, 10) }
func (r *quietRenderer) Objects() []core.CanvasObject { return []core.CanvasObject{r.w.child} }
func (r *quietRenderer) Refresh()                     {}

// TestWalkFindsAnUnannouncedChange pins what a walk does about a change of
// children that nothing announced: with the race detector, or the debug or ci
// tag, it panics, and otherwise it puts the tree right.
func TestWalkFindsAnUnannouncedChange(t *testing.T) {
	test.NewTempApp(t)
	w := &quietWidget{child: canvas.NewRectangle(color.Black)}
	w.ExtendBaseWidget(w)
	c := walkedCanvas(container.NewVBox(w))

	next := canvas.NewRectangle(color.White)
	w.child = next // and no Refresh
	defer func() {
		if r := recover(); r != nil {
			assert.Contains(t, fmt.Sprint(r), "its children changed and nothing said so")
			w.Refresh() // announce it, for the tests after this one
			return
		}
		assert.Equal(t, core.Canvas(c.impl), tree.Canvas(next))
	}()
	treeFrame(c)
}

// greedyWidget's renderer moves a child out of another container, or
// puts one in, when it is asked what it holds.
type greedyWidget struct {
	widget.BaseWidget
	objects func() []core.CanvasObject
}

func (w *greedyWidget) CreateRenderer() core.WidgetRenderer { return &greedyRenderer{w: w} }

type greedyRenderer struct {
	quietRenderer
	w *greedyWidget
}

func (r *greedyRenderer) Objects() []core.CanvasObject { return r.w.objects() }

// TestObjectsThatWritesIsReported pins the rule for a renderer's Objects: it
// only reads (#2163).
func TestObjectsThatWritesIsReported(t *testing.T) {
	if !own.Enabled {
		t.Skip("this build does not check")
	}
	test.NewTempApp(t)
	text := canvas.NewText("moves", color.Black)
	from := bellui.NewContainer(nil, text)
	to := bellui.NewContainer(nil)
	for name, tc := range map[string]struct {
		objects func() []core.CanvasObject
		wrong   bool
	}{
		"moves a child": {func() []core.CanvasObject {
			from.RemoveAll()
			return []core.CanvasObject{from, to}
		}, true},
		"sets the children of another": {func() []core.CanvasObject {
			from.SetObjects(text)
			return []core.CanvasObject{from, to}
		}, true},
		"refreshes one": {func() []core.CanvasObject {
			from.Refresh()
			return []core.CanvasObject{from, to}
		}, true},
		"makes one": {func() []core.CanvasObject {
			c := bellui.NewContainer(nil)
			c.Add(canvas.NewRectangle(color.Black))
			return []core.CanvasObject{c}
		}, false},
		"reads": {func() []core.CanvasObject { return []core.CanvasObject{from, to} }, false},
	} {
		t.Run(name, func(t *testing.T) {
			placed := bellui.NewContainer(nil, from, to)
			require.Same(t, placed, tree.Parent(from))
			w := &greedyWidget{objects: tc.objects}
			w.ExtendBaseWidget(w)
			r := &greedyRenderer{w: w}
			if !tc.wrong {
				assert.NotPanics(t, func() { tree.Objects(w, r) })
				return
			}
			assert.PanicsWithValue(t, "bellui: the renderer of a *common.greedyWidget changes or refreshes a "+
				"*bellui.Container in Objects, which may only read: do it in Refresh or Layout",
				func() { tree.Objects(w, r) })
		})
	}
}

// TestObjectsMayAskWhileAChangeWaits pins that a renderer whose Objects leaves
// out what is hidden, or asks another size or place, is no writer, though what
// holds the widget waits to be brought up to date (#2162).
func TestObjectsMayAskWhileAChangeWaits(t *testing.T) {
	test.NewTempApp(t)
	child := widget.NewLabel("child")
	w := &greedyWidget{objects: func() []core.CanvasObject {
		_, _ = child.Size(), child.Position()
		if !child.Visible() {
			return nil
		}
		return []core.CanvasObject{child}
	}}
	w.ExtendBaseWidget(w)
	box := container.NewVBox(w)
	c := walkedCanvas(container.NewVBox(box))
	treeFrame(c)
	for name, ask := range map[string]func(){
		"a size":  func() { w.Size() },
		"a frame": func() { treeFrame(c) },
		"another": func() { box.Add(widget.NewLabel("more")); child.Visible() },
	} {
		box.Refresh()
		tree.Mark(w)
		assert.NotPanics(t, ask, name)
	}
}

// TestTreeLetsGoOfAReplacedScreen pins that an object the app keeps from a
// screen does not keep the rest of the screen, whatever replaced it.
func TestTreeLetsGoOfAReplacedScreen(t *testing.T) {
	for name, next := range map[string]core.CanvasObject{"another screen": widget.NewLabel("next"), "nothing": nil} {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			kept := widget.NewLabel("kept")
			big := canvas.NewRectangle(color.Black)
			gone := weak.Make(big)
			c := walkedCanvas(container.NewVBox(container.NewVBox(kept), big))
			big = nil

			showInTree(c, next)
			treeFrame(c)
			treeFrame(c)
			runtime.GC()
			runtime.GC()
			assert.Nil(t, tree.Parent(kept), "the kept label holds its old screen")
			assert.Nil(t, gone.Value(), "something holds the old screen")
			runtime.KeepAlive(kept)
			runtime.KeepAlive(c)
		})
	}
}

// TestTreeLetsGoWithNoFrames pins that what an app drops is let go of while
// nothing draws, as when a phone app is in the background.
func TestTreeLetsGoWithNoFrames(t *testing.T) {
	const n = 5000
	newRow := func() core.CanvasObject { return container.NewVBox(canvas.NewText("row", color.Black)) }
	for name, change := range map[string]func(box *bellui.Container, row core.CanvasObject){
		"rows come and go": func(box *bellui.Container, row core.CanvasObject) {
			box.Add(row)
			box.Remove(row)
		},
		"and are asked about": func(box *bellui.Container, row core.CanvasObject) {
			box.Add(row)
			tree.Canvas(row)
			box.Remove(row)
			tree.Canvas(row)
		},
		"never shown": func(_ *bellui.Container, row core.CanvasObject) {
			// No widget: the cache would keep its renderer, and it its parent.
			container.NewVBox(row).MinSize()
		},
	} {
		t.Run(name, func(t *testing.T) {
			test.NewTempApp(t)
			box := container.NewVBox()
			c := walkedCanvas(box)
			treeFrame(c)
			rows := make([]weak.Pointer[bellui.Container], n)
			for i := range rows {
				row := newRow()
				rows[i] = weak.Make(row.(*bellui.Container))
				change(box, row)
			}
			runtime.GC()
			runtime.GC()
			held := 0
			for _, r := range rows {
				if r.Value() != nil {
					held++
				}
			}
			assert.Less(t, held, n/2, "dropped rows still held")
			runtime.KeepAlive(c)
		})
	}
}

// TestTreeTakesBackWhatLeft pins that a screen put back is all in the tree
// again, though its links were cut when it left. The second case moved out of
// the canvas under a box no canvas had taken yet.
func TestTreeTakesBackWhatLeft(t *testing.T) {
	test.NewTempApp(t)
	deep := widget.NewLabel("deep")
	part := container.NewVBox(container.NewVBox(deep))
	screen := container.NewVBox(part)
	c := walkedCanvas(screen)
	in := func(o core.CanvasObject) bool { return tree.Canvas(o) == core.Canvas(c.impl) }

	showInTree(c, widget.NewLabel("next"))
	treeFrame(c)
	require.Nil(t, tree.Canvas(deep))
	showInTree(c, screen)
	assert.True(t, in(deep), "the screen is back")
	treeFrame(c)

	screen.Remove(part)
	box := container.NewVBox(part)
	treeFrame(c)
	require.Nil(t, tree.Canvas(deep))
	screen.Add(box)
	assert.True(t, in(deep), "its new box was put on the canvas")
}

// TestTreeWithTwoParentsListing pins which parent counts when a dropped one
// still lists an object: refreshing it does not take the object back.
func TestTreeWithTwoParentsListing(t *testing.T) {
	test.NewTempApp(t)
	row := widget.NewLabel("row")
	old := container.NewVBox(row)
	c := walkedCanvas(old)

	next := container.NewVBox(row)
	showInTree(c, next)
	require.Same(t, next, tree.Parent(row))
	tree.Mark(old)
	assert.Same(t, next, tree.Parent(row), "the dropped screen took its row back")

	// Built, but not shown yet, when the screen that has the row is refreshed.
	later := container.NewVBox(row)
	require.Same(t, later, tree.Parent(row))
	tree.Mark(next)
	require.Same(t, next, tree.Parent(row))
	showInTree(c, later)
	treeFrame(c) // panics under the ci tag if this counts as unannounced
	assert.Same(t, later, tree.Parent(row))
	assert.Equal(t, core.Canvas(c.impl), tree.Canvas(row))
}

// TestTreeGivesBackWhatItLent pins that an object is not lost when a widget is
// synced in the middle of its refresh, while it still lists what it has already
// handed to another.
func TestTreeGivesBackWhatItLent(t *testing.T) {
	test.NewTempApp(t)
	row := widget.NewLabel("row")
	body, side := container.NewVBox(row), container.NewVBox()
	c := walkedCanvas(container.NewVBox(body, side))
	require.Same(t, body, tree.Parent(row))

	side.Add(row)
	require.Same(t, side, tree.Parent(row))
	tree.Mark(body) // it still lists the row
	tree.Flush()
	body.Remove(row)
	assert.Same(t, side, tree.Parent(row), "the row is lost, and the side box shows it")
	assert.Equal(t, core.Canvas(c.impl), tree.Canvas(row))
}

// TestTreeForgetsWhoHadIt pins that an object that moved does not keep the
// place it came from in memory.
func TestTreeForgetsWhoHadIt(t *testing.T) {
	test.NewTempApp(t)
	row := canvas.NewRectangle(color.Black)
	old, next := container.NewVBox(row), container.NewVBox()
	gone := weak.Make(old)
	screen := container.NewVBox(old, next)
	c := walkedCanvas(screen)

	next.Add(row)
	tree.Flush() // both list it
	old.Remove(row)
	screen.Remove(old)
	old = nil
	treeFrame(c)
	treeFrame(c)
	runtime.GC()
	runtime.GC()
	assert.Nil(t, gone.Value(), "the row holds the box it left")
	runtime.KeepAlive(row)
	runtime.KeepAlive(c)
}

// TestTreeRoots pins which canvas an object at the top of one is on.
func TestTreeRoots(t *testing.T) {
	test.NewTempApp(t)
	c, d := walkedCanvas(widget.NewLabel("c")), walkedCanvas(widget.NewLabel("d"))
	on := func(o core.CanvasObject) core.Canvas { return tree.Canvas(o) }

	inside := widget.NewLabel("inside")
	overlay := container.NewVBox(inside)
	c.Overlays().Add(overlay)
	assert.Equal(t, core.Canvas(c.impl), on(inside), "an overlay")
	c.Overlays().Remove(overlay)
	assert.Nil(t, on(inside), "a removed overlay")

	menu := container.NewVBox(widget.NewLabel("menu"))
	c.SetMenuTreeAndFocusMgr(menu)
	assert.Equal(t, core.Canvas(c.impl), on(menu), "a menu")
	c.SetMenuTreeAndFocusMgr(nil)
	assert.Nil(t, on(menu), "a removed menu")

	// Shown by d before c lets go of it: c must not take it off d.
	showInTree(c, overlay)
	showInTree(d, overlay)
	showInTree(c, widget.NewLabel("next"))
	assert.Equal(t, core.Canvas(d.impl), on(inside), "moved to another window")

	// A container nobody shows still lists it.
	dead := container.NewVBox(overlay)
	require.Same(t, dead, tree.Parent(overlay))
	assert.Equal(t, core.Canvas(d.impl), on(overlay), "the canvas shows it")
}

// TestTreeMatchesTheObjects changes random things, asks about every object
// after each, and compares with an answer worked out from the containers.
func TestTreeMatchesTheObjects(t *testing.T) {
	test.NewTempApp(t)
	for seed := range int64(20) {
		rnd := rand.New(rand.NewSource(seed))
		c := walkedCanvas(container.NewWithoutLayout())
		boxes := make([]*bellui.Container, 12)
		for i := range boxes {
			boxes[i] = container.NewWithoutLayout()
		}
		parent := map[core.CanvasObject]*bellui.Container{}
		var shown core.CanvasObject
		above := func(o, maybe core.CanvasObject) bool { // whether maybe is o or over it
			for {
				if o == maybe {
					return true
				}
				p := parent[o]
				if p == nil {
					return false
				}
				o = p
			}
		}
		for step := range 200 {
			b := boxes[rnd.Intn(len(boxes))]
			switch rnd.Intn(5) {
			case 0, 1:
				to := boxes[rnd.Intn(len(boxes))]
				if above(to, b) || shown == core.CanvasObject(b) {
					continue
				}
				if p := parent[b]; p != nil {
					p.Remove(b)
				}
				to.Add(b)
				parent[b] = to
			case 2:
				if p := parent[b]; p != nil {
					p.Remove(b)
					delete(parent, b)
				}
			case 3:
				if parent[b] == nil {
					showInTree(c, b)
					shown = b
				}
			case 4:
				treeFrame(c)
			}
			for i, o := range boxes {
				var want core.Canvas
				if shown != nil && above(o, shown) {
					want = c.impl
				}
				require.Equal(t, want, tree.Canvas(o), "seed %d step %d box %d", seed, step, i)
				if want != nil && parent[o] != nil {
					require.Same(t, parent[o], tree.Parent(o), "seed %d step %d box %d", seed, step, i)
				}
			}
		}
	}
}
