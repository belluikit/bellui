package tables

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
)

// gridEvent is one event, with what it is called with as text.
type gridEvent struct {
	set  func(func(string)) // nil takes the handler away
	add  func(func(string)) func()
	call func() // the handler the getter returns; it panics when that is nil
	none func() bool
	fire func()
	want string
}

func one[A any](set func(func(A)), add func(func(A)) func(), get func() func(A), fire func(), want A) gridEvent {
	wrap := func(f func(string)) func(A) {
		if f == nil {
			return nil
		}
		return func(a A) { f(fmt.Sprint(a)) }
	}
	return gridEvent{
		set: func(f func(string)) { set(wrap(f)) }, add: func(f func(string)) func() { return add(wrap(f)) },
		call: func() { get()(want) }, none: func() bool { return get() == nil }, fire: fire, want: fmt.Sprint(want),
	}
}

func two[A, B any](set func(func(A, B)), add func(func(A, B)) func(), get func() func(A, B), fire func(), a A, b B) gridEvent {
	wrap := func(f func(string)) func(A, B) {
		if f == nil {
			return nil
		}
		return func(a A, b B) { f(fmt.Sprint(a, b)) }
	}
	return gridEvent{
		set: func(f func(string)) { set(wrap(f)) }, add: func(f func(string)) func() { return add(wrap(f)) },
		call: func() { get()(a, b) }, none: func() bool { return get() == nil }, fire: fire, want: fmt.Sprint(a, b),
	}
}

// Each event calls the handler, then the listeners, and the ones taken away no more.
func TestDataGrid_Events(t *testing.T) {
	test.NewTempApp(t)
	g := numbersGrid()
	g.SetOptions(GridOptions{RowHeight: 30, HeaderHeight: 30})
	onScreen(t, g)
	cell := CellID{Row: 1, Col: 1}
	pos, size := g.cellWidgetRect(cell)
	at := &event.PointEvent{Position: pos.Add(geo.NewPos(size.Width/2, size.Height/2))}
	g.SetSelectionMode(SelectionMultiRow)
	g.currentFocus = cell
	for name, e := range map[string]gridEvent{
		"SelectionChanged":  one(g.SetOnSelectionChanged, g.AddSelectionChangedListener, g.OnSelectionChanged, func() { g.selectCell(cell) }, []int{1}),
		"CellClicked":       one(g.SetOnCellClicked, g.AddCellClickedListener, g.OnCellClicked, func() { g.Tapped(at) }, cell),
		"CellClickedByAT":   one(g.SetOnCellClicked, g.AddCellClickedListener, g.OnCellClicked, func() { g.ClickCell(1, 1) }, cell),
		"CellDoubleClicked": one(g.SetOnCellDoubleClicked, g.AddCellDoubleClickedListener, g.OnCellDoubleClicked, func() { g.DoubleTapped(at) }, cell),
		"RowActivated":      one(g.SetOnRowActivated, g.AddRowActivatedListener, g.OnRowActivated, func() { g.activateFocusedRow() }, 1),
		"SortChanged": one(g.SetOnSortChanged, g.AddSortChangedListener, g.OnSortChanged, func() {
			g.API().SetSort(SortItem{ColID: "b", Direction: SortAscending})
		}, []SortItem{{ColID: "b", Direction: SortAscending}}),
		"CellSecondaryTapped": two(g.SetOnCellSecondaryTapped, g.AddCellSecondaryTappedListener, g.OnCellSecondaryTapped, func() { g.TappedSecondary(at) }, cell, at),
		"CellContextMenu": two(g.SetOnCellContextMenu, g.AddCellContextMenuListener, g.OnCellContextMenu, g.contextMenuFocusedCell,
			cell, bellui.AbsolutePositionForPoint(g, geo.NewPos(pos.X, pos.Y+size.Height))),
		"RowMoved": two(g.SetOnRowMoved, g.AddRowMovedListener, g.OnRowMoved, func() { g.MoveRow(2, 3) }, 2, 3),
		"VisibleRowsChanged": two(g.SetOnVisibleRowsChanged, g.AddVisibleRowsChangedListener, g.OnVisibleRowsChanged, func() {
			g.rowsReported = false
			g.noteVisibleRows()
		}, 0, 4),
		"FilterChanged": func() gridEvent {
			plain := func(f func(string)) func() {
				if f == nil {
					return nil
				}
				return func() { f("") }
			}
			return gridEvent{
				set: func(f func(string)) { g.SetOnFilterChanged(plain(f)) }, add: func(f func(string)) func() { return g.AddFilterChangedListener(plain(f)) },
				call: func() { g.OnFilterChanged()() }, none: func() bool { return g.OnFilterChanged() == nil }, fire: func() { g.setQuickFilter("") },
			}
		}(),
		"CellValueChanged": func() gridEvent {
			wrap := func(f func(string)) func(CellID, any, any) {
				if f == nil {
					return nil
				}
				return func(id CellID, was, is any) { f(fmt.Sprint(id, was, is)) }
			}
			return gridEvent{
				set: func(f func(string)) { g.SetOnCellValueChanged(wrap(f)) }, add: func(f func(string)) func() { return g.AddCellValueChangedListener(wrap(f)) },
				call: func() { g.OnCellValueChanged()(cell, "old", "new") }, none: func() bool { return g.OnCellValueChanged() == nil },
				fire: func() { g.fireCellValueChanged(cell, "old", "new") }, want: fmt.Sprint(cell, "old", "new"),
			}
		}(),
	} {
		t.Run(name, func(t *testing.T) {
			assert.True(t, e.none())
			var got []string
			remove := e.add(func(s string) { got = append(got, "listener "+s) })
			e.fire()
			assert.Equal(t, []string{"listener " + e.want}, got, "a listener is enough")

			got = nil
			e.set(func(s string) { got = append(got, "handler "+s) })
			e.fire()
			assert.Equal(t, []string{"handler " + e.want, "listener " + e.want}, got)

			got = nil
			require.False(t, e.none())
			e.call()
			assert.Equal(t, []string{"handler " + e.want}, got, "the getter gives the handler")

			got = nil
			e.set(nil)
			remove()
			remove()
			e.fire()
			assert.Empty(t, got)
			assert.True(t, e.none())
		})
	}
}

// A listener only watches: without a handler the grid still opens its own menu.
func TestDataGrid_ListenerKeepsTheSwipeMenu(t *testing.T) {
	test.NewTempApp(t)
	for _, handled := range []bool{false, true} {
		g := numbersGrid()
		c := onScreen(t, g)
		g.SetLeadingSwipeActions(func(int) []RowSwipeAction { return []RowSwipeAction{{Label: "Keep"}} })
		heard := 0
		g.AddCellSecondaryTappedListener(func(CellID, *event.PointEvent) { heard++ })
		g.AddCellContextMenuListener(func(CellID, geo.Position) { heard++ })
		if handled {
			g.SetOnCellSecondaryTapped(func(CellID, *event.PointEvent) {})
			g.SetOnCellContextMenu(func(CellID, geo.Position) {})
		}
		g.currentFocus = CellID{Row: 1, Col: 1}
		pos, _ := g.cellWidgetRect(g.currentFocus)
		for i, open := range []func(){
			func() { g.TappedSecondary(&event.PointEvent{Position: pos.Add(geo.NewPos(5, 5))}) },
			g.contextMenuFocusedCell,
		} {
			open()
			assert.Equal(t, i+1, heard)
			assert.Equal(t, !handled, c.Overlays().Top() != nil)
			if top := c.Overlays().Top(); top != nil {
				c.Overlays().Remove(top)
			}
		}
	}
}

// The rows show that they take taps from the frame after something wants them, and no
// longer than that.
func TestDataGrid_ClickFeedbackFollowsTheHandler(t *testing.T) {
	test.NewTempApp(t)
	g := numbersGrid()
	c := onScreen(t, g)
	pos, _ := g.cellWidgetRect(CellID{Row: 1, Col: 1})
	g.HoverMoved(&event.HoverEvent{PointEvent: event.PointEvent{Position: pos.Add(geo.NewPos(5, 5))}})
	shown := func() bool {
		test.Frame(c)
		return g.hoverTint.Visible()
	}
	assert.False(t, shown())
	remove := g.AddCellClickedListener(func(CellID) {})
	assert.True(t, shown())
	assert.True(t, g.ClicksCells())
	remove()
	assert.False(t, shown())
	assert.False(t, g.ClicksCells())
	g.SetOnCellClicked(func(CellID) {})
	assert.True(t, shown())
	setOptions(g, func(o *GridOptions) { o.HideTapFeedback = true })
	assert.False(t, shown())
	setOptions(g, func(o *GridOptions) { o.HideTapFeedback = false })
	g.SetOnCellClicked(nil)
	assert.False(t, shown())
}
