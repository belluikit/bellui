package tables

import (
	"image/color"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"

	"github.com/belluikit/bellui/x/tables/v2/render"
)

// rowSwipeLayer draws the row a finger is swiping, and the actions it
// reveals, over the body (#1483). The bands under it each clip their own
// columns, so a row slid across them by moving its cells in each band would
// be cut at every band's edge. The layer draws the whole row again instead,
// pinned cells included, with the same cell widgets the bands use, each
// narrowed to the one row, and slides it as one piece over an opaque
// background that hides the row beneath.
//
// The layer is hidden while no row is swiped. While one is, a cover over the
// row (swipeCover) takes taps and sideways drags on it, so a tap closes the
// row rather than reaching a cell, and a sideways drag moves it even where
// the body could scroll that way.
type rowSwipeLayer struct {
	widget.BaseWidget

	grid *DataGrid

	// lifting makes this the layer of a row being moved by a drag (#1512,
	// datagrid_rowlift.go) rather than swiped: the copy follows the pointer
	// up and down, with no actions behind it and no cover over it.
	lifting bool
	// sticking makes this the copy of a row kept in view at an edge of the
	// body, stuck (pinned_rows.go), with neither.
	sticking bool
	stuck    stuckRow
	// holdCover takes the drag after a hold that took a row (lift mode,
	// #1590). Until the drag lifts the row, the layer draws the cover alone.
	holdCover *liftCover

	// vp is a copy of the grid's viewport with only the swiped row visible,
	// which the cell widgets below draw from.
	vp                      *render.Viewport
	cells                   *render.CellsWidget
	pinnedLeft, pinnedRight *render.PinnedCellsWidget
	cover                   *swipeCover
}

func newRowSwipeLayer(g *DataGrid) *rowSwipeLayer {
	l := &rowSwipeLayer{grid: g, vp: &render.Viewport{}}
	pool := render.NewCellPool()
	raw := rawRowAccess{g} // its row as itself, not as the bands draw it during a lift (#1593)
	l.cells = render.NewCellsWidget(raw, l.vp, pool)
	l.cells.OmitDetail()
	l.pinnedLeft = render.NewPinnedCellsWidget(raw, render.PinnedLeft, pool, l.vp)
	l.pinnedRight = render.NewPinnedCellsWidget(raw, render.PinnedRight, pool, l.vp)
	l.cover = &swipeCover{grid: g}
	l.cover.ExtendBaseWidget(l.cover)
	l.ExtendBaseWidget(l)
	l.Hide()
	return l
}

// newRowLiftLayer makes the layer that draws a row being moved (#1512).
func newRowLiftLayer(g *DataGrid) *rowSwipeLayer {
	l := newRowSwipeLayer(g)
	l.lifting = true
	l.cover.Hide()
	l.holdCover = newLiftCover(g)
	return l
}

func (l *rowSwipeLayer) CreateRenderer() core.WidgetRenderer {
	l.ExtendBaseWidget(l)
	r := &rowSwipeLayerRenderer{layer: l, bg: canvas.NewRectangle(color.Transparent), outline: canvas.NewRectangle(color.Transparent)}
	r.outline.Hide()
	r.mainBand = container.NewWithoutLayout(l.cells)
	r.mainClip = container.NewClip(r.mainBand)
	r.row = container.NewWithoutLayout(r.bg, l.pinnedLeft, r.mainClip, l.pinnedRight, r.outline, l.cover)
	if l.holdCover != nil {
		r.row.Add(l.holdCover)
	}
	r.band = container.NewWithoutLayout(r.row)
	r.clip = container.NewClip(r.band)
	return r
}

type rowSwipeLayerRenderer struct {
	layer *rowSwipeLayer

	// clip is the part of the row's rectangle inside the body; band, in it,
	// holds the buttons and then the row, which slides by the swipe's offset.
	clip *container.Clip
	band *bellui.Container
	row  *bellui.Container
	bg   *canvas.Rectangle
	// outline frames a lifted row above its cells (#1512).
	outline *canvas.Rectangle

	// The main columns scroll sideways under the pinned ones: in the row they
	// sit in their own clip, at the main band's place, moved by the body's
	// horizontal scroll.
	mainClip *container.Clip
	mainBand *bellui.Container

	buttons []*swipeActionButton
	objects []core.CanvasObject
}

func (r *rowSwipeLayerRenderer) Layout(size geo.Size) { r.refresh(size) }

func (r *rowSwipeLayerRenderer) MinSize() geo.Size { return geo.NewSize(0, 0) }

func (r *rowSwipeLayerRenderer) Refresh() { r.refresh(r.layer.Size()) }

func (r *rowSwipeLayerRenderer) Objects() []core.CanvasObject { return r.objects }

func (r *rowSwipeLayerRenderer) Destroy() {}

func (r *rowSwipeLayerRenderer) refresh(size geo.Size) {
	l := r.layer
	g := l.grid
	s := &g.swipe
	row, dx := -1, s.offset
	held := false // a hold took the row and no drag lifted it yet: only the cover
	switch {
	case l.sticking:
		row, dx = l.stuck.row, 0
	case l.lifting:
		if g.lift.active {
			row, dx = g.dragRow, 0
		} else if g.hold.active {
			row, dx, held = g.hold.row, 0, true
		}
	case s.src >= 0:
		row = g.displayRowForSource(s.src)
	}
	if row < 0 || row >= g.RowCount() || size.Width <= 0 || size.Height <= 0 {
		r.objects = nil
		return
	}

	// The row's cell band, in the layer's coordinates (the layer covers the
	// body), cut to the body.
	rowY, rowH := g.viewport.RowY(row)
	lifted := l.lifting && g.lift.active
	if lifted {
		// The lifted row's own place and height: the bands draw others in
		// it while it is lifted, at their heights (#1596).
		rowY, rowH = g.liftVP.RowY(row)
	}
	cellH := rowH - g.liftBand(row)
	y, _ := g.drawnRowY(row)
	if l.sticking {
		y = l.stuck.y
	}
	if l.lifting && !held {
		y = g.lift.pointerY - g.lift.grab // the copy follows the pointer
	}
	top, bottom := geo.Max(y, 0), geo.Min(y+cellH, size.Height)
	if bottom <= top {
		r.objects = nil
		return
	}
	width := size.Width
	var clipX, bar float32
	if l.sticking {
		// The row stays there while the body scrolls, so it leaves the
		// vertical bar in view.
		bar, _ = g.scrollBarInsets(g.scrollContent.Scroll().Size())
		if g.rtl {
			clipX = bar
		}
	}
	r.clip.Move(geo.NewPos(clipX, top))
	r.clip.Resize(geo.NewSize(width-bar, bottom-top))
	r.band.Move(geo.NewPos(-clipX, y-top))
	r.band.Resize(geo.NewSize(width, cellH))

	if !l.lifting && !l.sticking {
		r.layoutButtons(width, cellH)
	}

	// The row, slid by the offset over a background that hides the one the
	// bands draw beneath it.
	r.row.Move(geo.NewPos(dx, 0))
	r.row.Resize(geo.NewSize(width, cellH))
	colors := render.ResolveThemeColors()
	r.bg.SetFillColor(colors.Background)
	if held {
		r.bg.SetFillColor(color.Transparent) // the row shows through, under its tint
	}
	r.outline.Hide()
	if l.lifting && !held {
		// Outlined above its cells, so the lifted copy reads as picked up.
		r.outline.SetStrokeColor(colors.Primary)
		r.outline.SetStrokeWidth(1)
		r.outline.Move(geo.NewPos(0, 0))
		r.outline.Resize(geo.NewSize(width, cellH))
		r.outline.Show()
		r.outline.Refresh()
	}
	r.bg.Move(geo.NewPos(0, 0))
	r.bg.Resize(geo.NewSize(width, cellH))
	r.bg.Refresh()

	*l.vp = *g.viewport
	if lifted {
		l.vp.RowHeights = g.liftVP.RowHeights
		l.vp.RecomputeRowPositions()
	}
	l.vp.VisibleRows = render.Range{Min: row, Max: row}

	layout := g.visibleLayout()
	pad := g.cellPadding()
	mainX, pinnedRightX, pinnedRightW := g.bandAnchors(g.Size())
	pinnedLeftW := layout.pinnedLeftWidth(pad)
	mainW := width - mainX
	if pinnedRightW > 0 {
		mainW = pinnedRightX - mainX - pad
	}

	if pinnedLeftW > 0 {
		l.pinnedLeft.Move(geo.NewPos(0, 0))
		l.pinnedLeft.Resize(geo.NewSize(pinnedLeftW, cellH))
		l.pinnedLeft.Show()
		l.pinnedLeft.SetOffsetY(rowY)
	} else {
		l.pinnedLeft.Hide()
	}

	r.mainClip.Move(geo.NewPos(mainX, 0))
	r.mainClip.Resize(geo.NewSize(geo.Max(mainW, 0), cellH))
	r.mainBand.Move(geo.NewPos(0, 0))
	r.mainBand.Resize(geo.NewSize(geo.Max(mainW, 0), cellH))
	l.cells.Resize(l.cells.MinSize())
	cellsX := -g.offset.X
	if g.rtl {
		// The cells mirror themselves across their width, so column 0's
		// trailing edge is at the clip's right end when the offset is 0.
		cellsX = geo.Max(mainW, 0) + g.offset.X - l.cells.Size().Width
	}
	l.cells.Move(geo.NewPos(cellsX, -rowY))
	l.cells.Refresh()

	if pinnedRightW > 0 {
		l.pinnedRight.Move(geo.NewPos(pinnedRightX, 0))
		l.pinnedRight.Resize(geo.NewSize(pinnedRightW, cellH))
		l.pinnedRight.Show()
		l.pinnedRight.SetOffsetY(rowY)
	} else {
		l.pinnedRight.Hide()
	}

	l.cover.Move(geo.NewPos(0, 0))
	l.cover.Resize(geo.NewSize(width, cellH))
	if l.holdCover != nil {
		l.holdCover.Move(geo.NewPos(0, 0))
		l.holdCover.Resize(geo.NewSize(width, cellH))
	}
	g.mirrorPlaced(width, l.pinnedLeft, r.mainClip, l.pinnedRight) // as the bands are (#779)
	r.mainClip.Show()
	if held {
		// The row is drawn by the bands, under its tint; the layer only
		// holds the cover over it until the drag lifts it.
		l.pinnedLeft.Hide()
		l.pinnedRight.Hide()
		r.mainClip.Hide()
	}

	r.objects = []core.CanvasObject{r.clip}
	// Made after any theme override around the grid, so they take its scope
	// here, as the bands' rows do (#758).
	theme.MatchScope(l, r.clip)
}

// layoutButtons places the buttons of the side the row has slid off, from
// the row's outer edge inward, the first outermost. They sit where an open
// row leaves them, and the row covers what it has not uncovered yet. Past
// that they stretch to fill what it uncovered, and a row past a full swipe's
// threshold leaves only the first, filling it all.
func (r *rowSwipeLayerRenderer) layoutButtons(width, height float32) {
	g := r.layer.grid
	s := &g.swipe
	acts := s.actionsAt(s.offset)
	if s.offset == 0 {
		acts = nil
	}
	for len(r.buttons) < len(acts) {
		b := &swipeActionButton{grid: g}
		b.ExtendBaseWidget(b)
		r.buttons = append(r.buttons, b)
	}

	revealed := abs32(s.offset)
	full := g.fullSwipeAt(s.offset)
	total := g.swipeActionsWidth(acts)
	scale := float32(1)
	if total > 0 && revealed > total {
		scale = revealed / total
	}

	objs := make([]core.CanvasObject, 0, len(acts)+1)
	var at float32 // from the outer edge
	for i, b := range r.buttons {
		if i >= len(acts) {
			b.Hide()
			continue
		}
		w := g.swipeActionWidth(acts[i]) * scale
		if full {
			w = 0
			if i == 0 {
				w = revealed
			}
		}
		if w <= 0 {
			b.Hide()
			continue
		}
		x := at
		if s.offset < 0 {
			x = width - at - w
		}
		at += w
		b.set(acts[i], s.src)
		b.Move(geo.NewPos(x, 0))
		b.Resize(geo.NewSize(w, height))
		b.Show()
		objs = append(objs, b)
	}
	r.band.SetObjects(append(objs, r.row)...)
}

// swipeCover lies over the swiped row. A tap on it closes the row, and a
// sideways drag on it moves the row, so neither reaches what lies beneath: a
// cell, or the body, which would scroll. A drag up or down is left to the
// body, whose scrolling closes the row.
type swipeCover struct {
	widget.BaseWidget
	grid *DataGrid
}

var (
	_ event.Tappable    = (*swipeCover)(nil)
	_ event.Draggable   = (*swipeCover)(nil)
	_ event.DragClaimer = (*swipeCover)(nil)
)

func (c *swipeCover) CreateRenderer() core.WidgetRenderer {
	c.ExtendBaseWidget(c)
	return widget.NewSimpleRenderer(canvas.NewRectangle(color.Transparent))
}

func (c *swipeCover) Tapped(*event.PointEvent) { c.grid.closeSwipe(true) }

// ClaimsDrag takes a drag that runs mostly sideways.
func (c *swipeCover) ClaimsDrag(d geo.Delta) bool { return sideways(d) }

// Dragged moves the swiped row, which the drag started on.
func (c *swipeCover) Dragged(e *event.DragEvent) {
	g := c.grid
	if g.disabled || g.swipe.src < 0 {
		return
	}
	if g.swipe.gesture == gestureUndecided {
		g.swipe.gesture = gestureSwipe
		g.continueSwipe()
	}
	if g.swipe.gesture == gestureSwipe {
		g.moveSwipe(e.Dragged.DX)
	}
}

func (c *swipeCover) DragEnd() { c.grid.endSwipeGesture() }

// swipeActionButton is the button of one RowSwipeAction, under the swiped
// row.
type swipeActionButton struct {
	widget.BaseWidget
	grid   *DataGrid
	action RowSwipeAction
	src    int
}

var (
	_ event.Tappable  = (*swipeActionButton)(nil)
	_ core.Accessible = (*swipeActionButton)(nil)
)

func (b *swipeActionButton) set(a RowSwipeAction, src int) {
	b.action, b.src = a, src
	b.Refresh()
}

func (b *swipeActionButton) Tapped(*event.PointEvent) { b.grid.chooseSwipeAction(b.action, b.src) }

func (b *swipeActionButton) AccessibleRole() core.AccessibleRole { return core.RoleButton }

func (b *swipeActionButton) AccessibleLabel() string { return b.action.Label }

func (b *swipeActionButton) CreateRenderer() core.WidgetRenderer {
	b.ExtendBaseWidget(b)
	r := &swipeActionButtonRenderer{
		button: b,
		bg:     canvas.NewRectangle(color.Transparent),
		icon:   &canvas.Image{},
		label:  canvas.NewText("", color.Black),
	}
	r.icon.SetFillMode(canvas.ImageFillContain)
	r.label.SetAlignment(bellui.TextAlignCenter)
	r.objects = []core.CanvasObject{r.bg, r.icon, r.label}
	r.Refresh()
	return r
}

type swipeActionButtonRenderer struct {
	button  *swipeActionButton
	bg      *canvas.Rectangle
	icon    *canvas.Image
	label   *canvas.Text
	objects []core.CanvasObject
}

// swipeActionColors returns the colour of an action's button and of what is
// drawn on it, by its importance.
func swipeActionColors(i widget.Importance) (bg, fg bellui.ThemeColorName) {
	switch i {
	case widget.DangerImportance:
		return theme.ColorNameError, theme.ColorNameForegroundOnError
	case widget.WarningImportance:
		return theme.ColorNameWarning, theme.ColorNameForegroundOnWarning
	case widget.SuccessImportance:
		return theme.ColorNameSuccess, theme.ColorNameForegroundOnSuccess
	case widget.HighImportance:
		return theme.ColorNamePrimary, theme.ColorNameForegroundOnPrimary
	}
	return theme.ColorNameButton, theme.ColorNameForeground
}

func (r *swipeActionButtonRenderer) Refresh() {
	b := r.button
	bgName, fgName := swipeActionColors(b.action.Importance)
	r.bg.SetFillColor(theme.ColorForWidget(bgName, b))
	r.label.SetText(b.action.Label)
	r.label.SetColor(theme.ColorForWidget(fgName, b))
	r.label.SetTextSize(b.grid.swipeActionTextSize())
	if b.action.Icon != nil {
		r.icon.SetResource(theme.NewColoredResource(b.action.Icon, fgName))
		r.icon.Show()
	} else {
		r.icon.SetResource(nil)
		r.icon.Hide()
	}
	r.Layout(b.Size())
	r.bg.Refresh()
	r.icon.Refresh()
	r.label.Refresh()
}

// Layout centres the icon above the label in the button.
func (r *swipeActionButtonRenderer) Layout(size geo.Size) {
	r.bg.Move(geo.NewPos(0, 0))
	r.bg.Resize(size)
	textH := r.label.MinSize().Height
	iconS := float32(0)
	if r.icon.Visible() {
		iconS = theme.IconInlineSize()
	}
	gap := float32(0)
	if iconS > 0 && r.label.Text() != "" {
		gap = theme.InnerPadding() / 2
	}
	top := (size.Height - iconS - gap - textH) / 2
	r.icon.Move(geo.NewPos((size.Width-iconS)/2, top))
	r.icon.Resize(geo.NewSize(iconS, iconS))
	r.label.Move(geo.NewPos(0, top+iconS+gap))
	r.label.Resize(geo.NewSize(size.Width, textH))
}

func (r *swipeActionButtonRenderer) MinSize() geo.Size { return geo.NewSize(0, 0) }

func (r *swipeActionButtonRenderer) Objects() []core.CanvasObject { return r.objects }

func (r *swipeActionButtonRenderer) Destroy() {}
