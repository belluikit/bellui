package common

import (
	"fmt"
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/kids"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

// TestRefreshInUnselectedTabDrawsNoFrame is #1061 (player#389): an object on
// a tab that is not selected keeps refreshing on its own clock, and each
// refresh used to mark the window dirty, so the window drew frames nobody
// could see. Once a walk has seen the tab hidden, its objects' refreshes ask
// for no frame. Selecting the tab again does, and its objects are counted
// again. The test app routes no widget refresh to c, so the refreshes a
// widget would make are made on c.
func TestRefreshInUnselectedTabDrawsNoFrame(t *testing.T) {
	test.NewTempApp(t)
	glow := canvas.NewRectangle(color.White)
	label := widget.NewLabel("cover")
	tabs := container.NewAppTabs(
		container.NewTabItem("Player", container.NewStack(glow, label)),
		container.NewTabItem("Library", widget.NewLabel("songs")),
	)
	c := walkedCanvas(tabs)
	c.SetPainter(&recordingPainter{})

	c.CheckDirtyAndClear()
	c.Refresh(glow)
	require.True(t, c.IsDirty(), "a refresh on the selected tab must draw")
	c.FreeDirtyTextures()

	tabs.SelectIndex(1)
	c.Refresh(tabs)
	c.EnsureMinSize() // the walk of the next frame sees the tab hidden
	c.FreeDirtyTextures()
	c.CheckDirtyAndClear()

	for range 10 {
		c.Refresh(glow)
		c.Refresh(label)
	}
	assert.False(t, c.IsDirty(), "a refresh on an unselected tab asked for a frame")
	assert.Zero(t, c.FreeDirtyTextures(), "the mobile driver draws when this is above 0")

	tabs.SelectIndex(0)
	c.Refresh(tabs)
	assert.True(t, c.IsDirty(), "selecting the tab again must draw")
	c.EnsureMinSize()
	c.CheckDirtyAndClear()
	c.Refresh(glow)
	assert.True(t, c.IsDirty(), "a refresh on the tab selected again must draw")
}

// TestRefreshUnderHiddenContainer is the same for an ancestor's Hide and
// Show.
func TestRefreshUnderHiddenContainer(t *testing.T) {
	test.NewTempApp(t)
	glow := canvas.NewRectangle(color.White)
	inner := container.NewStack(glow)
	box := container.NewVBox(container.NewPadded(inner), widget.NewLabel("other"))
	c := walkedCanvas(box)
	c.SetPainter(&recordingPainter{})

	inner.Hide()
	c.Refresh(inner)
	c.EnsureMinSize()
	c.CheckDirtyAndClear()
	c.Refresh(glow)
	assert.False(t, c.IsDirty(), "a refresh under a hidden container asked for a frame")

	inner.Show()
	c.Refresh(inner)
	assert.True(t, c.IsDirty(), "showing the container must draw")
	c.CheckDirtyAndClear()
	c.Refresh(glow) // before any walk has placed it again
	assert.True(t, c.IsDirty(), "a refresh under the container shown again must draw")
}

// ownVisible is an app's widget that decides itself whether it shows, and says
// so with a refresh only.
type ownVisible struct {
	widget.Label
	away bool
}

func newOwnVisible() *ownVisible {
	l := &ownVisible{}
	l.ExtendBaseWidget(l)
	l.SetText("shown")
	l.Resize(geo.NewSize(80, 30))
	return l
}

func (l *ownVisible) Visible() bool { return !l.away && l.Label.Visible() }

// TestRefreshOfAWidgetThatDecidesItShows is the same for a widget with a Visible
// of its own, which asks for a frame without Show.
func TestRefreshOfAWidgetThatDecidesItShows(t *testing.T) {
	test.NewTempApp(t)
	l := newOwnVisible()
	l.away = true
	c := walkedCanvas(container.NewVBox(l, widget.NewLabel("other")))
	c.SetPainter(&recordingPainter{})
	c.CheckDirtyAndClear()

	l.away = false
	c.Refresh(l)
	assert.True(t, c.IsDirty())
}

// TestSetLayout_MakesRoom pins that another layout moves what is around the
// container too, in one frame and with no Refresh.
func TestSetLayout_MakesRoom(t *testing.T) {
	test.NewTempApp(t)
	block := func(h float32) *canvas.Rectangle {
		r := canvas.NewRectangle(color.White)
		r.SetMinSize(geo.NewSize(20, h))
		return r
	}
	stack := container.NewStack(block(20), block(30))
	below := block(10)
	c := walkedCanvas(container.NewVBox(stack, below))
	c.EnsureMinSize()
	y := below.Position().Y

	stack.SetLayout(layout.NewVBoxLayout())
	c.EnsureMinSize()
	assert.Equal(t, y+20+theme.Padding(), below.Position().Y)
	assert.Equal(t, 50+theme.Padding(), stack.Size().Height)
}

// TestHiddenTabShownAgainIsNotStale is #1061's second half: what an object
// on a hidden tab changed while it drew no frame is drawn when the tab is
// selected again, as the frame that selection asks for frees the textures
// refreshed in the meantime.
func TestHiddenTabShownAgainIsNotStale(t *testing.T) {
	test.NewTempApp(t)
	glow := canvas.NewRectangle(color.White)
	tabs := container.NewAppTabs(
		container.NewTabItem("Player", container.NewStack(glow)),
		container.NewTabItem("Library", widget.NewLabel("songs")),
	)
	c := walkedCanvas(tabs)
	p := &recordingPainter{}
	c.SetPainter(p)

	tabs.SelectIndex(1)
	c.Refresh(tabs)
	c.EnsureMinSize()
	c.FreeDirtyTextures()
	c.CheckDirtyAndClear()
	p.freed = nil

	glow.SetFillColor(color.Black)
	c.Refresh(glow)
	require.False(t, c.IsDirty())

	tabs.SelectIndex(0)
	c.Refresh(tabs)
	require.True(t, c.IsDirty())
	c.FreeDirtyTextures()
	assert.Contains(t, p.freed, glow, "the frame showing the tab drew the glow from its old texture")
	c.EnsureMinSize()
	_, ok := c.nodeMap.Load(glow)
	assert.True(t, ok, "the walk of the frame showing the tab did not place the glow")
}

// walkedCanvas is a canvas over content that a min-size pass has walked, as
// the first frame does.
func walkedCanvas(content core.CanvasObject) *Canvas {
	content.Resize(geo.NewSize(360, 200))
	c := &Canvas{}
	impl := &markingCanvas{sizedCanvas: sizedCanvas{Canvas: test.NewCanvas()}, c: c}
	impl.SetContent(content)
	c.Initialize(impl, func() {})
	c.SetContentTreeAndFocusMgr(content)
	c.EnsureMinSize()
	return c
}

// TestRefreshOfObjectSwappedBackDraws pins why only hidden objects count: a
// renderer that swaps a visible child out and back, refreshing only the child
// it shows, must draw. An object out of the tree is not known to be out of
// sight, as a new object refreshed before any walk places it is out of the
// tree too.
func TestRefreshOfObjectSwappedBackDraws(t *testing.T) {
	test.NewTempApp(t)
	a, b := canvas.NewRectangle(color.White), canvas.NewRectangle(color.Black)
	box := container.NewStack(a)
	c := walkedCanvas(container.NewVBox(box))
	c.SetPainter(&recordingPainter{})

	kids.Set(box, []core.CanvasObject{b})
	c.Refresh(box)
	c.EnsureMinSize()
	_, ok := c.nodeMap.Load(a)
	require.False(t, ok, "a left the tree")
	c.CheckDirtyAndClear()

	kids.Set(box, []core.CanvasObject{a})
	c.Refresh(a)
	assert.True(t, c.IsDirty(), "the refresh of a, shown again, asked for no frame")
}

// TestInSight is what bellui.IsOnScreen asks the drivers' canvases (#1061):
// on the canvas, and nothing above it hidden. A tab switch, and an ancestor's
// Hide or Show, count at once, before the next walk.
func TestInSight(t *testing.T) {
	test.NewTempApp(t)
	glow := canvas.NewRectangle(color.White)
	inner := container.NewStack(glow)
	tabs := container.NewAppTabs(
		container.NewTabItem("Player", container.NewVBox(inner)),
		container.NewTabItem("Library", widget.NewLabel("songs")),
	)
	c := walkedCanvas(tabs)
	assert.True(t, c.InSight(glow))
	assert.False(t, c.InSight(canvas.NewRectangle(color.White)), "an object on no canvas")

	tabs.SelectIndex(1)
	assert.False(t, c.InSight(glow), "out of sight on a tab not selected, before the next walk")
	c.Refresh(tabs)
	c.EnsureMinSize()
	assert.False(t, c.InSight(glow), "out of sight on a tab not selected")

	tabs.SelectIndex(0)
	c.Refresh(tabs)
	c.EnsureMinSize()
	assert.True(t, c.InSight(glow), "in sight on the tab selected again")

	inner.Hide()
	assert.False(t, c.InSight(glow), "out of sight under a container hidden, before the next walk")
	inner.Show()
	c.Refresh(inner)
	c.EnsureMinSize()
	assert.True(t, c.InSight(glow), "in sight under the container shown again")
}

// TestInSightOnReturnBeforeWalk is #1069: a tab selected again is in sight at
// once, before the walk of the frame that draws it. A consumer asks on its
// tick, which runs before that frame's walk, so if it read false there that
// frame drew what the tab showed when it was hidden.
func TestInSightOnReturnBeforeWalk(t *testing.T) {
	test.NewTempApp(t)
	glow := canvas.NewRectangle(color.White)
	inner := container.NewStack(glow)
	content := container.NewVBox(inner)
	tabs := container.NewAppTabs(
		container.NewTabItem("Player", content),
		container.NewTabItem("Library", widget.NewLabel("songs")),
	)
	outer := container.NewStack(tabs)
	c := walkedCanvas(outer)
	hideTab := func() {
		tabs.SelectIndex(1)
		c.Refresh(tabs)
		c.EnsureMinSize()
		_, placed := c.nodeMap.Load(glow)
		require.False(t, placed, "the walk did not take the tab out of the tree")
	}
	// tick is a consumer on its own clock: it applies its value only in sight.
	tick := func(value color.Color) {
		if c.InSight(glow) {
			glow.SetFillColor(value)
		}
	}

	hideTab()
	tick(color.Black)
	require.Equal(t, color.White, glow.FillColor(), "applied out of sight")
	tabs.SelectIndex(0)
	tick(color.Black) // the tick before the frame that draws the tab
	assert.Equal(t, color.Black, glow.FillColor(), "the first frame back draws the value from when the tab was hidden")
	c.Refresh(tabs)
	c.EnsureMinSize()
	assert.True(t, c.InSight(glow), "in sight after the walk")

	hideTab()
	inner.Hide()
	tabs.SelectIndex(0)
	assert.False(t, c.InSight(glow), "under a container hidden while the tab was")
	inner.Show()
	assert.True(t, c.InSight(glow), "under that container shown again")

	hideTab()
	outer.Hide()
	tabs.SelectIndex(0)
	assert.False(t, c.InSight(glow), "selected again under tabs hidden")
	outer.Show()
	c.Refresh(outer)
	c.EnsureMinSize()

	hideTab()
	kids.Set(inner, nil) // moved away while hidden
	tabs.SelectIndex(0)
	assert.False(t, c.InSight(glow), "taken out from under the tab while it was hidden")
	kids.Set(inner, []core.CanvasObject{glow})
	c.Refresh(tabs)
	c.EnsureMinSize()

	hideTab()
	tabs.Items()[0].Content = widget.NewLabel("other")
	tabs.Refresh() // as any change to a widget's fields needs
	content.Show() // shown, but no longer what the tab lists
	assert.False(t, c.InSight(glow), "shown, but no longer listed by the tabs")
}

// TestInSightShownBeforeWalk: the same for an ancestor's Hide and Show, which
// a walk skips rather than taking out of the tree.
func TestInSightShownBeforeWalk(t *testing.T) {
	test.NewTempApp(t)
	glow := canvas.NewRectangle(color.White)
	inner := container.NewStack(glow)
	c := walkedCanvas(container.NewVBox(container.NewPadded(inner)))

	inner.Hide()
	c.Refresh(inner)
	c.EnsureMinSize()
	require.False(t, c.InSight(glow))
	inner.Show()
	assert.True(t, c.InSight(glow), "shown, before the walk that places it")
}

// BenchmarkInSightOnReturn is what an IsOnScreen question costs between a
// tab's selection and the walk that places its content: the way up from the
// object, however much else the tab holds.
func BenchmarkInSightOnReturn(b *testing.B) {
	for _, rows := range []int{10, 100, 1000} {
		b.Run(fmt.Sprintf("rows=%d", rows), func(b *testing.B) {
			test.NewTempApp(b)
			box := container.NewVBox()
			for i := range rows {
				box.Add(widget.NewLabel(fmt.Sprintf("row %d", i)))
			}
			glow := canvas.NewRectangle(color.White)
			box.Add(glow)
			tabs := container.NewAppTabs(
				container.NewTabItem("Player", box),
				container.NewTabItem("Library", widget.NewLabel("songs")),
			)
			c := walkedCanvas(tabs)
			tabs.SelectIndex(1)
			c.Refresh(tabs)
			c.EnsureMinSize()
			tabs.SelectIndex(0)
			objects := 0
			driver.WalkCompleteObjectTree(box, func(core.CanvasObject, geo.Position, geo.Position, geo.Size) bool {
				objects++
				return false
			}, nil)
			b.ReportMetric(float64(objects), "objects")
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				if !c.InSight(glow) {
					b.Fatal("not in sight")
				}
			}
		})
	}
}
