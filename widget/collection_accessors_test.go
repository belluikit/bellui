package widget_test

import (
	"fmt"
	"image/color"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/data/model"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

// These count how often they are brought up to date, like drawnButton.
type (
	drawnList struct {
		widget.List
		draws int
	}
	drawnGridWrap struct {
		widget.GridWrap
		draws int
	}
	drawnTable struct {
		widget.Table
		draws int
	}
	drawnTree struct {
		widget.Tree
		draws int
	}
	drawnTreeView struct {
		widget.TreeView
		draws int
	}
)

func (w *drawnList) SyncState()     { w.draws++ }
func (w *drawnGridWrap) SyncState() { w.draws++ }
func (w *drawnTable) SyncState()    { w.draws++ }
func (w *drawnTree) SyncState()     { w.draws++ }
func (w *drawnTreeView) SyncState() { w.draws++ }

// filling gives a collection the whole window, so that it shows some rows.
func filling[W core.CanvasObject](w W) *bellui.Container { return container.NewStack(w) }

var collectionSize = geo.NewSize(220, 200)

func newLabel() core.CanvasObject { return widget.NewLabel("") }

// newBox is a template of another type and size than a label.
func newBox() core.CanvasObject {
	r := canvas.NewRectangle(color.NRGBA{R: 200, A: 255})
	r.SetMinSize(geo.NewSize(30, 50))
	return r
}

// setText fills in a label, and leaves another object alone.
func setText(o core.CanvasObject, format string, args ...any) {
	if l, ok := o.(*widget.Label); ok {
		l.SetText(fmt.Sprintf(format, args...))
	}
}

func TestList_Setters(t *testing.T) {
	test.NewTempApp(t).Settings().SetTheme(test.NewTheme()) // it draws the lines between rows
	type W = *drawnList
	checkSettersIn(t, collectionSize, filling[W], []setterCase[W]{
		{"Length", func(l W) { l.SetLength(func() int { return 1 }) }, func(l W) any { return l.Length()() }, 1},
		{"MoreLength", func(l W) { l.SetLength(func() int { return 40 }) }, func(l W) any { return l.Length()() }, 40},
		{"NoLength", func(l W) { l.SetLength(nil) }, func(l W) any { return l.Length() == nil }, true},
		{"CreateItem", func(l W) { l.SetCreateItem(newBox) }, func(l W) any { return l.CreateItem()().MinSize() }, geo.NewSize(30, 50)},
		{"NoCreateItem", func(l W) { l.SetCreateItem(nil) }, func(l W) any { return l.CreateItem() == nil }, true},
		{"UpdateItem", func(l W) {
			l.SetUpdateItem(func(id int, o core.CanvasObject) { setText(o, "other %d", id) })
		}, func(l W) any { return l.UpdateItem() != nil }, true},
		{"HideSeparators", func(l W) { l.SetHideSeparators(true) }, func(l W) any { return l.HideSeparators() }, true},
	}, func() W {
		l := &drawnList{}
		l.ExtendBaseWidget(l)
		l.SetLength(func() int { return 3 })
		l.SetCreateItem(newLabel)
		l.SetUpdateItem(func(id int, o core.CanvasObject) { setText(o, "row %d", id) })
		return l
	}, func(l W) *int { return &l.draws })
}

func TestGridWrap_Setters(t *testing.T) {
	test.NewTempApp(t).Settings().SetTheme(test.NewTheme()) // it draws the lines between rows
	type W = *drawnGridWrap
	checkSettersIn(t, collectionSize, filling[W], []setterCase[W]{
		{"Length", func(g W) { g.SetLength(func() int { return 1 }) }, func(g W) any { return g.Length()() }, 1},
		{"MoreLength", func(g W) { g.SetLength(func() int { return 90 }) }, func(g W) any { return g.Length()() }, 90},
		{"NoLength", func(g W) { g.SetLength(nil) }, func(g W) any { return g.Length() == nil }, true},
		{"CreateItem", func(g W) { g.SetCreateItem(newBox) }, func(g W) any { return g.CreateItem()().MinSize() }, geo.NewSize(30, 50)},
		{"NoCreateItem", func(g W) { g.SetCreateItem(nil) }, func(g W) any { return g.CreateItem() == nil }, true},
		{"UpdateItem", func(g W) {
			g.SetUpdateItem(func(id int, o core.CanvasObject) { setText(o, "%d!", id) })
		}, func(g W) any { return g.UpdateItem() != nil }, true},
	}, func() W {
		g := &drawnGridWrap{}
		g.ExtendBaseWidget(g)
		g.SetLength(func() int { return 9 })
		g.SetCreateItem(func() core.CanvasObject { return widget.NewLabel("wide") })
		g.SetUpdateItem(func(id int, o core.CanvasObject) { setText(o, "%d", id) })
		return g
	}, func(g W) *int { return &g.draws })
}

func TestTable_Setters(t *testing.T) {
	test.NewTempApp(t).Settings().SetTheme(test.NewTheme()) // it draws the lines between rows
	type W = *drawnTable
	size := func(rows, cols int) func() (int, int) { return func() (int, int) { return rows, cols } }
	asked := func(f func() (int, int)) [2]int { r, c := f(); return [2]int{r, c} }
	for _, headers := range []bool{false, true} {
		t.Run(fmt.Sprintf("headers=%t", headers), func(t *testing.T) {
			cases := []setterCase[W]{
				{"Length", func(tb W) { tb.SetLength(size(1, 1)) }, func(tb W) any { return asked(tb.Length()) }, [2]int{1, 1}},
				{"MoreLength", func(tb W) { tb.SetLength(size(50, 20)) }, func(tb W) any { return asked(tb.Length()) }, [2]int{50, 20}},
				{"NoLength", func(tb W) { tb.SetLength(nil) }, func(tb W) any { return tb.Length() == nil }, true},
				{"CreateCell", func(tb W) { tb.SetCreateCell(newBox) }, func(tb W) any { return tb.CreateCell()().MinSize() }, geo.NewSize(30, 50)},
				{"NoCreateCell", func(tb W) { tb.SetCreateCell(nil) }, func(tb W) any { return tb.CreateCell() == nil }, true},
				{"UpdateCell", func(tb W) {
					tb.SetUpdateCell(func(id widget.TableCellID, o core.CanvasObject) { setText(o, "%d", id.Row*id.Col) })
				}, func(tb W) any { return tb.UpdateCell() != nil }, true},
				{"StickyRowCount", func(tb W) { tb.SetStickyRowCount(1) }, func(tb W) any { return tb.StickyRowCount() }, 1},
				{"StickyColumnCount", func(tb W) { tb.SetStickyColumnCount(1) }, func(tb W) any { return tb.StickyColumnCount() }, 1},
				{"HideSeparators", func(tb W) { tb.SetHideSeparators(true) }, func(tb W) any { return tb.HideSeparators() }, true},
				{"ShowHeaderRow", func(tb W) { tb.SetShowHeaderRow(!headers) }, func(tb W) any { return tb.ShowHeaderRow() }, !headers},
				{"ShowHeaderColumn", func(tb W) { tb.SetShowHeaderColumn(!headers) }, func(tb W) any { return tb.ShowHeaderColumn() }, !headers},
			}
			if headers {
				cases = append(cases,
					setterCase[W]{"CreateHeader", func(tb W) { tb.SetCreateHeader(newBox) }, func(tb W) any { return tb.CreateHeader()().MinSize() }, geo.NewSize(30, 50)},
					setterCase[W]{"UpdateHeader", func(tb W) {
						tb.SetUpdateHeader(func(id widget.TableCellID, o core.CanvasObject) { setText(o, "h%d", id.Col+id.Row) })
					}, func(tb W) any { return tb.UpdateHeader() != nil }, true})
			}
			checkSettersIn(t, collectionSize, filling[W], cases, func() W {
				tb := &drawnTable{}
				tb.ExtendBaseWidget(tb)
				tb.SetLength(size(9, 6))
				tb.SetCreateCell(func() core.CanvasObject { return widget.NewLabel("cell") })
				tb.SetUpdateCell(func(id widget.TableCellID, o core.CanvasObject) { setText(o, "%d,%d", id.Row, id.Col) })
				tb.SetShowHeaderRow(headers)
				tb.SetShowHeaderColumn(headers)
				return tb
			}, func(tb W) *int { return &tb.draws })
		})
	}
}

func TestTable_StickyCountsAreNeverNegative(t *testing.T) {
	test.NewTempApp(t)
	tb := widget.NewTable(nil, nil, nil)
	tb.SetStickyRowCount(-1)
	tb.SetStickyColumnCount(-3)
	assert.Zero(t, tb.StickyRowCount())
	assert.Zero(t, tb.StickyColumnCount())
}

var nodesIn = map[string][]string{"": {"a", "b"}, "a": {"a1", "a2"}, "b": {"b1"}}

func treeNodes(uid string) []string { return nodesIn[uid] }
func treeBranch(uid string) bool    { return len(nodesIn[uid]) > 0 }

func TestTree_Setters(t *testing.T) {
	test.NewTempApp(t).Settings().SetTheme(test.NewTheme()) // it draws the lines between rows
	type W = *drawnTree
	checkSettersIn(t, collectionSize, filling[W], []setterCase[W]{
		{"Root", func(tr W) { tr.SetRoot("a") }, func(tr W) any { return tr.Root() }, "a"},
		{"ChildUIDs", func(tr W) {
			tr.SetChildUIDs(func(uid string) []string {
				if uid == "" {
					return []string{"b", "c", "d"}
				}
				return nil
			})
		}, func(tr W) any { return tr.ChildUIDs()("") }, []string{"b", "c", "d"}},
		{"NoChildUIDs", func(tr W) { tr.SetChildUIDs(nil) }, func(tr W) any { return tr.ChildUIDs() == nil }, true},
		{"IsBranch", func(tr W) { tr.SetIsBranch(func(uid string) bool { return uid == "" }) }, func(tr W) any { return tr.IsBranch()("a") }, false},
		{"CreateNode", func(tr W) { tr.SetCreateNode(func(bool) core.CanvasObject { return newBox() }) }, func(tr W) any { return tr.CreateNode()(true).MinSize() }, geo.NewSize(30, 50)},
		{"NoCreateNode", func(tr W) { tr.SetCreateNode(nil) }, func(tr W) any { return tr.CreateNode() == nil }, true},
		{"UpdateNode", func(tr W) {
			tr.SetUpdateNode(func(uid string, branch bool, o core.CanvasObject) { setText(o, "%s %t", uid, branch) })
		}, func(tr W) any { return tr.UpdateNode() != nil }, true},
		{"HideSeparators", func(tr W) { tr.SetHideSeparators(true) }, func(tr W) any { return tr.HideSeparators() }, true},
	}, func() W {
		tr := &drawnTree{}
		tr.ExtendBaseWidget(tr)
		tr.SetChildUIDs(treeNodes)
		tr.SetIsBranch(treeBranch)
		tr.SetCreateNode(func(bool) core.CanvasObject { return newLabel() })
		tr.SetUpdateNode(func(uid string, _ bool, o core.CanvasObject) { setText(o, "%s", uid) })
		tr.OpenBranch("a")
		return tr
	}, func(tr W) *int { return &tr.draws })
}

func newDrawnTreeView() *drawnTreeView {
	tv := &drawnTreeView{}
	tv.ExtendBaseWidget(tv)
	for _, n := range [][2]string{{"", "a"}, {"a", "a1"}, {"a", "a2"}, {"", "b"}} {
		if err := tv.AddNode(n[0], widget.TreeViewNode{ID: n[1], Text: "node " + n[1]}); err != nil {
			panic(err)
		}
	}
	tv.OpenBranch("a")
	return tv
}

func TestTreeView_Setters(t *testing.T) {
	test.NewTempApp(t).Settings().SetTheme(test.NewTheme()) // it draws the lines between rows
	type W = *drawnTreeView
	checkSettersIn(t, collectionSize, filling[W], []setterCase[W]{
		{"HiddenRoot", func(tv W) { tv.SetRoot("top") }, func(tv W) any { return tv.Root() }, "top"},
		{"AllowReorder", func(tv W) { tv.SetAllowReorder(true) }, func(tv W) any { return tv.AllowReorder() }, true},
		{"AllowReparent", func(tv W) { tv.SetAllowReparent(true) }, func(tv W) any { return tv.AllowReparent() }, true},
		{"AllowRename", func(tv W) { tv.SetAllowRename(true) }, func(tv W) any { return tv.AllowRename() }, true},
		{"AllowDelete", func(tv W) { tv.SetAllowDelete(true) }, func(tv W) any { return tv.AllowDelete() }, true},
		{"ShowGuideLines", func(tv W) { tv.SetShowGuideLines(true) }, func(tv W) any { return tv.ShowGuideLines() }, true},
		{"HideSeparators", func(tv W) { tv.SetHideSeparators(true) }, func(tv W) any { return tv.HideSeparators() }, true},
		{"CreateNode", func(tv W) { tv.SetCreateNode(func(bool) core.CanvasObject { return newBox() }) }, func(tv W) any { return tv.CreateNode()(true).MinSize() }, geo.NewSize(30, 50)},
		{"UpdateNode", func(tv W) {
			tv.SetUpdateNode(func(id string, branch bool, o core.CanvasObject) { setText(o, "%s %t", id, branch) })
		}, func(tv W) any { return tv.UpdateNode() != nil }, true},
		{"ContextActions", func(tv W) {
			tv.SetContextActions(func(id string) []*bellui.MenuItem { return []*bellui.MenuItem{bellui.NewMenuItem(id, nil)} })
		}, func(tv W) any { return tv.ContextActions()("x")[0].Label }, "x"},
	}, newDrawnTreeView, func(tv W) *int { return &tv.draws })
}

// A provider can't be compared, so setting one always draws, except none for none.
func TestCollections_NoProviderForNoneDrawsNothing(t *testing.T) {
	test.NewTempApp(t)
	l, g, tb, tr, tv := &drawnList{}, &drawnGridWrap{}, &drawnTable{}, &drawnTree{}, &drawnTreeView{}
	for _, w := range []interface {
		core.Widget
		ExtendBaseWidget(core.Widget)
	}{l, g, tb, tr, tv} {
		w.ExtendBaseWidget(w)
	}
	c := test.NewTempWindow(t, container.NewGridWithColumns(1, l, g, tb, tr, tv)).Canvas()
	test.Frame(c)
	l.draws, g.draws, tb.draws, tr.draws, tv.draws = 0, 0, 0, 0, 0

	l.SetLength(nil)
	l.SetCreateItem(nil)
	l.SetUpdateItem(nil)
	g.SetLength(nil)
	g.SetCreateItem(nil)
	g.SetUpdateItem(nil)
	tb.SetLength(nil)
	tb.SetCreateCell(nil)
	tb.SetUpdateCell(nil)
	tb.SetCreateHeader(nil)
	tb.SetUpdateHeader(nil)
	tr.SetChildUIDs(nil)
	tr.SetIsBranch(nil)
	tr.SetCreateNode(nil)
	tr.SetUpdateNode(nil)
	tv.SetCreateNode(nil)
	tv.SetUpdateNode(nil)
	tv.SetContextActions(nil)
	test.Frame(c)
	assert.Equal(t, []int{0, 0, 0, 0, 0}, []int{l.draws, g.draws, tb.draws, tr.draws, tv.draws})
}

func (h heardEvents) want(t *testing.T, events ...string) {
	t.Helper()
	var all []string
	for _, who := range []string{"handler", "a", "b"} {
		for _, e := range events {
			all = append(all, who+" "+e)
		}
	}
	slices.Sort(all)
	got := slices.Clone(*h.log)
	slices.Sort(got)
	assert.Equal(t, all, got)
	*h.log = nil
}

type heardEvents struct{ log *[]string }

// hearing sets a handler and two listeners of one event, which has a string of
// what it was called with, and takes the listeners away at the end.
func hearing[F any](h heardEvents, name string, set func(F), get func() F, add func(F) func(), as func(say func(string)) F) {
	say := func(who string) F {
		return as(func(args string) { *h.log = append(*h.log, who+" "+name+" "+args) })
	}
	set(say("handler"))
	add(say("a"))
	add(say("b"))
	remove := add(say("removed"))
	remove()
	_ = get()
}

func withID[ID any](say func(string)) func(ID) {
	return func(id ID) { say(fmt.Sprint(id)) }
}

func TestCollections_Events(t *testing.T) {
	test.NewTempApp(t)
	h := heardEvents{new([]string)}

	t.Run("List", func(t *testing.T) {
		l := widget.NewList(func() int { return 5 }, newLabel, func(int, core.CanvasObject) {})
		hearing(h, "selected", l.SetOnSelected, l.OnSelected, l.AddSelectedListener, withID[int])
		hearing(h, "unselected", l.SetOnUnselected, l.OnUnselected, l.AddUnselectedListener, withID[int])
		l.Select(1)
		h.want(t, "selected 1")
		l.Select(1)
		h.want(t)
		l.Select(2)
		h.want(t, "unselected 1", "selected 2")
		l.Unselect(2)
		h.want(t, "unselected 2")
		l.Select(3)
		*h.log = nil
		l.UnselectAll()
		h.want(t, "unselected 3")
		l.UnselectAll()
		h.want(t)
	})
	t.Run("GridWrap", func(t *testing.T) {
		g := widget.NewGridWrap(func() int { return 5 }, newLabel, func(int, core.CanvasObject) {})
		hearing(h, "selected", g.SetOnSelected, g.OnSelected, g.AddSelectedListener, withID[int])
		hearing(h, "unselected", g.SetOnUnselected, g.OnUnselected, g.AddUnselectedListener, withID[int])
		g.Select(1)
		g.Select(2)
		h.want(t, "selected 1", "unselected 1", "selected 2")
		g.Unselect(2)
		h.want(t, "unselected 2")
		g.Select(3)
		*h.log = nil
		g.UnselectAll()
		h.want(t, "unselected 3")
	})
	t.Run("Table", func(t *testing.T) {
		tb := widget.NewTable(func() (int, int) { return 5, 5 }, newLabel, func(widget.TableCellID, core.CanvasObject) {})
		hearing(h, "selected", tb.SetOnSelected, tb.OnSelected, tb.AddSelectedListener, withID[widget.TableCellID])
		hearing(h, "unselected", tb.SetOnUnselected, tb.OnUnselected, tb.AddUnselectedListener, withID[widget.TableCellID])
		one, two := widget.TableCellID{Row: 1, Col: 1}, widget.TableCellID{Row: 2, Col: 0}
		tb.Select(one)
		tb.Select(two)
		h.want(t, "selected {1 1}", "unselected {1 1}", "selected {2 0}")
		tb.Unselect(two)
		h.want(t, "unselected {2 0}")
		tb.Select(one)
		*h.log = nil
		tb.UnselectAll()
		h.want(t, "unselected {1 1}")
	})
	t.Run("Tree", func(t *testing.T) {
		tr := widget.NewTree(treeNodes, treeBranch, func(bool) core.CanvasObject { return newLabel() }, func(string, bool, core.CanvasObject) {})
		hearing(h, "selected", tr.SetOnSelected, tr.OnSelected, tr.AddSelectedListener, withID[string])
		hearing(h, "unselected", tr.SetOnUnselected, tr.OnUnselected, tr.AddUnselectedListener, withID[string])
		hearing(h, "opened", tr.SetOnBranchOpened, tr.OnBranchOpened, tr.AddBranchOpenedListener, withID[string])
		hearing(h, "closed", tr.SetOnBranchClosed, tr.OnBranchClosed, tr.AddBranchClosedListener, withID[string])
		tr.OpenBranch("") // Select opens what is above a node, the root too
		*h.log = nil
		tr.OpenBranch("a")
		h.want(t, "opened a")
		tr.CloseBranch("a")
		h.want(t, "closed a")
		tr.Select("a")
		tr.Select("b")
		h.want(t, "selected a", "unselected a", "selected b")
		tr.Unselect("b")
		h.want(t, "unselected b")
		tr.Select("a")
		*h.log = nil
		tr.UnselectAll()
		h.want(t, "unselected a")
		tr.ScrollTo("b1")
		h.want(t, "opened b")
	})
	t.Run("TreeView", func(t *testing.T) {
		tv := newDrawnTreeView()
		tv.SetAllowDelete(true)
		tv.SetAllowRename(true)
		hearing(h, "selected", tv.SetOnSelected, tv.OnSelected, tv.AddSelectedListener, withID[string])
		hearing(h, "unselected", tv.SetOnUnselected, tv.OnUnselected, tv.AddUnselectedListener, withID[string])
		hearing(h, "opened", tv.SetOnBranchOpened, tv.OnBranchOpened, tv.AddBranchOpenedListener, withID[string])
		hearing(h, "closed", tv.SetOnBranchClosed, tv.OnBranchClosed, tv.AddBranchClosedListener, withID[string])
		hearing(h, "deleted", tv.SetOnDeleted, tv.OnDeleted, tv.AddDeletedListener, withID[string])
		hearing(h, "more", tv.SetOnLoadMore, tv.OnLoadMore, tv.AddLoadMoreListener, withID[string])
		hearing(h, "renamed", tv.SetOnRenamed, tv.OnRenamed, tv.AddRenamedListener, func(say func(string)) func(string, string) {
			return func(id, name string) { say(id + " " + name) }
		})
		hearing(h, "moved", tv.SetOnMoved, tv.OnMoved, tv.AddMovedListener, func(say func(string)) func(string, string, int) {
			return func(id, parent string, i int) { say(fmt.Sprint(id, " ", parent, " ", i)) }
		})
		tv.CloseBranch("a")
		h.want(t, "closed a")
		tv.OpenBranch("a")
		h.want(t, "opened a")
		tv.Select("a1")
		tv.Select("a2")
		h.want(t, "selected a1", "unselected a1", "selected a2")
		tv.Unselect("a2")
		h.want(t, "unselected a2")
		tv.Select("a1")
		*h.log = nil
		tv.UnselectAll()
		h.want(t, "unselected a1")
		tv.MoveNode("b", "a", 1)
		h.want(t, "moved b a 1")
		tv.RenameNode("b", "new")
		h.want(t, "renamed b new")
		tv.DeleteNode("a2")
		h.want(t, "deleted a2")
		tv.Select("a1")
		*h.log = nil
		tv.TypedKey(&event.KeyEvent{Name: event.KeyDelete})
		assert.Contains(t, *h.log, "handler deleted a1")
		assert.Contains(t, *h.log, "a deleted a1")
		*h.log = nil
		tv.SetHasMore("b", true)
		tv.OpenBranch("b")
		h.want(t, "opened b", "more b")
	})
}

// The buttons of the row under the mouse come and go with what the user may do.
func TestTreeView_ActionButtonsFollowTheirSetters(t *testing.T) {
	test.NewTempApp(t)
	if bellui.CurrentDevice().IsMobile() {
		t.Skip("no mouse")
	}
	tv := newDrawnTreeView()
	w := test.NewTempWindow(t, tv)
	w.Resize(collectionSize)
	c := w.Canvas()
	test.Frame(c)
	test.MoveMouse(c, geo.NewPos(100, 20))
	test.Frame(c)
	none := c.Capture()
	tv.SetAllowRename(true)
	test.Frame(c)
	rename := c.Capture()
	assert.NotEqual(t, none, rename)
	tv.SetAllowDelete(true)
	test.Frame(c)
	assert.NotEqual(t, rename, c.Capture())
	tv.SetAllowDelete(false)
	tv.SetAllowRename(false)
	test.Frame(c)
	assert.Equal(t, none, c.Capture())
}

// A branch that waits for more nodes asks for them once someone listens, also
// when it was drawn before.
func TestTreeView_LoadMoreHandlerSetAfterItWasDrawn(t *testing.T) {
	test.NewTempApp(t)
	tv := newDrawnTreeView()
	tv.SetHasMore("a", true)
	w := test.NewTempWindow(t, tv)
	w.Resize(collectionSize)
	c := w.Canvas()
	test.Frame(c)

	var asked []string
	tv.SetOnLoadMore(func(id string) { asked = append(asked, id) })
	test.Frame(c)
	assert.Equal(t, []string{"a"}, asked)
	tv.AddLoadMoreListener(func(string) { t.Error("it was asked for already") })
	test.Frame(c)
}

// The bindings keep the handlers an app sets, before or after them.
func TestBinders_LeaveHandlersAlone(t *testing.T) {
	test.NewTempApp(t)
	m := model.NewSliceModel("a", "b", "c")
	list := widget.NewList(nil, nil, nil)
	widget.BindListModel[string](list, m, newLabel, func(s string, o core.CanvasObject) { setText(o, "%s", s) })
	sel := model.NewSelectionModel(m, func(s string) string { return s })
	unbind := widget.BindListSelection[string, string](list, m, sel)

	var got []int
	list.SetOnSelected(func(id int) { got = append(got, id) })
	list.Select(1)
	assert.Equal(t, []int{1}, got)
	assert.True(t, sel.IsSelected("b"), "the handler took the place of the binding")

	unbind()
	list.Select(2)
	assert.Equal(t, []int{1, 2}, got, "the end of the binding took the handler away")
	assert.False(t, sel.IsSelected("c"))
}

func TestBindTableSort_UnbindPutsTheDefaultHeadersBack(t *testing.T) {
	test.NewTempApp(t)
	_, table, sorter := newSortFixture()
	w := test.NewTempWindow(t, table)
	w.Resize(collectionSize)
	test.Frame(w.Canvas())
	assert.NotPanics(t, func() {
		sorter.Unbind()
		test.Frame(w.Canvas())
	})
	assert.Nil(t, table.CreateHeader())
}
