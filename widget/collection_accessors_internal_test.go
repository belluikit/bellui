package widget

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/data/model"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
)

func entryRow() core.CanvasObject { return NewEntry() }
func labelRow() core.CanvasObject { return NewLabel("") }

// The objects of an old CreateX leave at once, and the focus with them: an
// entry in one would go on taking keys unseen.
func TestCollections_SetCreateLetsGoOfTheFocus(t *testing.T) {
	test.NewTempApp(t)
	list := NewList(func() int { return 3 }, entryRow, func(int, core.CanvasObject) {})
	grid := NewGridWrap(func() int { return 3 }, entryRow, func(int, core.CanvasObject) {})
	table := NewTableWithHeaders(func() (int, int) { return 3, 3 }, entryRow, func(TableCellID, core.CanvasObject) {})
	headers := NewTableWithHeaders(func() (int, int) { return 3, 3 }, labelRow, func(TableCellID, core.CanvasObject) {})
	headers.SetCreateHeader(entryRow)
	headers.SetUpdateHeader(func(TableCellID, core.CanvasObject) {})
	tree := NewTree(func(id string) []string {
		if id == "" {
			return []string{"a", "b"}
		}
		return nil
	}, func(id string) bool { return id == "" }, func(bool) core.CanvasObject { return NewEntry() }, func(string, bool, core.CanvasObject) {})
	view := NewTreeView()
	view.SetCreateNode(func(bool) core.CanvasObject { return NewEntry() })
	require.NoError(t, view.AddNode("", TreeViewNode{ID: "a"}))

	for name, tt := range map[string]struct {
		w   core.CanvasObject
		set func()
	}{
		"List":     {list, func() { list.SetCreateItem(labelRow) }},
		"GridWrap": {grid, func() { grid.SetCreateItem(labelRow) }},
		"Table":    {table, func() { table.SetCreateCell(labelRow) }},
		"Headers":  {headers, func() { headers.SetCreateHeader(labelRow) }},
		"Tree":     {tree, func() { tree.SetCreateNode(func(bool) core.CanvasObject { return NewLabel("") }) }},
		"TreeView": {view, func() { view.SetCreateNode(nil) }},
	} {
		t.Run(name, func(t *testing.T) {
			w := test.NewTempWindow(t, tt.w)
			w.Resize(geo.NewSize(300, 300))
			c := w.Canvas()
			test.Frame(c)
			entry, ok := findObject(c.Content(), isShownEntry).(*Entry)
			require.True(t, ok, "no entry is shown")
			c.Focus(entry)
			require.Equal(t, event.Focusable(entry), c.Focused())
			tt.set()
			assert.Nil(t, c.Focused())
			test.Frame(c)
			assert.True(t, findObject(c.Content(), isShownEntry) == nil, "an old object is shown")
		})
	}
}

// isShownEntry leaves out the hidden entry each TreeView row has, for a new name.
func isShownEntry(o core.CanvasObject) bool {
	_, is := o.(*Entry)
	return is && o.Visible()
}

func findObject(o core.CanvasObject, is func(core.CanvasObject) bool) core.CanvasObject {
	if is(o) {
		return o
	}
	var kids []core.CanvasObject
	switch o := o.(type) {
	case *bellui.Container:
		kids = o.Objects()
	case core.Widget:
		kids = test.WidgetRenderer(o).Objects()
	}
	for _, kid := range kids {
		if found := findObject(kid, is); found != nil {
			return found
		}
	}
	return nil
}

func TestList_SetLengthForgetsHeightsOfRowsThatAreGone(t *testing.T) {
	test.NewTempApp(t)
	list := NewList(func() int { return 9 }, labelRow, func(int, core.CanvasObject) {})
	list.SetItemHeight(1, 80)
	list.SetItemHeight(7, 80)
	list.SetLength(func() int { return 3 })
	assert.Contains(t, list.itemHeights, 1)
	assert.NotContains(t, list.itemHeights, 7)
}

func TestTree_KeysFollowNewData(t *testing.T) {
	test.NewTempApp(t)
	nodes := []string{"a", "b"}
	tree := NewTree(func(id string) []string {
		if id == "" {
			return nodes
		}
		return nil
	}, func(id string) bool { return id == "" }, func(bool) core.CanvasObject { return NewLabel("") }, func(string, bool, core.CanvasObject) {})
	w := test.NewTempWindow(t, tree)
	w.Resize(geo.NewSize(300, 300))
	test.Frame(w.Canvas())
	w.Canvas().Focus(tree)
	down := &event.KeyEvent{Name: event.KeyDown}
	tree.TypedKey(down)
	tree.TypedKey(down) // the end: it knows the nodes there are now
	require.Equal(t, "b", tree.currentFocus)

	nodes = []string{"a", "b", "c"}
	tree.Refresh()
	test.Frame(w.Canvas())
	tree.TypedKey(down)
	assert.Equal(t, "c", tree.currentFocus, "the keys walk the nodes there were")
	tree.TypedKey(down)
	tree.SetChildUIDs(func(id string) []string {
		if id == "" {
			return []string{"c", "d"}
		}
		return nil
	})
	tree.TypedKey(down)
	assert.Equal(t, "d", tree.currentFocus)
}

func TestTree_KeysWithoutIsBranch(t *testing.T) {
	test.NewTempApp(t)
	tree := &Tree{}
	tree.ExtendBaseWidget(tree)
	test.NewTempWindow(t, tree)
	assert.NotPanics(t, func() {
		for _, key := range []event.KeyName{event.KeyLeft, event.KeyRight, event.KeyUp, event.KeyDown, event.KeySpace} {
			tree.TypedKey(&event.KeyEvent{Name: key})
		}
	})
}

func TestTreeView_ForbiddingADragEndsIt(t *testing.T) {
	test.NewTempApp(t)
	tv := NewTreeView()
	require.NoError(t, tv.AddNode("", TreeViewNode{ID: "a"}))
	tv.SetAllowReorder(true)
	tv.SetAllowReparent(true)
	test.Frame(test.NewTempWindow(t, tv).Canvas())
	tv.dragActive = true
	tv.SetAllowReparent(false)
	assert.True(t, tv.dragActive, "it can still be reordered")
	tv.SetAllowReorder(false)
	assert.False(t, tv.dragActive)
}

// An app's own widget with a TreeView in it comes without the constructor.
func TestTreeView_ZeroValue(t *testing.T) {
	test.NewTempApp(t)
	type own struct{ TreeView }
	tv := &own{}
	tv.ExtendBaseWidget(tv)
	require.NoError(t, tv.AddNode("", TreeViewNode{ID: "a"}))
	tv.SetHasMore("a", true)
	assert.NotPanics(t, func() {
		tv.SetOnLoadMore(func(string) {})
		tv.OpenBranch("a")
		test.Frame(test.NewTempWindow(t, tv).Canvas())
	})
	assert.NotEmpty(t, tv.items())
}

func TestEditors_EditOnActivate(t *testing.T) {
	test.NewTempApp(t)
	m := model.NewSliceModel("a", "b", "c")
	list, ed, unbind := newEditableList(t, m, passThroughEditor())
	var heard []int
	list.SetOnSelected(func(id int) { heard = append(heard, id) })
	assert.True(t, ed.EditOnActivate())
	list.fireSelected(1)
	_, editing := ed.Editing()
	assert.True(t, editing, "the handler took the place of the editor")
	ed.Cancel()

	ed.SetEditOnActivate(false)
	assert.False(t, ed.EditOnActivate())
	list.fireSelected(2)
	_, editing = ed.Editing()
	assert.False(t, editing)

	ed.SetEditOnActivate(true)
	unbind()
	list.fireSelected(0)
	_, editing = ed.Editing()
	assert.False(t, editing)
	assert.Equal(t, []int{1, 2, 0}, heard, "the end of the editing took the handler away")
}

func TestTableEditor_EditOnActivate(t *testing.T) {
	test.NewTempApp(t)
	m := model.NewSliceModel("a", "b")
	table := NewTable(nil, nil, nil)
	ed, unbind := BindTableEditing[string](table, m, 1, labelRow, func(string, int, core.CanvasObject) {},
		[]CellEditor[string]{passThroughEditor()})
	table.SetOnSelected(func(TableCellID) {})
	assert.True(t, ed.EditOnActivate())
	table.fireSelected(TableCellID{Row: 1})
	_, editing := ed.Editing()
	assert.True(t, editing)
	ed.Cancel()
	ed.SetEditOnActivate(false)
	table.fireSelected(TableCellID{Row: 0})
	_, editing = ed.Editing()
	assert.False(t, editing)
	ed.SetEditOnActivate(true)
	unbind()
	table.fireSelected(TableCellID{Row: 0})
	_, editing = ed.Editing()
	assert.False(t, editing)
	assert.NotNil(t, table.OnSelected())
}

func TestDatePicker_SetSelectedMovesTheCursorAndLeavesTheYears(t *testing.T) {
	test.NewTempApp(t)
	d := NewDatePicker(day(2020, time.June, 10), nil)
	w := test.NewTempWindow(t, d)
	test.Frame(w.Canvas())
	w.Canvas().Focus(d)
	d.years = true
	d.Refresh()
	d.SetSelected(day(2021, time.March, 5))
	assert.False(t, d.years)
	d.TypedKey(&event.KeyEvent{Name: event.KeyRight})
	d.TypedKey(&event.KeyEvent{Name: event.KeyReturn})
	assert.Equal(t, 6, d.Selected().Day())
	assert.Equal(t, time.March, d.Selected().Month())

	d.SetSelected(time.Time{})
	assert.True(t, d.Selected().IsZero())
	assert.Equal(t, time.March, d.viewing.Month(), "no date has no month to show")
}

func TestTimePicker_SettersEndAHalfTypedNumber(t *testing.T) {
	test.NewTempApp(t)
	p := NewTimePicker(9, 30, false, nil)
	test.Frame(test.NewTempWindow(t, p).Canvas())
	p.FocusGained()
	p.TypedRune('1')
	p.SetTime(5, 10)
	p.TypedRune('2')
	assert.Equal(t, 2, p.Hour()%12, "the 1 typed before belonged to another time")

	p = NewTimePicker(9, 30, false, nil)
	test.Frame(test.NewTempWindow(t, p).Canvas())
	p.FocusGained()
	p.TypedRune('1')
	p.SetUse24Hour(true)
	p.TypedRune('3')
	assert.Equal(t, 3, p.Hour(), "the 1 was kept")
	p.SetUse24Hour(false)

	p.focusField = tpFieldMinute + 1 // AM or PM
	p.SetUse24Hour(true)
	assert.Equal(t, tpFieldMinute, p.focusField)
}

func TestDateTimePicker_SettersReachBothPickers(t *testing.T) {
	test.NewTempApp(t)
	var heard int
	dt := NewDateTimePicker(day(2020, time.June, 10), false, func(time.Time) { heard++ })
	dt.SetSelected(time.Date(2021, time.May, 3, 14, 5, 0, 0, time.Local))
	assert.Equal(t, 1, heard, "the pickers inside reported it too")
	assert.Equal(t, time.May, dt.datePicker.Selected().Month())
	assert.Equal(t, []int{14, 5}, []int{dt.timePicker.Hour(), dt.timePicker.Minute()})
	dt.SetUse24Hour(true)
	assert.True(t, dt.timePicker.Use24Hour())
}

// The fonts of the system may come after the app gave its own, or after the
// picker left its window.
func TestFontPicker_SystemFontsThatComeLate(t *testing.T) {
	test.NewTempApp(t)
	fp := NewFontPickerWithSystemFonts(FontPickerConfig{}, nil)
	fp.SetFamilies([]FontFamily{{Name: "Mine"}})
	assert.False(t, fp.loading)
	assert.True(t, fp.cancelled.Load())
	assert.Equal(t, []string{"Mine"}, fp.familySelect.Options())

	shown := newSystemFontPicker(t, FontPickerConfig{}, nil)
	shown.loading = true // as if the fonts were still to come
	shown.cancelled.Store(true)
	shown.CreateRenderer()
	assert.False(t, shown.cancelled.Load(), "it no longer waits for them")
	require.Eventually(t, func() bool {
		var loading bool
		bellui.DoAndWait(func() { loading = shown.loading })
		return !loading
	}, 20*time.Second, 5*time.Millisecond)
}

// CreateNode is told whether the row is for a branch, so an object it made for a
// leaf must never come back for a branch.
func TestTreeView_BranchesAndLeavesKeepTheirOwnObjects(t *testing.T) {
	test.NewTempApp(t)
	tv := NewTreeView()
	tv.SetCreateNode(func(branch bool) core.CanvasObject {
		if branch {
			return NewButton("", nil)
		}
		return NewLabel("")
	})
	tv.SetUpdateNode(func(id string, branch bool, o core.CanvasObject) {
		_, button := o.(*Button)
		assert.Equal(t, branch, button, "%s got a %T", id, o)
	})
	add := func(parent, id string) { require.NoError(t, tv.AddNode(parent, TreeViewNode{ID: id})) }
	add("", "a")
	add("a", "a1")
	add("a", "a2")
	add("", "b")
	w := test.NewTempWindow(t, tv)
	w.Resize(geo.NewSize(200, 400))
	frame := func() { tv.Refresh(); test.Frame(w.Canvas()) }
	frame()
	tv.OpenBranch("a")
	frame()
	tv.CloseBranch("a") // the rows of two leaves are free now
	frame()
	add("", "c")
	add("c", "c1")
	frame()
	add("b", "b1") // a leaf becomes a branch
	frame()
	tv.RemoveNode("b1")
	frame()
}

// A sorter set on a table that shows headers already replaces them.
func TestBindTableSort_ReplacesTheHeadersShown(t *testing.T) {
	test.NewTempApp(t)
	proxy := model.NewSortProxy[string](model.NewSliceModel("a", "b"))
	table := NewTableWithHeaders(func() (int, int) { return 2, 1 }, labelRow, func(TableCellID, core.CanvasObject) {})
	w := test.NewTempWindow(t, table)
	w.Resize(geo.NewSize(300, 300))
	test.Frame(w.Canvas())
	sortHeader := func() bool {
		return findObject(w.Canvas().Content(), func(o core.CanvasObject) bool { _, is := o.(*tableSortHeader); return is }) != nil
	}
	require.False(t, sortHeader())
	sorter := BindTableSort(table, proxy, []SortableColumn[string]{{Title: "Name"}})
	test.Frame(w.Canvas())
	assert.True(t, sortHeader())
	sorter.Unbind()
	test.Frame(w.Canvas())
	assert.False(t, sortHeader())
}

func TestFontPicker_SetFamiliesEnablesTheStyles(t *testing.T) {
	test.NewTempApp(t)
	fp := newSystemFontPicker(t, FontPickerConfig{Family: "Plain", Size: 14}, nil)
	loadFakeSystemFamilies(fp)
	require.True(t, fp.boldBtn.Disabled())
	fp.SetFamilies([]FontFamily{{Name: "Plain"}})
	assert.False(t, fp.boldBtn.Disabled(), "it still asks the system's files")
}

// How many columns there are must follow the items without a new size.
func TestGridWrap_SetCreateItemCountsTheColumnsAgain(t *testing.T) {
	test.NewTempApp(t)
	grid := NewGridWrap(func() int { return 30 }, func() core.CanvasObject { return NewLabel("a wide item") }, func(int, core.CanvasObject) {})
	w := test.NewTempWindow(t, grid)
	w.Resize(geo.NewSize(300, 300))
	test.Frame(w.Canvas())
	columns, height := grid.ColumnCount(), grid.contentMinSize().Height
	grid.SetCreateItem(func() core.CanvasObject { return NewIcon(nil) })
	test.Frame(w.Canvas())
	assert.Greater(t, grid.ColumnCount(), columns)
	assert.Less(t, grid.contentMinSize().Height, height)
}

// A TreeView has the icon of a node only while it fills in the rows itself.
func TestTreeView_SetUpdateNodeTakesTheIconsAway(t *testing.T) {
	test.NewTempApp(t)
	tv := NewTreeView()
	require.NoError(t, tv.AddNode("", TreeViewNode{ID: "a", Text: "a", Icon: theme.HomeIcon()}))
	w := test.NewTempWindow(t, tv)
	test.Frame(w.Canvas())
	require.NotNil(t, tv.items()["a"].nodeIcon)
	tv.SetUpdateNode(func(string, bool, core.CanvasObject) {})
	test.Frame(w.Canvas())
	assert.Nil(t, tv.items()["a"].nodeIcon)
}

// A branch opened while nobody listens asks once somebody does.
func TestTreeView_OpenedBeforeAnybodyLoadsMore(t *testing.T) {
	test.NewTempApp(t)
	tv := NewTreeView()
	require.NoError(t, tv.AddNode("", TreeViewNode{ID: "a"}))
	tv.SetHasMore("a", true)
	w := test.NewTempWindow(t, tv)
	w.Resize(geo.NewSize(300, 300))
	test.Frame(w.Canvas())
	tv.OpenBranch("a")
	test.Frame(w.Canvas())
	assert.Empty(t, tv.loadingInProgress, "it waits for an answer nobody gives")
	var asked []string
	tv.SetOnLoadMore(func(id string) { asked = append(asked, id) })
	test.Frame(w.Canvas())
	assert.Equal(t, []string{"a"}, asked)
}

// A node that moved to another level is indented for that one.
func TestTree_ANodeThatMovedIsIndentedAnew(t *testing.T) {
	test.NewTempApp(t)
	nodes := map[string][]string{"": {"a"}, "a": {"leaf", "branch"}, "branch": {"x"}}
	tree := NewTree(func(id string) []string { return nodes[id] }, func(id string) bool { return id != "leaf" && id != "x" },
		func(bool) core.CanvasObject { return NewLabel("") }, func(string, bool, core.CanvasObject) {})
	tree.OpenBranch("a")
	w := test.NewTempWindow(t, tree)
	w.Resize(geo.NewSize(300, 300))
	test.Frame(w.Canvas())
	cached, _ := cache.CachedRenderer(tree.scroller.Content().(*treeContent))
	r := cached.(*treeContentRenderer)
	require.Equal(t, []int{1, 1}, []int{r.leaves["leaf"].depth, r.branches["branch"].depth})
	tree.SetChildUIDs(func(id string) []string {
		return map[string][]string{"": {"a", "leaf", "branch"}, "a": {}, "branch": {"x"}}[id]
	})
	test.Frame(w.Canvas())
	assert.Equal(t, []int{0, 0}, []int{r.leaves["leaf"].depth, r.branches["branch"].depth})
}

func TestDatePicker_TheKeysBeginAtTheDateSet(t *testing.T) {
	test.NewTempApp(t)
	d := NewDatePicker(day(2020, time.June, 10), nil)
	d.FocusGained()
	d.TypedKey(&event.KeyEvent{Name: event.KeyRight})
	d.FocusLost()
	d.SetSelected(day(2020, time.June, 20))
	d.FocusGained()
	d.TypedKey(&event.KeyEvent{Name: event.KeyReturn})
	assert.Equal(t, 20, d.Selected().Day())
}

func TestDateTimePicker_KeepsItsPageWhenItLeavesTheWindow(t *testing.T) {
	test.NewTempApp(t)
	dt := NewDateTimePicker(day(2020, time.June, 10), true, nil)
	w := test.NewTempWindow(t, dt)
	test.Frame(w.Canvas())
	dt.tabs.SetSelected(1)
	require.True(t, dt.timePicker.Visible())
	w.SetContent(NewLabel(""))
	test.Frame(w.Canvas())
	w.SetContent(dt)
	test.Frame(w.Canvas())
	assert.True(t, dt.timePicker.Visible())
	assert.False(t, dt.datePicker.Visible())
	assert.Equal(t, 1, dt.tabs.Selected())
}
