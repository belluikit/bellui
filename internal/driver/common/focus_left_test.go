package common

import (
	"fmt"
	"image/color"
	"testing"

	uitree "github.com/belluikit/bellui/v2/internal/tree"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	intdriver "github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/kids"
	"github.com/belluikit/bellui/v2/internal/layoutgen"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

// TestDroppedFocusedPageLosesFocus is #1089: a focused entry on a page the app
// swaps out of a container, with no bellui.Release, loses the focus by the
// frame that shows the next page, so no key typed after reaches it. The
// frame's walk visits only the changed paths, as one after a container change
// does.
func TestDroppedFocusedPageLosesFocus(t *testing.T) {
	test.NewTempApp(t)
	c, slot, entry := pagedCanvas(t, &screenState{})
	require.Equal(t, entry, c.Focused(), "precondition: the entry is focused")
	unfocused := 0
	c.OnUnfocus = func() { unfocused++ }
	next := widget.NewLabel("next")
	idleFrame(c) // takes in the layout change making next made

	full := c.lastFullMinSize
	setPage(c, slot, next)
	idleFrame(c)
	require.Equal(t, full, c.lastFullMinSize, "precondition: the frame walks only changed paths")

	assert.Nil(t, c.Focused(), "the dropped entry kept the focus")
	assert.Equal(t, 1, unfocused, "OnUnfocus was not called once")
}

// TestDroppedFocusedPageLosesFocusOnFullWalk: a full walk unfocuses it too.
func TestDroppedFocusedPageLosesFocusOnFullWalk(t *testing.T) {
	test.NewTempApp(t)
	c, slot, _ := pagedCanvas(t, &screenState{})

	kids.Set(slot, []core.CanvasObject{widget.NewLabel("next")}) // with no refresh
	c.minSizeFull.Store(true)
	idleFrame(c)

	assert.Nil(t, c.Focused(), "the dropped entry kept the focus")
}

// TestMovedFocusedObjectKeepsFocus: an object moved to another container in
// the trees is still shown, and keeps the focus, although the walk dropped its
// old node.
func TestMovedFocusedObjectKeepsFocus(t *testing.T) {
	test.NewTempApp(t)
	entry := widget.NewEntry()
	from := container.NewVBox(widget.NewLabel("a"), entry)
	to := container.NewVBox(widget.NewLabel("b"))
	c := walkedCanvas(container.NewHBox(from, to))
	c.Focus(entry)
	idleFrame(c)

	full := c.lastFullMinSize
	from.Remove(entry)
	to.Add(entry)
	c.Refresh(from)
	c.Refresh(to)
	idleFrame(c)
	require.Equal(t, full, c.lastFullMinSize, "precondition: the frame walks only changed paths")

	assert.Equal(t, entry, c.Focused(), "the moved entry lost the focus")
}

// TestObjectFocusedBeforeAWalkKeepsFocus: an object the app added and focused
// before a walk placed it is out of the node map too. A walk of changed paths
// that drops another object's node must not unfocus it. The object shows
// nothing new when focused, as an Entry's cursor does, which would make the
// frame a full walk.
func TestObjectFocusedBeforeAWalkKeepsFocus(t *testing.T) {
	test.NewTempApp(t)
	gone := widget.NewLabel("gone")
	box := container.NewVBox(gone)
	other := container.NewVBox()
	c := walkedCanvas(container.NewHBox(box, other))
	field := newPlainFocusable()
	idleFrame(c)

	full := c.lastFullMinSize
	kids.Set(other, append(other.Objects(), field)) // not refreshed: no walk visits it yet
	c.Focus(field)
	box.Remove(gone)
	c.Refresh(box)
	idleFrame(c)
	require.Equal(t, full, c.lastFullMinSize, "precondition: the frame walks only changed paths")

	assert.Equal(t, field, c.Focused(), "an object no walk had placed yet lost the focus")
}

// plainFocusable is a focusable widget that changes nothing when focused.
type plainFocusable struct{ widget.BaseWidget }

func newPlainFocusable() *plainFocusable {
	f := &plainFocusable{}
	f.ExtendBaseWidget(f)
	return f
}

func (f *plainFocusable) CreateRenderer() core.WidgetRenderer {
	return widget.NewSimpleRenderer(canvas.NewRectangle(color.Black))
}
func (f *plainFocusable) FocusGained()             {}
func (f *plainFocusable) FocusLost()               {}
func (f *plainFocusable) TypedRune(rune)           {}
func (f *plainFocusable) TypedKey(*event.KeyEvent) {}

// TestHiddenFocusedObjectKeepsFocus: hiding the focused object leaves it in
// the trees, and the focus where it was, as before #1089.
func TestHiddenFocusedObjectKeepsFocus(t *testing.T) {
	test.NewTempApp(t)
	entry := widget.NewEntry()
	box := container.NewVBox(widget.NewLabel("a"), entry)
	c := walkedCanvas(box)
	c.Focus(entry)
	idleFrame(c)

	entry.Hide()
	c.Refresh(box)
	idleFrame(c)

	assert.Equal(t, entry, c.Focused(), "hiding the entry took its focus")
}

// TestListRowScrolledAwayLosesFocus pins the owner's decision on #1089: a
// focused row a List scrolls fully out of view leaves the trees, so it loses
// the focus, and does not get it back when it scrolls in again. The list
// recycles the row's widget for another item, which a kept focus would type
// into. Keeping it would need the List to hold its focused row out of the
// pool. Selecting another tab still keeps it, as the row stays in the trees.
//
// It holds for both kinds of frame after the scroll (scrollFrame). Which one a
// frame is used to depend on the row pool, so the test failed about once in
// 3,600 runs under load, whenever the pool handed back a used row (#1175).
func TestListRowScrolledAwayLosesFocus(t *testing.T) {
	for _, partial := range []bool{true, false} {
		t.Run(walkName(partial), func(t *testing.T) {
			test.NewTempApp(t)
			var made []*widget.Entry
			list := widget.NewList(func() int { return 200 },
				func() core.CanvasObject { e := widget.NewEntry(); made = append(made, e); return e },
				func(widget.ListItemID, core.CanvasObject) {})
			tabs := container.NewAppTabs(container.NewTabItem("L", list), container.NewTabItem("O", widget.NewLabel("o")))
			c := walkedCanvas(tabs)
			idleFrame(c)
			row := placedEntry(c, made)
			require.NotNil(t, row, "precondition: a placed row")
			c.Focus(row)
			idleFrame(c)

			tabs.SelectIndex(1)
			c.Refresh(tabs)
			idleFrame(c)
			assert.Equal(t, row, c.Focused(), "selecting another tab took the row's focus")
			tabs.SelectIndex(0)
			c.Refresh(tabs)
			idleFrame(c)

			list.ScrollToBottom()
			scrollFrame(t, c, partial)
			assert.Nil(t, c.Focused(), "the row scrolled away kept the focus")
			assertPlacedAsShown(t, c, list, made)
			list.ScrollToTop()
			scrollFrame(t, c, partial)
			assert.Nil(t, c.Focused(), "the row got the focus back")
			assertPlacedAsShown(t, c, list, made)
		})
	}
}

// TestGridWrapItemScrolledAwayLosesFocus: a GridWrap replaces its children
// the way a List does, and the same holds (#1175).
func TestGridWrapItemScrolledAwayLosesFocus(t *testing.T) {
	for _, partial := range []bool{true, false} {
		t.Run(walkName(partial), func(t *testing.T) {
			test.NewTempApp(t)
			var made []*widget.Entry
			grid := widget.NewGridWrap(func() int { return 600 },
				func() core.CanvasObject { e := widget.NewEntry(); made = append(made, e); return e },
				func(widget.GridWrapItemID, core.CanvasObject) {})
			c := walkedCanvas(grid)
			idleFrame(c)
			item := placedEntry(c, made)
			require.NotNil(t, item, "precondition: a placed item")
			c.Focus(item)
			idleFrame(c)

			grid.ScrollToBottom()
			scrollFrame(t, c, partial)
			assert.Nil(t, c.Focused(), "the item scrolled away kept the focus")
			assertPlacedAsShown(t, c, grid, made)
		})
	}
}

func walkName(partial bool) string {
	if partial {
		return "walk of changed paths"
	}
	return "full walk"
}

// scrollFrame runs the frame after a scroll as a walk of changed paths
// (partial), or as a full walk. A real frame is a full walk when something was
// shown or hidden since the last one. A fresh row's renderer hides objects as
// it is built; a row reused from the pool does not. So which kind the frame is
// depends on the pool.
func scrollFrame(t *testing.T, c *Canvas, partial bool) {
	t.Helper()
	uitree.CatchUpAll()
	full := c.lastFullMinSize
	if partial {
		c.measuredEpoch = layoutgen.Epoch() // as if the rows shown came from the pool
	} else {
		c.minSizeFull.Store(true)
	}
	idleFrame(c)
	if partial {
		require.Equal(t, full, c.lastFullMinSize, "precondition: the frame walks only changed paths")
	}
}

// placedEntry returns the first of made a walk placed: not the template entry
// a collection measures with.
func placedEntry(c *Canvas, made []*widget.Entry) *widget.Entry {
	for _, e := range made {
		if _, ok := c.nodeMap.Load(core.CanvasObject(e)); ok {
			return e
		}
	}
	return nil
}

// assertPlacedAsShown checks that the canvas has a node for each of made the
// collection shows, and none for the others.
func assertPlacedAsShown(t *testing.T, c *Canvas, collection core.CanvasObject, made []*widget.Entry) {
	t.Helper()
	shown := map[core.CanvasObject]bool{}
	intdriver.WalkVisibleObjectTree(collection, func(o core.CanvasObject, _, _ geo.Position, _ geo.Size) bool {
		shown[o] = true
		return false
	}, nil)
	placed, stale := 0, 0
	for _, e := range made {
		_, ok := c.nodeMap.Load(core.CanvasObject(e))
		switch {
		case shown[e] && ok:
			placed++
		case shown[e]:
			t.Errorf("a shown entry has no node")
		case ok:
			stale++
		}
	}
	assert.Zero(t, stale, "entries the collection no longer shows kept their nodes")
	assert.NotZero(t, placed, "precondition: the collection shows entries")
}

// TestTableCellScrolledAwayLosesFocus: a Table recycles its cells, and the
// same holds (#1175).
func TestTableCellScrolledAwayLosesFocus(t *testing.T) {
	for _, partial := range []bool{true, false} {
		t.Run(walkName(partial), func(t *testing.T) {
			test.NewTempApp(t)
			var made []*widget.Entry
			table := widget.NewTable(func() (int, int) { return 300, 2 },
				func() core.CanvasObject { e := widget.NewEntry(); made = append(made, e); return e },
				func(widget.TableCellID, core.CanvasObject) {})
			c := walkedCanvas(table)
			idleFrame(c)
			cell := placedEntry(c, made)
			require.NotNil(t, cell, "precondition: a placed cell")
			c.Focus(cell)
			idleFrame(c)

			table.ScrollToBottom()
			scrollFrame(t, c, partial)
			assert.Nil(t, c.Focused(), "the cell scrolled away kept the focus")
			assertPlacedAsShown(t, c, table, made)
		})
	}
}

// TestTreeNodeScrolledAwayLosesFocus: a Tree recycles its nodes, and the same
// holds (#1175).
func TestTreeNodeScrolledAwayLosesFocus(t *testing.T) {
	for _, partial := range []bool{true, false} {
		t.Run(walkName(partial), func(t *testing.T) {
			test.NewTempApp(t)
			var made []*widget.Entry
			leaves := make([]widget.TreeNodeID, 300)
			for i := range leaves {
				leaves[i] = fmt.Sprint(i)
			}
			tree := widget.NewTree(
				func(id widget.TreeNodeID) []widget.TreeNodeID {
					if id == "" {
						return leaves
					}
					return nil
				},
				func(id widget.TreeNodeID) bool { return id == "" },
				func(bool) core.CanvasObject { e := widget.NewEntry(); made = append(made, e); return e },
				func(widget.TreeNodeID, bool, core.CanvasObject) {})
			c := walkedCanvas(tree)
			idleFrame(c)
			node := placedEntry(c, made)
			require.NotNil(t, node, "precondition: a placed node")
			c.Focus(node)
			idleFrame(c)

			tree.ScrollToBottom()
			scrollFrame(t, c, partial)
			assert.Nil(t, c.Focused(), "the node scrolled away kept the focus")
			assertPlacedAsShown(t, c, tree, made)
		})
	}
}

// FocusChain is what Tab visits: with a pop-up open, that is the pop-up's.
func TestFocusChain(t *testing.T) {
	test.NewTempApp(t)
	first, second, popped := widget.NewEntry(), widget.NewEntry(), widget.NewEntry()
	off := widget.NewEntry()
	off.Disable()
	c := walkedCanvas(container.NewVBox(first, off, second))
	assert.Equal(t, []event.Focusable{first, second}, c.FocusChain())

	c.Overlays().Add(popped)
	assert.Equal(t, []event.Focusable{popped}, c.FocusChain())
}
