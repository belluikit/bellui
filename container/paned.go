package container

import (
	"slices"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/event"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/driver"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"
	intWidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

// Declare conformity with CanvasObject interface
var _ core.CanvasObject = (*Paned)(nil)

// Paned is a container that arranges multiple children with draggable dividers
// between them. Unlike Split (which handles exactly 2 children), Paned supports
// an arbitrary number of panels arranged horizontally or vertically.
//
// Each panel is assigned a weight that determines its proportion of the available
// space. Weights are normalized automatically.
//
// Since: 1.0
type Paned struct {
	widget.BaseWidget
	horizontal bool
	panels     []core.CanvasObject
	weights    []float64 // one per panel, relative to each other
}

// NewHPaned creates a horizontally arranged paned container.
// Panels are laid out in reading order, left to right or, under a
// right-to-left layout, right to left, with vertical dividers between them.
//
// Since: 1.0
func NewHPaned(panels ...core.CanvasObject) *Paned {
	p := &Paned{
		horizontal: true,
		panels:     nonNil(panels),
	}
	p.initWeights()
	p.BaseWidget.ExtendBaseWidget(p)
	return p
}

// NewVPaned creates a vertically arranged paned container.
// Panels are laid out top to bottom with horizontal dividers between them.
//
// Since: 1.0
func NewVPaned(panels ...core.CanvasObject) *Paned {
	p := &Paned{
		horizontal: false,
		panels:     nonNil(panels),
	}
	p.initWeights()
	p.BaseWidget.ExtendBaseWidget(p)
	return p
}

// nonNil returns a copy of list without what is nil. SetPanels(nil) hands over one nil
// panel, and is meant as none (#2164).
func nonNil[T comparable](list []T) []T {
	var none T
	return slices.DeleteFunc(slices.Clone(list), func(o T) bool { return o == none })
}

// Horizontal reports whether the panels are side by side, and not one above the
// other.
//
// Since: 2.0
func (p *Paned) Horizontal() bool {
	own.Check()
	return p.horizontal
}

// SetHorizontal puts the panels side by side, or one above the other.
//
// Since: 2.0
func (p *Paned) SetHorizontal(horizontal bool) {
	own.Check()
	if p.horizontal == horizontal {
		return
	}
	p.horizontal = horizontal
	intWidget.StateChanged(p, tree.Layout)
}

// Panels returns the panels, in order. It is a copy: changing it does not
// change p.
//
// Since: 2.0
func (p *Paned) Panels() []core.CanvasObject {
	own.Check()
	return slices.Clone(p.panels)
}

// SetPanels replaces the panels. One that p has already keeps its weight, and a
// new one gets weight 1.0, as from [Paned.AddPanel].
//
// Since: 2.0
func (p *Paned) SetPanels(panels ...core.CanvasObject) {
	own.Check()
	panels = nonNil(panels)
	if slices.Equal(p.panels, panels) {
		return
	}
	weights := make([]float64, len(panels))
	for i, panel := range panels {
		weights[i] = 1.0
		if at := slices.Index(p.panels, panel); at >= 0 {
			weights[i] = p.weights[at]
		}
	}
	p.panels, p.weights = panels, weights
	intWidget.StateChanged(p, tree.Layout)
}

// Weights returns the weight of each panel. It is a copy: changing it does not
// change p. A drag of a divider changes them.
//
// Since: 2.0
func (p *Paned) Weights() []float64 {
	own.Check()
	return slices.Clone(p.weights)
}

// SetWeights sets the weight of each panel, in order. A panel without one keeps
// the weight it has, one too many is ignored, and a negative one counts as 0.
//
// Since: 2.0
func (p *Paned) SetWeights(weights ...float64) {
	own.Check()
	changed := false
	for i, weight := range weights[:min(len(weights), len(p.weights))] {
		weight = max(weight, 0)
		changed = changed || p.weights[i] != weight
		p.weights[i] = weight
	}
	if changed {
		intWidget.StateChanged(p, tree.Layout)
	}
}

// SetWeight sets the weight for the panel at the given index.
func (p *Paned) SetWeight(index int, weight float64) {
	own.Check()
	if index < 0 || index >= len(p.weights) {
		return
	}
	if weight < 0 {
		weight = 0
	}
	if p.weights[index] == weight {
		return
	}
	p.weights[index] = weight
	intWidget.StateChanged(p, tree.Layout)
}

// AddPanel appends a new panel with default weight 1.0.
func (p *Paned) AddPanel(panel core.CanvasObject) {
	own.Check()
	p.panels = append(p.panels, panel)
	p.weights = append(p.weights, 1.0)
	intWidget.StateChanged(p, tree.Layout)
}

// RemovePanel removes the panel at the given index.
func (p *Paned) RemovePanel(index int) {
	own.Check()
	if index < 0 || index >= len(p.panels) {
		return
	}
	p.panels = append(p.panels[:index], p.panels[index+1:]...)
	p.weights = append(p.weights[:index], p.weights[index+1:]...)
	intWidget.StateChanged(p, tree.Layout)
}

// CreateRenderer creates the renderer for the paned container.
func (p *Paned) CreateRenderer() core.WidgetRenderer {
	p.BaseWidget.ExtendBaseWidget(p)
	p.initWeights()

	dividers := make([]*paneDivider, 0, max(len(p.panels)-1, 0))
	for i := 0; i < len(p.panels)-1; i++ {
		dividers = append(dividers, newPaneDivider(p, i))
	}

	return &panedRenderer{
		paned:    p,
		dividers: dividers,
	}
}

func (p *Paned) initWeights() {
	if len(p.weights) >= len(p.panels) {
		return
	}
	p.weights = make([]float64, len(p.panels))
	for i := range p.weights {
		p.weights[i] = 1.0
	}
}

// weighAsShown gives each panel the weight of the room it has, which is more than
// its own when that is less than the panel needs. A drag starts from there.
func (p *Paned) weighAsShown() {
	total, lengths, sum := p.totalWeight(), make([]float64, len(p.panels)), 0.0
	for i, panel := range p.panels {
		lengths[i] = float64(panel.Size().Height)
		if p.horizontal {
			lengths[i] = float64(panel.Size().Width)
		}
		sum += lengths[i]
	}
	if sum <= 0 {
		return // not laid out yet
	}
	for i, length := range lengths {
		p.weights[i] = length / sum * total
	}
}

func (p *Paned) totalWeight() float64 {
	total := 0.0
	for _, w := range p.weights {
		total += w
	}
	if total <= 0 {
		return 1.0
	}
	return total
}

// --- panedRenderer ---

type panedRenderer struct {
	paned    *Paned
	dividers []*paneDivider
}

// Destroy has nothing to release: the panel content and the divider widgets are
// CanvasObjects torn down by the framework's destroy walk. Drag state is plain
// memory and no timer, goroutine or animation is owned here.
func (r *panedRenderer) Destroy() {}

func (r *panedRenderer) Layout(size geo.Size) {
	p := r.paned
	n := len(p.panels)
	if n == 0 {
		return
	}

	r.syncDividers()

	divCount := len(r.dividers)
	divThick := paneDividerThickness(r.paned)
	totalDivider := divThick * float32(divCount)

	var available float32
	if p.horizontal {
		available = size.Width - totalDivider
	} else {
		available = size.Height - totalDivider
	}
	if available < 0 {
		available = 0
	}

	// Compute sizes for each panel, respecting min sizes
	panelLengths := r.computePanelLengths(available, size.Width)

	offset := float32(0)
	for i, panel := range p.panels {
		length := panelLengths[i]
		if p.horizontal {
			panel.Move(geo.NewPos(offset, 0))
			panel.Resize(geo.NewSize(length, size.Height))
		} else {
			panel.Move(geo.NewPos(0, offset))
			panel.Resize(geo.NewSize(size.Width, length))
		}
		offset += length

		if i < divCount {
			div := r.dividers[i]
			if p.horizontal {
				div.Move(geo.NewPos(offset, 0))
				div.Resize(geo.NewSize(divThick, size.Height))
			} else {
				div.Move(geo.NewPos(0, offset))
				div.Resize(geo.NewSize(size.Width, divThick))
			}
			offset += divThick
		}
	}

	// Right-to-left, horizontal panels run from the right (#779).
	if p.horizontal && lang.IsRTLDirection() {
		objs := make([]core.CanvasObject, 0, n+divCount)
		objs = append(objs, p.panels...)
		for _, d := range r.dividers {
			objs = append(objs, d)
		}
		layout.MirrorChildren(objs, size.Width)
	}
}

// computePanelLengths shares available among the panels by weight. A panel that
// needs more than its share gets what it needs, and the others share the rest.
func (r *panedRenderer) computePanelLengths(available, width float32) []float32 {
	p := r.paned
	lengths, needs := make([]float32, len(p.panels)), make([]float32, len(p.panels))
	for i, panel := range p.panels {
		if p.horizontal {
			needs[i] = panel.MinSize().Width
		} else {
			needs[i] = panel.HeightForWidth(width)
		}
	}

	rest, weight := available, p.totalWeight()
	fixed := make([]bool, len(p.panels))
	for again := true; again; {
		again = false
		share, shared := rest, weight
		for i, need := range needs {
			if fixed[i] {
				continue
			}
			lengths[i] = 0
			if shared > 0 {
				lengths[i] = float32(p.weights[i]/shared) * share
			}
			if lengths[i] < need {
				lengths[i], fixed[i], again = need, true, true
				rest = geo.Max(rest-need, 0)
				weight -= p.weights[i]
			}
		}
	}
	return lengths
}

func (r *panedRenderer) HeightForWidth(width float32) float32 {
	p := r.paned
	if len(p.panels) == 0 {
		return 0
	}
	dividers := paneDividerThickness(p) * float32(len(p.panels)-1)
	height := float32(0)
	if !p.horizontal {
		for _, panel := range p.panels {
			height += panel.HeightForWidth(width)
		}
		return height + dividers
	}
	for i, length := range r.computePanelLengths(geo.Max(width-dividers, 0), width) {
		height = geo.Max(height, p.panels[i].HeightForWidth(length))
	}
	return height
}

func (r *panedRenderer) MinSize() geo.Size {
	p := r.paned
	s := geo.NewSize(0, 0)
	divThick := paneDividerThickness(p)

	for i, panel := range p.panels {
		min := panel.MinSize()
		if p.horizontal {
			s.Width += min.Width
			s.Height = geo.Max(s.Height, min.Height)
		} else {
			s.Width = geo.Max(s.Width, min.Width)
			s.Height += min.Height
		}
		if i < len(p.panels)-1 {
			if p.horizontal {
				s.Width += divThick
			} else {
				s.Height += divThick
			}
		}
	}
	return s
}

func (r *panedRenderer) Objects() []core.CanvasObject {
	objects := make([]core.CanvasObject, 0, len(r.paned.panels)+len(r.dividers))
	for i, panel := range r.paned.panels {
		objects = append(objects, panel)
		if i < len(r.dividers) {
			objects = append(objects, r.dividers[i])
		}
	}
	return objects
}

func (r *panedRenderer) Refresh() {
	r.syncDividers()
	r.Layout(r.paned.Size())
	for _, panel := range r.paned.panels {
		panel.Refresh()
	}
	for _, d := range r.dividers {
		d.Refresh()
	}
}

func (r *panedRenderer) syncDividers() {
	needed := len(r.paned.panels) - 1
	if needed < 0 {
		needed = 0
	}
	for len(r.dividers) < needed {
		r.dividers = append(r.dividers, newPaneDivider(r.paned, len(r.dividers)))
	}
	// Hide removed dividers so they don't linger on the canvas.
	for i := needed; i < len(r.dividers); i++ {
		r.dividers[i].Hide()
	}
	r.dividers = r.dividers[:needed]
	for i := range r.dividers {
		r.dividers[i].index = i
		r.dividers[i].Show()
	}
}

// --- paneDivider: draggable divider between panes ---

var (
	_ core.CanvasObject  = (*paneDivider)(nil)
	_ event.Draggable    = (*paneDivider)(nil)
	_ desktop.Cursorable = (*paneDivider)(nil)
	_ event.Hoverable    = (*paneDivider)(nil)
)

type paneDivider struct {
	widget.BaseWidget
	paned          *Paned
	index          int // divider between Panels[index] and Panels[index+1]
	hovered        bool
	startDragOff   *geo.Position
	currentDragPos geo.Position
}

func newPaneDivider(p *Paned, index int) *paneDivider {
	d := &paneDivider{paned: p, index: index}
	d.ExtendBaseWidget(d)
	return d
}

func (d *paneDivider) CreateRenderer() core.WidgetRenderer {
	d.ExtendBaseWidget(d)
	th := d.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	bg := canvas.NewRectangle(th.Color(theme.ColorNameShadow, v))
	fg := canvas.NewRectangle(th.Color(theme.ColorNameForeground, v))
	return &paneDividerRenderer{
		divider:    d,
		background: bg,
		foreground: fg,
		objects:    []core.CanvasObject{bg, fg},
	}
}

func (d *paneDivider) Cursor() desktop.Cursor {
	if d.paned.horizontal {
		return desktop.HResizeCursor
	}
	return desktop.VResizeCursor
}

func (d *paneDivider) Dragged(e *event.DragEvent) {
	if d.startDragOff == nil {
		d.currentDragPos = d.Position().Add(e.Position)
		start := e.Position.Subtract(e.Dragged)
		d.startDragOff = &start
		d.paned.weighAsShown()
	} else {
		d.currentDragPos = d.currentDragPos.Add(e.Dragged)
	}

	p := d.paned
	totalWeight := p.totalWeight()
	divThick := paneDividerThickness(p)
	totalDivider := divThick * float32(len(p.panels)-1)

	var totalLen, drag float32
	if p.horizontal {
		totalLen = p.Size().Width - totalDivider
		drag = e.Dragged.DX
		if driver.IsRTLAt(p) {
			// Right-to-left, Panels[index] is right of the divider, so a
			// drag to the right takes from it (#779).
			drag = -drag
		}
	} else {
		totalLen = p.Size().Height - totalDivider
		drag = e.Dragged.DY
	}
	if totalLen <= 0 {
		return
	}

	// Convert drag pixels to weight delta
	weightDelta := float64(drag/totalLen) * totalWeight

	left := d.index
	right := d.index + 1
	if right >= len(p.weights) {
		return
	}

	// Apply delta, clamping by min sizes
	newLeft := p.weights[left] + weightDelta
	newRight := p.weights[right] - weightDelta

	// Enforce minimum weight based on min sizes
	var minLeftLen, minRightLen float32
	if p.horizontal {
		minLeftLen = p.panels[left].MinSize().Width
		minRightLen = p.panels[right].MinSize().Width
	} else {
		minLeftLen = p.panels[left].MinSize().Height
		minRightLen = p.panels[right].MinSize().Height
	}
	minLeftWeight := float64(minLeftLen/totalLen) * totalWeight
	minRightWeight := float64(minRightLen/totalLen) * totalWeight

	if newLeft < minLeftWeight {
		newLeft = minLeftWeight
		newRight = p.weights[left] + p.weights[right] - newLeft
	}
	if newRight < minRightWeight {
		newRight = minRightWeight
		newLeft = p.weights[left] + p.weights[right] - newRight
	}

	p.weights[left] = newLeft
	p.weights[right] = newRight
	p.Refresh()
}

func (d *paneDivider) DragEnd() {
	d.startDragOff = nil
}

func (d *paneDivider) HoverIn(_ *event.HoverEvent) {
	d.hovered = true
	d.Refresh()
}

func (d *paneDivider) HoverMoved(_ *event.HoverEvent) {}

func (d *paneDivider) HoverOut() {
	d.hovered = false
	d.Refresh()
}

// --- paneDividerRenderer ---

type paneDividerRenderer struct {
	divider    *paneDivider
	background *canvas.Rectangle
	foreground *canvas.Rectangle
	objects    []core.CanvasObject
}

// Destroy has nothing to release: the renderer holds only canvas.Rectangle
// handles, torn down by the framework's destroy walk.
func (r *paneDividerRenderer) Destroy() {}

func (r *paneDividerRenderer) Layout(size geo.Size) {
	r.background.Resize(size)
	thick := paneDividerHandleThickness(r.divider.paned)
	length := paneDividerHandleLength(r.divider.paned)

	var x, y, w, h float32
	if r.divider.paned.horizontal {
		x = (size.Width - thick) / 2
		y = (size.Height - length) / 2
		w = thick
		h = length
	} else {
		x = (size.Width - length) / 2
		y = (size.Height - thick) / 2
		w = length
		h = thick
	}
	r.foreground.Move(geo.NewPos(x, y))
	r.foreground.Resize(geo.NewSize(w, h))
}

func (r *paneDividerRenderer) MinSize() geo.Size {
	thick := paneDividerThickness(r.divider.paned)
	length := paneDividerLength(r.divider.paned)
	if r.divider.paned.horizontal {
		return geo.NewSize(thick, length)
	}
	return geo.NewSize(length, thick)
}

func (r *paneDividerRenderer) Objects() []core.CanvasObject {
	return r.objects
}

func (r *paneDividerRenderer) Refresh() {
	th := r.divider.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	if r.divider.hovered {
		r.background.SetFillColor(th.Color(theme.ColorNameHover, v))
	} else {
		r.background.SetFillColor(th.Color(theme.ColorNameShadow, v))
	}
	r.background.Refresh()
	r.foreground.SetFillColor(th.Color(theme.ColorNameForeground, v))
	r.foreground.Refresh()
	r.Layout(r.divider.Size())
}

// Theme-based sizing helpers — mirror the Split divider sizing convention.

func paneDividerThickness(p *Paned) float32 {
	return p.Theme().Size(theme.SizeNamePadding) * 2
}

func paneDividerLength(p *Paned) float32 {
	return p.Theme().Size(theme.SizeNamePadding) * 6
}

func paneDividerHandleThickness(p *Paned) float32 {
	return p.Theme().Size(theme.SizeNamePadding) / 2
}

func paneDividerHandleLength(p *Paned) float32 {
	return p.Theme().Size(theme.SizeNamePadding) * 4
}
