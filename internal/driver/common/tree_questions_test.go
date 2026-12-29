package common

import (
	"image/color"
	"testing"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// themed is a widget that counts its refreshes and notes the theme each used.
type themed struct {
	widget.BaseWidget
	refreshes int
	last      bellui.Theme
}

func newThemed() *themed {
	w := &themed{}
	w.ExtendBaseWidget(w)
	return w
}

func (w *themed) CreateRenderer() core.WidgetRenderer {
	w.last = w.Theme()
	return &themedRenderer{widget.NewSimpleRenderer(canvas.NewRectangle(color.Black)), w}
}

type themedRenderer struct {
	core.WidgetRenderer
	w *themed
}

func (r *themedRenderer) Refresh() {
	r.w.refreshes++
	r.w.last = r.w.Theme()
	canvas.Refresh(r.w)
}

// TestVisibilityRightAfterAChange pins that what is in sight is known at once
// after a hide, a show, a removal and an addition, with no frame in between
// (#1061, #1069).
func TestVisibilityRightAfterAChange(t *testing.T) {
	test.NewTempApp(t)
	deep := widget.NewLabel("deep")
	part := container.NewVBox(deep)
	screen := container.NewVBox(part)
	c := walkedCanvas(screen)
	require.True(t, c.InSight(deep))

	part.Hide()
	assert.False(t, c.InSight(deep), "under a hidden box")
	added := widget.NewLabel("added")
	part.Add(added)
	assert.False(t, c.InSight(added), "added under a hidden box")
	part.Show()
	assert.True(t, c.InSight(deep), "shown again")
	assert.True(t, c.InSight(added), "shown with the box it was added to")
	screen.Remove(part)
	assert.False(t, c.InSight(deep), "removed")
	screen.Add(part)
	assert.True(t, c.InSight(deep), "added back")
}

// TestThemeRightAfterAChange pins that a widget that moves into, between and
// out of overrides has the theme of where it is at once, and is refreshed for
// it by the next frame, once.
func TestThemeRightAfterAChange(t *testing.T) {
	test.NewTempApp(t)
	one, two := test.NewTheme(), test.NewTheme()
	w := newThemed()
	plain, inOne, inTwo := container.NewVBox(w), container.NewVBox(), container.NewVBox()
	c := walkedCanvas(container.NewVBox(plain,
		container.NewThemeOverride(inOne, one), container.NewThemeOverride(inTwo, two)))
	treeFrame(c)
	app := w.Theme()

	from := plain
	for i, to := range []*bellui.Container{inOne, inTwo, plain} {
		before := w.Theme()
		from.Remove(w)
		to.Add(w)
		from = to
		got := w.Theme()
		assert.NotEqual(t, before, got, "step %d: the theme of the box it left", i)
		assert.Equal(t, to == plain, got == app, "step %d", i)
		w.refreshes = 0
		treeFrame(c)
		assert.Equal(t, 1, w.refreshes, "step %d: refreshes at the next frame", i)
		assert.Equal(t, got, w.last, "step %d: it was refreshed with another theme", i)
		w.refreshes = 0
		treeFrame(c)
		assert.Zero(t, w.refreshes, "step %d: and again with nothing changed", i)
	}
}

// TestARefreshedOverrideIsNotRefreshedAgain pins that what an override's own
// refresh brought to its new theme is left alone by the next frame.
func TestARefreshedOverrideIsNotRefreshedAgain(t *testing.T) {
	test.NewTempApp(t)
	w := newThemed()
	over := container.NewThemeOverride(container.NewVBox(w), test.NewTheme())
	plain := container.NewVBox()
	c := walkedCanvas(container.NewVBox(over, plain))
	treeFrame(c)

	w.refreshes = 0
	over.SetContentTheme(test.NewTheme())
	over.Refresh()
	tree.CatchUpAll()
	require.Equal(t, 1, w.refreshes, "the override refreshes what it holds")
	require.Equal(t, w.Theme(), w.last)
	treeFrame(c)
	assert.Equal(t, 1, w.refreshes, "and the next frame did it again")

	// The same when it was measured in its new place before that.
	over.Content().(*bellui.Container).Remove(w)
	plain.Add(w)
	require.NotEqual(t, w.last, w.Theme())
	w.refreshes = 0
	w.Refresh()
	treeFrame(c)
	assert.Equal(t, 1, w.refreshes, "refreshed in its new place, and again by the next frame")
}

// TestARefreshWhileAwayIsNotLost pins that a widget changed while it is on no
// canvas is refreshed when it comes back, and one that was not is left alone
// (#864).
func TestARefreshWhileAwayIsNotLost(t *testing.T) {
	test.NewTempApp(t)
	w, still := newThemed(), newThemed()
	box := container.NewVBox(w, still)
	c := walkedCanvas(box)
	treeFrame(c)

	box.Remove(w)
	box.Remove(still)
	treeFrame(c)
	w.Refresh()
	box.Add(w)
	box.Add(still)
	w.refreshes, still.refreshes = 0, 0
	treeFrame(c)
	assert.Equal(t, 1, w.refreshes, "refreshed while away")
	assert.Zero(t, still.refreshes, "nothing happened to it")
}

// bareBox is an object built on none of Bellui's bases, so it carries no node.
type bareBox struct {
	pos    geo.Position
	size   geo.Size
	hidden bool
	child  core.CanvasObject
}

func (b *bareBox) MinSize() geo.Size { return geo.NewSize(10, 10) }

func (b *bareBox) HeightForWidth(float32) float32      { return b.MinSize().Height }
func (b *bareBox) Move(p geo.Position)                 { b.pos = p }
func (b *bareBox) Position() geo.Position              { return b.pos }
func (b *bareBox) Resize(s geo.Size)                   { b.size = s; b.child.Resize(s) }
func (b *bareBox) Size() geo.Size                      { return b.size }
func (b *bareBox) Hide()                               { b.hidden = true }
func (b *bareBox) Show()                               { b.hidden = false }
func (b *bareBox) Visible() bool                       { return !b.hidden }
func (b *bareBox) Refresh()                            {}
func (b *bareBox) CreateRenderer() core.WidgetRenderer { return widget.NewSimpleRenderer(b.child) }

// TestObjectsWithNoNode pins that an object built on none of Bellui's bases has
// a place while it is on a canvas, with what it holds, and is let go of after.
func TestObjectsWithNoNode(t *testing.T) {
	test.NewTempApp(t)
	child := widget.NewLabel("child")
	bare := &bareBox{child: child}
	box := container.NewVBox(bare)
	c := walkedCanvas(box)
	treeFrame(c)
	assert.Equal(t, core.Canvas(c.impl), cache.GetCanvasForObject(bare))
	assert.Equal(t, core.Canvas(c.impl), cache.GetCanvasForObject(child))
	assert.True(t, c.InSight(child))
	bare.Hide()
	assert.False(t, c.InSight(child), "under a hidden object")
	bare.Show()

	box.Remove(bare)
	assert.Nil(t, cache.GetCanvasForObject(child), "removed")
	treeFrame(c)
	assert.Nil(t, tree.Of(bare), "the tree still holds it")
	box.Add(bare)
	treeFrame(c)
	assert.Equal(t, core.Canvas(c.impl), cache.GetCanvasForObject(child), "added back")
}
