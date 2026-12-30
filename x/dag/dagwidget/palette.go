package dagwidget

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"

	"github.com/belluikit/bellui/x/dag/v2/dag"
)

// Palette displays registered components grouped by category.
// Users can click a component to add it to the DAG canvas.
type Palette struct {
	widget.BaseWidget

	registry  *dag.Registry
	dagCanvas *DAGCanvas

	content *bellui.Container
}

// NewPalette creates a new component palette.
func NewPalette(registry *dag.Registry, dc *DAGCanvas) *Palette {
	p := &Palette{
		registry:  registry,
		dagCanvas: dc,
		content:   container.NewVBox(),
	}
	p.rebuild()
	p.ExtendBaseWidget(p)
	return p
}

// Registry returns the components on offer.
func (p *Palette) Registry() *dag.Registry { return p.registry }

// SetRegistry offers the components of another registry. After adding to the one
// it has, call [Palette.Rebuild].
func (p *Palette) SetRegistry(registry *dag.Registry) {
	if p.registry == registry {
		return
	}
	p.registry = registry
	p.rebuild()
}

// DAGCanvas returns the canvas that gets the nodes, or nil.
func (p *Palette) DAGCanvas() *DAGCanvas { return p.dagCanvas }

// SetDAGCanvas sets the canvas that gets the nodes. With nil, nothing can be added.
func (p *Palette) SetDAGCanvas(dc *DAGCanvas) { p.dagCanvas = dc }

// Rebuild shows what is in the registry now, after components were added to it.
func (p *Palette) Rebuild() {
	p.rebuild()
}

func (p *Palette) rebuild() {
	var items []core.CanvasObject

	var categories []string
	if p.registry != nil {
		categories = p.registry.Categories()
	}
	for _, cat := range categories {
		// Category header
		header := widget.NewRichTextFromMarkdown("**" + cat + "**")
		items = append(items, header)

		comps := p.registry.ByCategory(cat)
		for _, comp := range comps {
			item := newPaletteItem(comp, p)
			items = append(items, item)
		}

		// Spacer between categories
		items = append(items, widget.NewSeparator())
	}

	p.content.SetObjects(items...)
}

func (p *Palette) CreateRenderer() core.WidgetRenderer {
	scroll := container.NewScroll(p.content)
	scroll.SetMinSize(geo.NewSize(240, 0))
	return widget.NewSimpleRenderer(scroll)
}

// paletteItem is a single component entry in the palette.
// It supports both click (adds at center) and drag-and-drop (adds at drop position).
// On touch the drag needs a long-press first (bellui#1296), so that a plain
// swipe on an entry scrolls the palette.
type paletteItem struct {
	widget.BaseWidget

	component  *dag.Component
	palette    *Palette
	lastAbsPos geo.Position // updated during drag
	dragging   bool
	// held is set by a hold-fired long-press and cleared when the press ends
	// in a drag or a mouse release, or a new mouse press starts.
	held bool
}

func newPaletteItem(comp *dag.Component, p *Palette) *paletteItem {
	item := &paletteItem{
		component: comp,
		palette:   p,
	}
	item.ExtendBaseWidget(item)
	return item
}

var (
	_ event.Tappable         = (*paletteItem)(nil)
	_ event.Draggable        = (*paletteItem)(nil)
	_ event.LongPressable    = (*paletteItem)(nil)
	_ desktop.Mouseable      = (*paletteItem)(nil)
	_ desktop.Cursorable     = (*paletteItem)(nil)
	_ core.DragImageProvider = (*paletteItem)(nil)
)

// LongPressed picks the entry up for a touch drag (bellui#1296). After a
// hold-fired long-press the touch handler gives the drag that follows to the
// Draggable under the finger without asking ClaimsDrag, so the entry is
// dragged out, while a plain swipe scrolls the palette.
//
// It adds no node: a drag may follow, and that drag drops one. A mouse held
// still fires it too on the desktop, where the driver then withholds the
// release's Tapped, so MouseUp answers a slow click with the tap instead. On
// touch a long-press lifted without a drag adds nothing, as a slow touch on an
// entry did before.
func (item *paletteItem) LongPressed(*event.PointEvent) {
	item.held = true
}

// MouseDown starts a mouse press afresh.
func (item *paletteItem) MouseDown(*desktop.MouseEvent) {
	item.held = false
}

// MouseUp gives a slow click the tap the driver withheld for its hold-fired
// long-press: a primary press held still and released without a drag adds the
// component, as a quick click does. The release of a drag reaches MouseUp
// before DragEnd, while dragging is still set, and adds nothing here.
func (item *paletteItem) MouseUp(ev *desktop.MouseEvent) {
	held := item.held
	item.held = false
	if held && !item.dragging && ev.Button == desktop.MouseButtonPrimary {
		item.Tapped(&ev.PointEvent)
	}
}

// Cursor shows an open hand over palette entries to hint they can be dragged
// onto the canvas.
func (item *paletteItem) Cursor() desktop.Cursor {
	return desktop.GrabCursor
}

// DragImage returns the ghost card painted under the pointer while dragging
// a component out of the palette — without it there is no visible sign that
// the drag is in progress until the drop. The driver also switches to the
// grabbing cursor for DragImageProvider drags.
func (item *paletteItem) DragImage() core.CanvasObject {
	th := item.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()
	bg := bellui.With(canvas.NewRectangle(withAlpha(th.Color(theme.ColorNameButton, v), 220)), func(r *canvas.Rectangle) {
		r.SetStrokeColor(th.Color(theme.ColorNamePrimary, v))
		r.SetStrokeWidth(1.5)
		r.SetCornerRadius(8)
	})
	label := widget.NewLabel(item.component.Name)
	return container.NewStack(bg, container.NewPadded(label))
}

// Tapped adds this component at the viewport center, or the nearest free spot
// around it (fallback when not dragged).
func (item *paletteItem) Tapped(_ *event.PointEvent) {
	dc := item.palette.dagCanvas
	if dc == nil || !dc.capabilities.AddNodes {
		return
	}
	size := dc.Size()
	centerScreen := geo.NewPos(size.Width/2, size.Height/2)
	graphPos := dc.screenToGraph(centerScreen)
	dc.addComponentNodeNear(item.component, [2]float32{graphPos.X, graphPos.Y})
}

// Dragged tracks the cursor position during a drag from the palette.
func (item *paletteItem) Dragged(ev *event.DragEvent) {
	item.dragging = true
	item.lastAbsPos = ev.AbsolutePosition
}

// DragEnd creates a node at the drop position if released over the DAG canvas.
func (item *paletteItem) DragEnd() {
	item.held = false
	if !item.dragging {
		return
	}
	item.dragging = false

	dc := item.palette.dagCanvas
	if dc == nil || !dc.capabilities.AddNodes {
		return
	}

	// Check if the drop position is within the DAGCanvas bounds
	canvasSize := dc.Size()

	// The drop point in the DAGCanvas's own coordinates, through any transform
	// on it or above it (#1010).
	rel := bellui.PositionForAbsolutePoint(dc, item.lastAbsPos)
	if rel.X < 0 || rel.Y < 0 || rel.X > canvasSize.Width || rel.Y > canvasSize.Height {
		return // dropped outside canvas
	}

	graphPos := dc.screenToGraph(rel)
	dc.AddComponentNode(item.component, [2]float32{graphPos.X, graphPos.Y})
}

func (item *paletteItem) CreateRenderer() core.WidgetRenderer {
	bg := bellui.With(canvas.NewRectangle(nil), func(r *canvas.Rectangle) {
		r.SetCornerRadius(4)
	})
	name := canvas.NewText(item.component.Name, nil)
	name.SetTextSize(13)

	// Stream type summary line
	summary := streamSummary(item.component)
	desc := canvas.NewText(summary, nil)
	desc.SetTextSize(11)

	r := &paletteItemRenderer{
		item: item,
		bg:   bg,
		name: name,
		desc: desc,
	}
	r.applyTheme()
	return r
}

type paletteItemRenderer struct {
	item *paletteItem
	bg   *canvas.Rectangle
	name *canvas.Text
	desc *canvas.Text
}

const (
	paletteItemPad = 6 // inner padding of a palette entry
	paletteItemGap = 2 // space between the name and the port summary
)

// Layout stacks the name and the port summary at their measured heights. They
// were fixed 16 and 14 px boxes, but the summary's arrow comes from a fallback
// font whose line is far taller than 14 px at 11 pt, so it was clipped.
func (r *paletteItemRenderer) Layout(size geo.Size) {
	r.bg.Resize(size)
	r.bg.Move(geo.NewPos(0, 0))
	pad := float32(paletteItemPad)
	nameH, descH := r.name.MinSize().Height, r.desc.MinSize().Height
	r.name.Move(geo.NewPos(pad, pad))
	r.name.Resize(geo.NewSize(size.Width-pad*2, nameH))
	r.desc.Move(geo.NewPos(pad, pad+nameH+paletteItemGap))
	r.desc.Resize(geo.NewSize(size.Width-pad*2, descH))
}

func (r *paletteItemRenderer) MinSize() geo.Size {
	h := 2*paletteItemPad + r.name.MinSize().Height + paletteItemGap + r.desc.MinSize().Height
	w := max32(160, 2*paletteItemPad+max32(r.name.MinSize().Width, r.desc.MinSize().Width))
	return geo.NewSize(w, h)
}

func (r *paletteItemRenderer) Refresh() {
	r.name.SetText(r.item.component.Name)
	r.applyTheme()
	r.name.Refresh()
	r.desc.Refresh()
	r.bg.Refresh()
}

func (r *paletteItemRenderer) Objects() []core.CanvasObject {
	return []core.CanvasObject{r.bg, r.name, r.desc}
}

func (r *paletteItemRenderer) Destroy() {}

func (r *paletteItemRenderer) applyTheme() {
	th := r.item.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()
	r.bg.SetFillColor(th.Color(theme.ColorNameButton, v))
	r.name.SetColor(th.Color(theme.ColorNameForeground, v))
	r.desc.SetColor(th.Color(theme.ColorNamePlaceHolder, v))
}

// streamSummary returns a short string describing a component's port types.
func streamSummary(c *dag.Component) string {
	var in, out string
	if len(c.Inputs) > 0 {
		in = c.Inputs[0].Stream.Name
		if len(c.Inputs) > 1 {
			in += "..."
		}
	}
	if len(c.Outputs) > 0 {
		out = c.Outputs[0].Stream.Name
		if len(c.Outputs) > 1 {
			out += "..."
		}
	}
	switch {
	case in != "" && out != "":
		return in + " → " + out
	case out != "":
		return "→ " + out
	case in != "":
		return in + " →"
	default:
		return ""
	}
}
