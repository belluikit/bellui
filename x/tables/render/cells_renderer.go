package render

import (
	"image/color"
	"slices"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

// cellKey identifies a visible cell.
type cellKey struct {
	row, col int
}

// checkboxCellWidth is the rendered width of the per-row select control inside
// the leading checkbox-selection column. Shared by the realized renderer and
// the off-screen virtual-node provider so both report the same cell geometry.
const checkboxCellWidth = 30

// SelectionColumnWidth is the width of the checkbox-selection column: the
// select control and the gap after it. The column is the first of the
// scrolling main band, so the main columns start this far into the band, and
// the header, the floating filters, hit-testing and the content width all
// count it (#1498).
const SelectionColumnWidth float32 = checkboxCellWidth + 2

// RowSelectionToggler is an optional capability of a GridAccess: a grid whose
// rows' select checkboxes toggle their row, adding or removing it and keeping
// the others (#1504). A grid without it gets SelectCell(row, -1), a selection
// as by a press on the row's first cell.
type RowSelectionToggler interface {
	ToggleRowSelected(row int)
}

// toggleRow is what a click on display row's select checkbox does.
func toggleRow(grid GridAccess, row int) {
	if t, ok := grid.(RowSelectionToggler); ok {
		t.ToggleRowSelected(row)
		return
	}
	grid.SelectCell(row, -1)
}

// checkboxColumnShower is the optional capability a RegionLayoutAccess has
// when its grid can show the checkbox-selection column. GridAccess has it too.
type checkboxColumnShower interface {
	ShowCheckboxColumn() bool
}

// selectionLead returns the width of the checkbox-selection column at the start
// of g's main band: SelectionColumnWidth when g shows that column, else 0. A
// grid without the capability has no such column.
func selectionLead(g any) float32 {
	if s, ok := g.(checkboxColumnShower); ok && s.ShowCheckboxColumn() {
		return SelectionColumnWidth
	}
	return 0
}

// Tree-data layout. TreeIndentPerLevel is the horizontal indentation added to a
// tree row's first main column per depth level; TreeToggleWidth is the
// disclosure-chevron slot that follows that indent (and doubles as the chevron
// click target). Exported so the root package's geometry (first-column indent
// and the chevron hit-test) shares one source of truth with the renderer.
const (
	TreeIndentPerLevel float32 = 16
	TreeToggleWidth    float32 = 16
)

// CellsRenderer manages the visible cell CanvasObjects.
type CellsRenderer struct {
	cells   *CellsWidget
	visible map[cellKey]core.CanvasObject // values are *cellHost
	objects []core.CanvasObject

	// hostPool recycles accessible cell hosts (and the content each owns) by
	// column type name, so main cells bypass the shared cell pool used by
	// pinned cells and each content stays 1:1 with its host.
	hostPool map[string][]*cellHost

	rowBgs     []*canvas.Rectangle
	trailBgs   []*canvas.Rectangle // covers past the visible right edge (#1257)
	checkboxes []*widget.Check
	// checkboxHosts wraps each pooled select checkbox in a cellHost so assistive
	// tech sees a RoleTableCell (at absolute column 0) carrying the row's
	// selection state, with the interactive widget.Check reachable inside it.
	checkboxHosts []*cellHost
	detailBgs     []*canvas.Rectangle
	cellSels      []*canvas.Rectangle // highlights of cells selected on their own (#1524)
	// focusRing outlines the keyboard cursor's cell while the grid has focus
	// (#1512). Before, the cursor was announced to screen readers but never
	// drawn, so Tab into the grid, the arrows and Option+Up/Down showed
	// nothing on screen.
	focusRing    *canvas.Rectangle
	chevrons     []*canvas.Image
	masterA11y   []*masterRowA11y
	treeChevrons []*canvas.Image
	treeA11y     []*treeRowA11y
}

// masterRowA11y is an invisible accessible node overlaid on a master row's
// disclosure area so assistive tech can announce and toggle its expandable
// detail band. A master row already exposes its data as RoleTableCell cells;
// this adds a Button carrying the ExpandCollapse pattern (StateExpanded + one
// expand/collapse action routed to ToggleDetail), mirroring groupRowA11y for
// group headers. It is a Button (not a RoleTableRow) so it reads as a disclosure
// control and does not compete with the cells the platform groups into the row.
// Not Tappable/Hoverable — the grid's geometry hit-testing still handles the
// chevron click.
type masterRowA11y struct {
	widget.BaseWidget
	grid     GridAccess
	row      int
	label    string
	expanded bool
}

var (
	_ core.Accessible         = (*masterRowA11y)(nil)
	_ core.AccessibleStateful = (*masterRowA11y)(nil)
	_ core.AccessibleActioner = (*masterRowA11y)(nil)
)

func newMasterRowA11y(grid GridAccess) *masterRowA11y {
	m := &masterRowA11y{grid: grid}
	m.ExtendBaseWidget(m)
	return m
}

func (m *masterRowA11y) set(row int, rowLabel string, expanded bool) {
	m.row = row
	if rowLabel != "" {
		m.label = rowLabel + " details"
	} else {
		m.label = "Row details"
	}
	m.expanded = expanded
}

func (m *masterRowA11y) CreateRenderer() core.WidgetRenderer {
	m.ExtendBaseWidget(m)
	return widget.NewSimpleRenderer(canvas.NewRectangle(color.Transparent))
}

func (m *masterRowA11y) AccessibleRole() core.AccessibleRole { return core.RoleButton }
func (m *masterRowA11y) AccessibleLabel() string             { return m.label }

// AccessibleState reports StateExpanded when the detail band is open.
func (m *masterRowA11y) AccessibleState() core.AccessibleState {
	if m.expanded {
		return core.StateExpanded
	}
	return 0
}

// AccessibleActions exposes the one relevant expand/collapse action for the
// row's current disclosure state (mirroring groupRowA11y and tree branches).
func (m *masterRowA11y) AccessibleActions() []core.AccessibleAction {
	if m.expanded {
		return []core.AccessibleAction{{Name: core.ActionCollapse, Description: "Collapse row detail"}}
	}
	return []core.AccessibleAction{{Name: core.ActionExpand, Description: "Expand row detail"}}
}

// PerformAccessibleAction toggles the detail band when the requested action
// matches its current state, routing through the same ToggleDetail path a click
// on the disclosure chevron uses.
func (m *masterRowA11y) PerformAccessibleAction(name string) {
	if m.grid == nil || gridDisabled(m.grid) {
		return
	}
	switch name {
	case core.ActionExpand:
		if !m.expanded {
			m.grid.ToggleDetail(m.row)
		}
	case core.ActionCollapse:
		if m.expanded {
			m.grid.ToggleDetail(m.row)
		}
	}
}

// treeRowA11y is an invisible accessible node overlaid on a tree parent row's
// disclosure area so assistive tech announces and toggles its child rows. Unlike
// master-detail (a Button) and group headers (a RoleTableRow), a tree node reads
// as a RoleTreeItem carrying its nesting level (AccessibleLevel) plus the
// ExpandCollapse pattern (StateExpanded + one expand/collapse action routed to
// ToggleTreeNode). Only parent rows (HasChildren) get one — leaf rows expose
// their data as ordinary RoleTableCell cells. Not Tappable/Hoverable; the grid's
// geometry hit-testing still handles the chevron click.
type treeRowA11y struct {
	widget.BaseWidget
	grid     GridAccess
	row      int
	label    string
	level    int
	expanded bool
}

var (
	_ core.Accessible         = (*treeRowA11y)(nil)
	_ core.AccessibleStateful = (*treeRowA11y)(nil)
	_ core.AccessibleActioner = (*treeRowA11y)(nil)
	_ core.AccessibleLeveler  = (*treeRowA11y)(nil)
)

func newTreeRowA11y(grid GridAccess) *treeRowA11y {
	t := &treeRowA11y{grid: grid}
	t.ExtendBaseWidget(t)
	return t
}

// set records the row's identity and disclosure state. level is 1-based (a root
// node is level 1), matching core.AccessibleLeveler; the renderer passes depth+1.
func (t *treeRowA11y) set(row int, rowLabel string, level int, expanded bool) {
	t.row = row
	t.label = rowLabel
	t.level = level
	t.expanded = expanded
}

func (t *treeRowA11y) CreateRenderer() core.WidgetRenderer {
	t.ExtendBaseWidget(t)
	return widget.NewSimpleRenderer(canvas.NewRectangle(color.Transparent))
}

func (t *treeRowA11y) AccessibleRole() core.AccessibleRole { return core.RoleTreeItem }
func (t *treeRowA11y) AccessibleLabel() string             { return t.label }

// AccessibleLevel returns the 1-based nesting level so AT can announce tree depth.
func (t *treeRowA11y) AccessibleLevel() int { return t.level }

// AccessibleState reports StateExpanded when the node is open (its absence means
// collapsed).
func (t *treeRowA11y) AccessibleState() core.AccessibleState {
	if t.expanded {
		return core.StateExpanded
	}
	return 0
}

// AccessibleActions exposes the one relevant expand/collapse action for the
// node's current state, so the UIA ExpandCollapse pattern maps onto it.
func (t *treeRowA11y) AccessibleActions() []core.AccessibleAction {
	if t.expanded {
		return []core.AccessibleAction{{Name: core.ActionCollapse, Description: "Collapse tree node"}}
	}
	return []core.AccessibleAction{{Name: core.ActionExpand, Description: "Expand tree node"}}
}

// PerformAccessibleAction toggles the node when the requested action matches its
// current state, routing through the same ToggleTreeNode path a chevron click and
// the keyboard handler use.
func (t *treeRowA11y) PerformAccessibleAction(name string) {
	if t.grid == nil || gridDisabled(t.grid) {
		return
	}
	switch name {
	case core.ActionExpand:
		if !t.expanded {
			t.grid.ToggleTreeNode(t.row)
		}
	case core.ActionCollapse:
		if t.expanded {
			t.grid.ToggleTreeNode(t.row)
		}
	}
}

// NewCellsRenderer creates a renderer for the CellsWidget.
func NewCellsRenderer(cells *CellsWidget) *CellsRenderer {
	return &CellsRenderer{
		cells:   cells,
		visible: make(map[cellKey]core.CanvasObject),
	}
}

func (r *CellsRenderer) Layout(size geo.Size) { r.refreshCells() }

func (r *CellsRenderer) MinSize() geo.Size {
	return r.cells.viewport.ContentSize()
}

func (r *CellsRenderer) Refresh() { r.refreshCells() }

func (r *CellsRenderer) Objects() []core.CanvasObject { return r.objects }

func (r *CellsRenderer) Destroy() {
	r.visible = nil
	r.hostPool = nil
}

// obtainHost returns a recycled accessible cell host for the given column type,
// or a fresh one wrapping a newly created content object. Content stays 1:1
// with its host for the host's lifetime (mirroring fyne's tableCellHost), so
// main cells never touch the shared cell pool that pinned cells use.
func (r *CellsRenderer) obtainHost(typeName string, col int) *cellHost {
	if hosts := r.hostPool[typeName]; len(hosts) > 0 {
		h := hosts[len(hosts)-1]
		r.hostPool[typeName] = hosts[:len(hosts)-1]
		return h
	}
	content := r.cells.grid.CreateCell(col)
	if content == nil {
		// A column the viewport names that the grid no longer has (its
		// copy in a row layer can be a step behind): an empty cell, which
		// UpdateCell leaves alone.
		content = canvas.NewRectangle(color.Transparent)
	}
	return newCellHost(r.cells.grid, content, typeName)
}

// releaseHost returns a host (and the content it owns) to the pool for its
// column type so it can be reused when that cell scrolls back into view.
func (r *CellsRenderer) releaseHost(typeName string, h *cellHost) {
	if r.hostPool == nil {
		r.hostPool = map[string][]*cellHost{}
	}
	r.hostPool[typeName] = append(r.hostPool[typeName], h)
}

func (r *CellsRenderer) refreshCells() {
	grid := r.cells.grid
	vp := r.cells.viewport
	tc := resolveColors(grid)
	var ring *canvas.Rectangle // the keyboard cursor's outline, when its cell is drawn here

	visRows := vp.VisibleRows
	visCols := vp.VisibleCols

	// Guard: nothing to render if no visible rows or columns.
	if visRows.Max < visRows.Min || visCols.Max < visCols.Min ||
		grid.ColumnCount() == 0 || grid.RowCount() == 0 {
		r.objects = nil
		return
	}

	showCheckbox := grid.ShowCheckboxColumn()
	// Main columns occupy absolute display indices after the pinned-left block;
	// cell hosts report a11y coordinates in that absolute space (see cellHost).
	pinnedLeftCount := grid.PinnedLeftCount()

	estCells := max(0, (visRows.Max-visRows.Min+1)*(visCols.Max-visCols.Min+1))
	newVisible := make(map[cellKey]core.CanvasObject, estCells)
	objects := make([]core.CanvasObject, 0, estCells+64)

	bgIdx := 0
	selIdx := 0
	cbIdx := 0
	detailIdx := 0
	chevIdx := 0
	mdIdx := 0
	treeChevIdx := 0
	treeA11yIdx := 0
	toggleW := grid.DetailToggleWidth()

	for row := visRows.Min; row <= visRows.Max; row++ {
		y, rowH := vp.RowY(row)
		totalW := vp.ContentSize().Width

		// An expanded master row's full height splits into a cell band (top,
		// cellH) that hosts the data cells and a detail band (bottom, bandH).
		bandH := grid.DetailBandHeight(row)
		cellH := rowH - bandH

		// Row background (cell band only)
		if bgIdx >= len(r.rowBgs) {
			r.rowBgs = append(r.rowBgs, canvas.NewRectangle(color.Transparent))
		}
		rowBg := r.rowBgs[bgIdx]
		bgIdx++

		rowBg.SetFillColor(rowBgColor(grid, row, tc))
		gap := rowIsGap(grid, row)
		if gap {
			rowBg.SetFillColor(tc.Background) // an empty slot, never selected (#1593)
		}
		rowBgW := totalW
		if grid.IsGroupRow(row) {
			// The GroupRowOverlay leaves the scroll bar strip uncovered, so the
			// group colour under the bar comes from here, across the whole
			// band even where the columns end short of it.
			rowBgW = geo.Max(totalW, r.cells.Size().Width)
		}
		rowBg.Move(geo.NewPos(0, y))
		bgH := cellH
		if gap {
			bgH = rowH // the slot is empty to its foot, detail band and all (#1596)
		}
		rowBg.Resize(geo.NewSize(rowBgW, bgH))
		rowBg.Show()
		objects = append(objects, rowBg)
		// A selected cell's highlight goes here, just above the row's
		// background, so the row's checkbox and chevrons stay above it.
		selAt := len(objects)

		// Detail band: a background panel plus the consumer's detail content.
		// A moved row's gap has none: its detail moves with it (#1596).
		if bandH > 0 && !gap {
			if detailIdx >= len(r.detailBgs) {
				r.detailBgs = append(r.detailBgs, canvas.NewRectangle(color.Transparent))
			}
			db := r.detailBgs[detailIdx]
			detailIdx++
			db.SetFillColor(tc.RowAlternate)
			db.Move(geo.NewPos(0, y+cellH))
			db.Resize(geo.NewSize(totalW, bandH))
			db.Show()
			objects = append(objects, db)

			if content := grid.DetailContent(row); content != nil && !r.cells.omitDetail {
				content.Move(geo.NewPos(0, y+cellH))
				content.Resize(geo.NewSize(totalW, bandH))
				content.Show()
				objects = append(objects, content)
			}
		}

		// Group header row: no cells. Its visuals and accessible RoleTableRow
		// node are drawn once at the DataGrid level by the GroupRowOverlay,
		// spanning the full row across every band (#110, #111). A moved row's
		// gap has none either: it is empty until the row lands (#1593).
		if grid.IsGroupRow(row) || gap {
			continue
		}

		// Checkbox column — the interactive widget.Check is wrapped in a cellHost
		// so AT sees a RoleTableCell at absolute column 0 (the leading select
		// column) carrying the row's selection state, with the check reachable
		// inside it. The host's sentinel column -1 maps to reported column 0.
		checkboxW := float32(0)
		if showCheckbox {
			if cbIdx >= len(r.checkboxes) {
				cb := widget.NewCheck("", nil)
				host := newCellHost(grid, cb, "")
				host.col = -1
				// The box's own tap (or accessible toggle) is what toggles the
				// row; the grid's press there does nothing (#1504).
				cb.SetOnChanged(func(bool) { toggleRow(grid, host.row) })
				r.checkboxes = append(r.checkboxes, cb)
				r.checkboxHosts = append(r.checkboxHosts, host)
			}
			cb := r.checkboxes[cbIdx]
			host := r.checkboxHosts[cbIdx]
			cbIdx++
			// Set the state directly: SetChecked would report it as a click
			// and toggle the row back.
			if selected := grid.IsSelected(row, 0); cb.Checked() != selected {
				cb.SetCheckedSilently(selected)
				cb.Refresh()
			}
			syncDisabled(cb, gridDisabled(grid))
			host.row = row
			host.Move(geo.NewPos(0, y))
			host.Resize(geo.NewSize(checkboxCellWidth, cellH))
			objects = append(objects, host)
			checkboxW = SelectionColumnWidth
		}

		// Disclosure chevron for master rows, in the reserved left indent.
		// Rendered here only when the first visible column is a main column; with
		// pinned-left columns the chevron moves to the first pinned column (see
		// pinned_cells.go), mirroring the tree disclosure.
		if toggleW > 0 && grid.IsMasterRow(row) && pinnedLeftCount == 0 {
			if chevIdx >= len(r.chevrons) {
				r.chevrons = append(r.chevrons, newDisclosureImage())
			}
			chev := r.chevrons[chevIdx]
			chevIdx++
			setDisclosure(chev, bandH > 0, gridDisabled(grid))
			chev.Move(geo.NewPos(checkboxW+4, y+(cellH-disclosureSize)/2))
			chev.Resize(geo.NewSize(toggleW, disclosureSize))
			objects = append(objects, chev)

			// Accessible disclosure control (semantics only, invisible), read
			// before the row's cells. Labelled by the row's first-column value.
			if mdIdx >= len(r.masterA11y) {
				r.masterA11y = append(r.masterA11y, newMasterRowA11y(grid))
			}
			ma := r.masterA11y[mdIdx]
			mdIdx++
			ma.set(row, grid.AccessibleCellText(row, 0), bandH > 0)
			ma.Move(geo.NewPos(checkboxW, y))
			ma.Resize(geo.NewSize(toggleW+8, cellH))
			objects = append(objects, ma)
		}

		// Disclosure chevron + a11y for tree parent rows. The chevron sits after
		// the row's depth indent, in its reserved slot before the first column's
		// content; leaf rows are indented but get no chevron. Rendered here only
		// when the first visible column is a main column; with pinned-left columns
		// the disclosure moves to the first pinned column (see pinned_cells.go).
		if grid.IsTreeRow(row) && pinnedLeftCount == 0 {
			depth, hasChildren, expanded := grid.TreeRowInfo(row)
			if hasChildren {
				if treeChevIdx >= len(r.treeChevrons) {
					r.treeChevrons = append(r.treeChevrons, newDisclosureImage())
				}
				chev := r.treeChevrons[treeChevIdx]
				treeChevIdx++
				setDisclosure(chev, expanded, gridDisabled(grid))
				depthIndent := checkboxW + float32(depth)*TreeIndentPerLevel
				chev.Move(geo.NewPos(depthIndent+2, y+(cellH-disclosureSize)/2))
				chev.Resize(geo.NewSize(TreeToggleWidth, disclosureSize))
				objects = append(objects, chev)

				// Accessible RoleTreeItem disclosure node (semantics only,
				// invisible), read before the row's cells. Labelled by the row's
				// first-column value; level is 1-based (root = 1).
				if treeA11yIdx >= len(r.treeA11y) {
					r.treeA11y = append(r.treeA11y, newTreeRowA11y(grid))
				}
				ta := r.treeA11y[treeA11yIdx]
				treeA11yIdx++
				ta.set(row, grid.AccessibleCellText(row, 0), depth+1, expanded)
				ta.Move(geo.NewPos(depthIndent, y))
				ta.Resize(geo.NewSize(TreeToggleWidth+8, cellH))
				objects = append(objects, ta)
			}
		}

		// Data cells — viewport only contains main (non-pinned) columns,
		// so render all visible viewport columns.
		rowSelected := grid.IsSelected(row, -1)
		col := visCols.Min
		for col <= visCols.Max {
			span := grid.ColSpanAt(row, col)
			key := cellKey{row, col}
			typeName := grid.ColumnTypeName(col)

			var host *cellHost
			if existing, exists := r.visible[key]; exists && existing.(*cellHost).typeName == typeName {
				host = existing.(*cellHost)
				delete(r.visible, key)
			} else {
				host = r.obtainHost(typeName, col)
			}
			// Rendering/pooling stay in main-column space (key, UpdateCell); the
			// host's a11y coordinates are absolute display order.
			host.row, host.col = row, pinnedLeftCount+col

			// ColX already starts past the checkbox-selection column.
			x, colW := vp.ColX(col)
			spanW := colW
			for s := 1; s < span && col+s <= visCols.Max; s++ {
				_, sw := vp.ColX(col + s)
				spanW += sw + vp.Padding
			}

			// A cell selected on its own (the cell selection modes) is
			// highlighted under its content; a selected row is already
			// highlighted whole by its background (#1524).
			if !rowSelected && grid.IsSelected(row, pinnedLeftCount+col) {
				objects = slices.Insert(objects, selAt, core.CanvasObject(r.cellSelection(selIdx, x, y, spanW, cellH, tc.Selection)))
				selIdx++
			}

			// The first main column reserves a left indent for the disclosure
			// chevron (master-detail) or the tree depth + chevron (tree data),
			// so its content shifts right and shrinks to match.
			if col == 0 {
				if indent := r.firstColIndent(row); indent > 0 {
					x += indent
					spanW -= indent
				}
			}

			// UpdateCell fills the wrapped content (canvas.Text etc.); the host
			// only carries accessibility semantics, so it forwards the bare
			// content object.
			grid.UpdateCell(row, col, host.content)
			host.Move(geo.NewPos(x, y))
			host.Resize(geo.NewSize(spanW, cellH))

			newVisible[key] = host
			objects = append(objects, host)
			if grid.IsFocused(row, pinnedLeftCount+col) {
				ring = focusRingAt(&r.focusRing, x, y, spanW, cellH, tc.Primary)
			}
			col += span
		}
	}
	if ring != nil {
		objects = append(objects, ring) // above the cells
	}

	objects = r.coverTrailing(objects, tc)

	for _, obj := range r.visible {
		h := obj.(*cellHost)
		r.releaseHost(h.typeName, h)
	}
	r.visible = newVisible

	for i := bgIdx; i < len(r.rowBgs); i++ {
		r.rowBgs[i].Hide()
	}
	for i := detailIdx; i < len(r.detailBgs); i++ {
		r.detailBgs[i].Hide()
	}
	for i := selIdx; i < len(r.cellSels); i++ {
		r.cellSels[i].Hide()
	}

	// Right to left, everything placed above is mirrored across the cells'
	// width, so column 0 is at the right end and each row's checkbox and
	// disclosure at the right of it (#779). The renderer runs in the
	// widget's own direction, so the ambient direction is the grid's.
	r.cells.rtl = lang.IsRTLDirection()
	if r.cells.rtl {
		layout.MirrorChildren(objects, r.cells.Size().Width)
	}

	r.objects = objects
	// Rows, checkboxes and hosts made at this layout postdate any theme
	// override around the grid, so they take its scope here (#758).
	theme.MatchScope(r.cells, objects...)
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// firstColIndent returns the left indent reserved at the start of the given
// row's first main column: the tree depth + chevron slot for a tree row, else
// the master-detail disclosure width (uniform across rows when active). Tree and
// master-detail are alternative disclosure modes, so at most one is non-zero.
//
// Both disclosures live on the first VISIBLE column. When pinned-left columns
// exist that is a pinned column (rendered by PinnedCellsWidget), so the first
// MAIN column carries no indent here.
func (r *CellsRenderer) firstColIndent(row int) float32 {
	g := r.cells.grid
	if g.PinnedLeftCount() > 0 {
		return 0
	}
	if g.IsTreeRow(row) {
		return g.TreeFirstColIndent(row)
	}
	return g.DetailToggleWidth()
}

// coverTrailing appends, above the cells, a cover per visible row over the band
// past its visible right edge: under pinned-right and the scroll bar gutter
// beside it. A main column passing under pinned-right then cannot show its text
// in the gutter, and the cover's row colour carries the row on under the bar
// (#1257).
func (r *CellsRenderer) coverTrailing(objects []core.CanvasObject, tc ThemeColors) []core.CanvasObject {
	grid, vp := r.cells.grid, r.cells.viewport
	idx := 0
	if contentW := r.cells.Size().Width; grid.PinnedRightCount() > 0 && vp.ViewRight < contentW {
		for row := vp.VisibleRows.Min; row <= vp.VisibleRows.Max; row++ {
			y, rowH := vp.RowY(row)
			if idx >= len(r.trailBgs) {
				r.trailBgs = append(r.trailBgs, canvas.NewRectangle(color.Transparent))
			}
			c := r.trailBgs[idx]
			idx++
			c.SetFillColor(rowBgColor(grid, row, tc))
			c.Move(geo.NewPos(vp.ViewRight, y))
			c.Resize(geo.NewSize(contentW-vp.ViewRight, rowH))
			c.Show()
			objects = append(objects, c)
		}
	}
	for i := idx; i < len(r.trailBgs); i++ {
		r.trailBgs[i].Hide()
	}
	return objects
}

// cellSelection returns the i-th pooled highlight of a selected cell, placed
// over the cell.
func (r *CellsRenderer) cellSelection(i int, x, y, w, h float32, c color.Color) *canvas.Rectangle {
	if i >= len(r.cellSels) {
		r.cellSels = append(r.cellSels, canvas.NewRectangle(c))
	}
	sel := r.cellSels[i]
	sel.SetFillColor(c)
	sel.Move(geo.NewPos(x, y))
	sel.Resize(geo.NewSize(w, h))
	sel.Show()
	return sel
}

// rowBgColor is the background of a display row's cell band: the group colour
// on a group header, else selection over alternation over the plain background.
// Selection here is the row's (the row selection modes): a cell selected on
// its own is highlighted by itself, not by its row (#1524).
func rowBgColor(grid GridAccess, row int, tc ThemeColors) color.Color {
	switch {
	case grid.IsGroupRow(row):
		return tc.GroupRowBg
	case grid.IsSelected(row, -1):
		return tc.Selection
	case grid.IsAlternateRow(row):
		return tc.RowAlternate
	}
	return tc.Background
}

// focusRingAt places the outline of the keyboard cursor's cell, kept in
// *ring so a band reuses one rectangle, at x, y in the band, w by h.
func focusRingAt(ring **canvas.Rectangle, x, y, w, h float32, c color.Color) *canvas.Rectangle {
	if *ring == nil {
		*ring = canvas.NewRectangle(color.Transparent)
	}
	r := *ring
	r.SetFillColor(color.Transparent)
	r.SetStrokeColor(c)
	r.SetStrokeWidth(2)
	r.Move(geo.NewPos(x, y))
	r.Resize(geo.NewSize(w, h))
	r.Show()
	r.Refresh()
	return r
}
