package chart

import "github.com/belluikit/bellui/x/charts/v2/interact"

// Events returns the chart's event bus, which tells every event the chart has.
// SetOnClick, SetOnZoomChange and SetOnBrushSelect are for the most used ones,
// without a type switch. The bus is told first, then the handler, then the
// listeners in the order they were added.
func (c *Chart) Events() *interact.EventBus { return c.events }

// OnClick returns the handler of SetOnClick.
func (c *Chart) OnClick() func(interact.HitResult) { return c.clicked.handler }

// SetOnClick sets the handler that is called when the user clicks a data point.
func (c *Chart) SetOnClick(f func(interact.HitResult)) { c.clicked.set(f, f != nil) }

// AddClickListener adds a function that is called after the handler of
// SetOnClick, and returns what removes it.
func (c *Chart) AddClickListener(f func(interact.HitResult)) (remove func()) {
	return c.clicked.add(f)
}

// OnZoomChange returns the handler of SetOnZoomChange.
func (c *Chart) OnZoomChange() func(interact.DataWindow) { return c.zoomChanged.handler }

// SetOnZoomChange sets the handler that is called when the user zooms or pans to
// other data. It is not called for SetZoomWindow.
func (c *Chart) SetOnZoomChange(f func(interact.DataWindow)) { c.zoomChanged.set(f, f != nil) }

// AddZoomChangeListener adds a function that is called after the handler of
// SetOnZoomChange, and returns what removes it.
func (c *Chart) AddZoomChangeListener(f func(interact.DataWindow)) (remove func()) {
	return c.zoomChanged.add(f)
}

// OnBrushSelect returns the handler of SetOnBrushSelect.
func (c *Chart) OnBrushSelect() func(interact.BrushSelectEvent) { return c.brushSelected.handler }

// SetOnBrushSelect sets the handler that is called when the user has selected an area.
func (c *Chart) SetOnBrushSelect(f func(interact.BrushSelectEvent)) { c.brushSelected.set(f, f != nil) }

// AddBrushSelectListener adds a function that is called after the handler of
// SetOnBrushSelect, and returns what removes it.
func (c *Chart) AddBrushSelectListener(f func(interact.BrushSelectEvent)) (remove func()) {
	return c.brushSelected.add(f)
}
