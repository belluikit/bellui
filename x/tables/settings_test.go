package tables

import (
	"bytes"
	"image"
	"image/color"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"

	gridTheme "github.com/belluikit/bellui/x/tables/v2/theme"
)

func samePicture(t *testing.T, a, b image.Image) bool {
	t.Helper()
	x, ok := a.(*image.NRGBA)
	require.True(t, ok, "%T", a)
	y, ok := b.(*image.NRGBA)
	require.True(t, ok, "%T", b)
	return x.Rect == y.Rect && bytes.Equal(x.Pix, y.Pix)
}

// onScreen shows the grid in a window and draws a frame.
func onScreen(t *testing.T, g *DataGrid) core.Canvas {
	t.Helper()
	g.Resize(geo.NewSize(420, 320))
	w := test.NewTempWindow(t, container.NewWithoutLayout(g))
	w.Resize(geo.NewSize(420, 320))
	drawFrame(g, w.Canvas())
	return w.Canvas()
}

// drawFrame does what a frame does in a window, which also lays the body out again when the
// rows need another height. A test canvas doesn't.
func drawFrame(g *DataGrid, c core.Canvas) {
	test.Frame(c)
	body := g.scrollContent.Scroll()
	if h := max(g.cellsWidget.MinSize().Height, body.Size().Height); h != g.cellsWidget.Size().Height {
		body.Refresh()
		test.Frame(c)
	}
}

// numbersGrid has five rows, "1" to "5" and "n1" to "n5", the second selected.
func numbersGrid() *DataGrid {
	defs := []*ColumnDef{{Field: "a", RowDragHandle: true, Width: 40}, {Field: "b", Width: 90}, {Field: "c"}}
	g := NewDataGrid(defs, func() int { return 5 }, numbersRow)
	g.selectedRows[1] = true
	return g
}

func numbersRow(row int) any {
	n := strconv.Itoa(row + 1)
	return map[string]any{"b": n, "c": "n" + n}
}

type gridCase struct {
	name   string
	set    func(*DataGrid)
	got    func(*DataGrid) any
	want   any
	always bool // it takes functions or definitions, so it draws each time
}

func optionCase(name string, change func(*GridOptions)) gridCase {
	var want GridOptions
	change(&want)
	return gridCase{
		name: "Options/" + name,
		set:  func(g *DataGrid) { setOptions(g, change) },
		got:  func(g *DataGrid) any { return g.Options() },
		want: want,
	}
}

// Each setter, called on a grid that is on screen, makes it look as one that had the
// value from the start, with no Refresh. Setting the same value again draws nothing.
func TestDataGrid_Setters(t *testing.T) {
	test.NewTempApp(t)
	other := []*ColumnDef{{Field: "c", Width: 60}, {Field: "b"}}
	defaults := &DefaultColumnDef{Width: 150}
	cases := []gridCase{
		{name: "ColumnDefs", set: func(g *DataGrid) { g.SetColumnDefs(other) }, got: func(g *DataGrid) any { return g.ColumnDefs() }, want: other, always: true},
		{name: "DefaultColDef", set: func(g *DataGrid) { g.SetDefaultColDef(defaults) }, got: func(g *DataGrid) any { return g.DefaultColDef() }, want: defaults, always: true},
		{name: "Length", set: func(g *DataGrid) { g.SetLength(func() int { return 3 }) }, got: func(g *DataGrid) any { return g.Length()() }, want: 3, always: true},
		{name: "LengthNil", set: func(g *DataGrid) { g.SetLength(nil) }, got: func(g *DataGrid) any { return g.RowCount() }, want: 0, always: true},
		{
			name: "RowData", set: func(g *DataGrid) { g.SetRowData(func(row int) any { return numbersRow(row + 7) }) },
			got: func(g *DataGrid) any { return g.RowData()(0) }, want: numbersRow(7), always: true,
		},
		{name: "RowDataNil", set: func(g *DataGrid) { g.SetRowData(nil) }, got: func(g *DataGrid) any { return g.RowData() == nil }, want: true, always: true},
		{name: "SelectionMode", set: func(g *DataGrid) { g.SetSelectionMode(SelectionMultiCell) }, got: func(g *DataGrid) any { return g.SelectionMode() }, want: SelectionMultiCell},
		optionCase("RowHeight", func(o *GridOptions) { o.RowHeight = 60 }),
		optionCase("HeaderHeight", func(o *GridOptions) { o.HeaderHeight = 70 }),
		optionCase("Density", func(o *GridOptions) { o.Density = gridTheme.DensitySpacious }),
		optionCase("Pagination", func(o *GridOptions) { o.Pagination, o.PageSize = true, 2 }),
		optionCase("HideSeparators", func(o *GridOptions) { o.HideSeparators = true }),
		optionCase("RowAlternation", func(o *GridOptions) { o.RowAlternation = true }),
		optionCase("CheckboxSelection", func(o *GridOptions) { o.CheckboxSelection = true }),
		optionCase("ShowStatusBar", func(o *GridOptions) { o.ShowStatusBar = true }),
		optionCase("FloatingFilters", func(o *GridOptions) { o.FloatingFilters = true }),
		optionCase("RowDragEnabled", func(o *GridOptions) { o.RowDragEnabled = true }),
		{
			name: "Options/RowHeightFunc",
			set: func(g *DataGrid) {
				setOptions(g, func(o *GridOptions) { o.RowHeightFunc = func(row int) float32 { return float32(20 + 10*row) } })
			},
			got: func(g *DataGrid) any { return g.Options().RowHeightFunc(2) }, want: float32(40), always: true,
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			fresh := numbersGrid()
			tt.set(fresh)
			want := onScreen(t, fresh).Capture()

			g := numbersGrid()
			c := onScreen(t, g)
			before := c.Capture()
			tt.set(g)
			assert.Equal(t, tt.want, tt.got(g))
			drawFrame(g, c)
			got := c.Capture()
			assert.True(t, samePicture(t, want, got), "the change is not shown")
			assert.False(t, samePicture(t, before, got), "the case proves nothing: nothing changed")
			assert.Equal(t, fresh.MinSize(), g.MinSize())

			// A redraw gives the background its colour back.
			odd := color.NRGBA{R: 1, G: 2, B: 3, A: 255}
			bg := drawnBy(g).Objects()[0].(*canvas.Rectangle)
			bg.SetFillColor(odd)
			tt.set(g)
			drawFrame(g, c)
			assert.Equal(t, tt.always, bg.FillColor() != odd, "drawn for the same value")
			bg.SetFillColor(odd)
			g.Refresh()
			drawFrame(g, c)
			assert.NotEqual(t, odd, bg.FillColor(), "the check proves nothing: a redraw keeps the colour")
		})
	}
}

// Taking an option back leaves nothing of it.
func TestDataGrid_SetOptions_Back(t *testing.T) {
	test.NewTempApp(t)
	g := numbersGrid()
	c := onScreen(t, g)
	plain, top, height := c.Capture(), g.bodyTop(), g.bodyHeight(320)
	g.SetOptions(GridOptions{
		RowHeight: 50, HeaderHeight: 60, Density: gridTheme.DensityCompact, Pagination: true, PageSize: 2,
		HideSeparators: true, RowAlternation: true, CheckboxSelection: true, ShowStatusBar: true,
		FloatingFilters: true, RowDragEnabled: true, RowHeightFunc: func(int) float32 { return 33 },
	})
	assert.Equal(t, float32(60+floatingFilterHeight), g.bodyTop(), "at once, before the frame")
	assert.Equal(t, 2, g.RowCount())
	drawFrame(g, c)
	require.False(t, samePicture(t, plain, c.Capture()))

	g.SetOptions(GridOptions{})
	assert.Equal(t, []any{top, height, 5, 1}, []any{g.bodyTop(), g.bodyHeight(320), g.RowCount(), g.PageCount()})
	drawFrame(g, c)
	assert.True(t, samePicture(t, plain, c.Capture()))
}

// Another page size starts at the first page, and any other option keeps the page.
func TestDataGrid_SetOptions_Page(t *testing.T) {
	test.NewTempApp(t)
	g := numbersGrid()
	setOptions(g, func(o *GridOptions) { o.Pagination, o.PageSize = true, 2 })
	g.API().SetPage(1)
	setOptions(g, func(o *GridOptions) { o.RowAlternation = true })
	assert.Equal(t, 1, g.CurrentPage())
	setOptions(g, func(o *GridOptions) { o.PageSize = 3 })
	assert.Equal(t, []int{0, 2, 3}, []int{g.CurrentPage(), g.PageCount(), g.RowCount()})
}

// A filter field or a checkbox that goes away doesn't keep the focus.
func TestDataGrid_SetOptions_Focus(t *testing.T) {
	test.NewTempApp(t)
	g := numbersGrid()
	g.SetOptions(GridOptions{FloatingFilters: true, CheckboxSelection: true})
	c := onScreen(t, g)
	focusables := func() (out []event.Focusable) {
		var walk func(o core.CanvasObject)
		walk = func(o core.CanvasObject) {
			if f, ok := o.(event.Focusable); ok && (g.floatingFilterRow != nil && g.floatingFilterRow.HoldsFocusable(f) || g.cellsWidget.HoldsFocusable(f)) {
				out = append(out, f)
				return
			}
			switch o := o.(type) {
			case *bellui.Container:
				for _, child := range o.Objects() {
					walk(child)
				}
			case core.Widget:
				for _, child := range test.WidgetRenderer(o).Objects() {
					walk(child)
				}
			}
		}
		walk(g)
		return out
	}
	all := focusables()
	require.Len(t, all, 3+5, "three filters and five boxes")
	for _, f := range all {
		g.SetOptions(GridOptions{FloatingFilters: true, CheckboxSelection: true})
		drawFrame(g, c)
		c.Focus(focusables()[0])
		c.Focus(f)
		if c.Focused() != f { // a new filter row has other fields
			continue
		}
		g.SetOptions(GridOptions{RowAlternation: true})
		assert.Nil(t, c.Focused())
	}

	c.Focus(g)
	g.SetOptions(GridOptions{})
	assert.Equal(t, event.Focusable(g), c.Focused(), "the grid keeps its own focus")
}

// The length and the rows can change one after the other: the grid reads neither
// until both are there.
func TestDataGrid_SetLengthThenRowData(t *testing.T) {
	test.NewTempApp(t)
	small := []string{"b", "a"}
	g := NewDataGrid([]*ColumnDef{{Field: "v"}}, func() int { return len(small) }, func(i int) any { return map[string]any{"v": small[i]} })
	c := onScreen(t, g)
	g.API().SetSort(SortItem{ColID: "v", Direction: SortAscending})
	drawFrame(g, c)
	big := []string{"d", "c", "b", "a"}
	g.SetLength(func() int { return len(big) })
	g.SetRowData(func(i int) any { return map[string]any{"v": big[i]} })
	drawFrame(g, c)
	assert.Equal(t, 4, g.RowCount())
	assert.Equal(t, 3, g.SourceRow(0), "sorted")
}

// The lists are the grid's own.
func TestDataGrid_ListsAreCopies(t *testing.T) {
	test.NewTempApp(t)
	defs := []*ColumnDef{{Field: "a"}, {Field: "b"}}
	g := NewDataGrid(defs, func() int { return 1 }, numbersRow)
	defs[0] = nil
	g.ColumnDefs()[1] = nil
	g.ResolveColumns()
	assert.Equal(t, 2, g.ColumnCount())
	defs = []*ColumnDef{{Field: "a"}}
	g.SetColumnDefs(defs)
	defs[0] = nil
	g.ResolveColumns()
	assert.Equal(t, 1, g.ColumnCount())

	sort := []SortItem{{ColID: "a", Direction: SortAscending}}
	g.SetOnSortChanged(func(m []SortItem) { m[0].ColID = "handler" })
	var heard string
	g.AddSortChangedListener(func(m []SortItem) { heard = m[0].ColID })
	g.API().SetSort(sort...)
	sort[0].ColID = "caller"
	assert.Equal(t, "a", heard)
	assert.Equal(t, "a", g.API().GetSort()[0].ColID)
}

func TestDataGrid_SetMasterDetail(t *testing.T) {
	test.NewTempApp(t)
	detail := func(c color.Color, height float32) MasterDetailConfig {
		return MasterDetailConfig{Enabled: true, DetailHeight: height, DetailRenderer: func(int) core.CanvasObject { return canvas.NewRectangle(c) }}
	}
	red, green := detail(color.NRGBA{R: 200, A: 255}, 40), detail(color.NRGBA{G: 200, A: 255}, 70)
	expanded := func(m MasterDetailConfig) *DataGrid {
		g := numbersGrid()
		g.SetMasterDetail(m)
		g.ToggleDetail(0)
		return g
	}
	want := onScreen(t, expanded(green)).Capture()
	g := expanded(red)
	c := onScreen(t, g)
	require.False(t, samePicture(t, want, c.Capture()))
	second := func() float32 { pos, _ := g.cellWidgetRect(CellID{Row: 1, Col: 1}); return pos.Y }
	y := second()
	g.SetMasterDetail(green)
	assert.Equal(t, y+30, second(), "at once, before the frame")
	assert.Equal(t, float32(70), g.MasterDetail().DetailHeight)
	drawFrame(g, c)
	assert.True(t, samePicture(t, want, c.Capture()))
	g.SetMasterDetail(MasterDetailConfig{})
	drawFrame(g, c)
	assert.True(t, samePicture(t, onScreen(t, numbersGrid()).Capture(), c.Capture()))
}

func TestDataGrid_SwipeActionSetters(t *testing.T) {
	test.NewTempApp(t)
	g := numbersGrid()
	c := onScreen(t, g)
	named := func(s string) func(int) []RowSwipeAction {
		return func(int) []RowSwipeAction { return []RowSwipeAction{{Label: s}} }
	}
	assert.Nil(t, g.LeadingSwipeActions())
	assert.Nil(t, g.TrailingSwipeActions())
	for _, set := range []func(func(int) []RowSwipeAction){g.SetLeadingSwipeActions, g.SetTrailingSwipeActions} {
		g.swipe.src, g.swipe.offset = 2, 30
		set(named("x"))
		assert.Equal(t, -1, g.swipe.src, "an open row shows the old buttons, so it closes")
	}
	g.SetLeadingSwipeActions(named("lead"))
	g.SetTrailingSwipeActions(named("trail"))
	drawFrame(g, c)
	assert.Equal(t, "lead", g.LeadingSwipeActions()(0)[0].Label)
	assert.Equal(t, "trail", g.TrailingSwipeActions()(0)[0].Label)
	assert.Len(t, g.RowSwipeMenuItems(0), 2)
}

// A grid nobody has drawn is set up without drawing it.
func TestDataGrid_SettersBeforeAFrame(t *testing.T) {
	test.NewTempApp(t)
	g := numbersGrid()
	g.SetOptions(GridOptions{ShowStatusBar: true, FloatingFilters: true, Pagination: true, PageSize: 2})
	g.SetColumnDefs([]*ColumnDef{{Field: "b"}})
	g.SetSelectionMode(SelectionMultiRow)
	g.SetOnCellClicked(func(CellID) {})
	assert.False(t, g.rendered)
	assert.Nil(t, g.floatingFilterRow)
}

// A row the app has no data for yet is blank, in the scrolling band and the pinned ones,
// and doesn't keep the text of the row its cells drew before.
func TestDataGrid_RowWithoutData(t *testing.T) {
	test.NewTempApp(t)
	loaded := true
	g := NewDataGrid([]*ColumnDef{{Field: "b", Pinned: PinLeft}, {Field: "c"}}, func() int { return 1 }, func(row int) any {
		if !loaded {
			return nil
		}
		return numbersRow(row)
	})
	c := onScreen(t, g)
	full := c.Capture()
	loaded = false
	g.RefreshData()
	drawFrame(g, c)
	blank := c.Capture()
	fresh := NewDataGrid([]*ColumnDef{{Field: "b", Pinned: PinLeft}, {Field: "c"}}, func() int { return 1 }, func(int) any { return nil })
	assert.True(t, samePicture(t, onScreen(t, fresh).Capture(), blank))
	loaded = true
	g.RefreshData()
	drawFrame(g, c)
	assert.True(t, samePicture(t, full, c.Capture()))
}

// What the user is in the middle of ends when its option goes.
func TestDataGrid_SetOptions_EndsGestures(t *testing.T) {
	test.NewTempApp(t)
	g := numbersGrid()
	g.SetOptions(GridOptions{RowDragEnabled: true})
	onScreen(t, g)
	g.lift.active, g.pressRow = true, 2
	setOptions(g, func(o *GridOptions) { o.RowAlternation = true })
	assert.True(t, g.lift.active)
	assert.Equal(t, 2, g.pressRow)
	g.SetOptions(GridOptions{HideTapFeedback: true})
	assert.False(t, g.lift.active)
	assert.Equal(t, -1, g.pressRow)
}
