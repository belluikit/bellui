package widget

import (
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
)

// SimpleWidget creates a widget from canvas objects and a layout function,
// avoiding the need to implement CreateRenderer and a separate renderer type.
//
// Usage:
//
//	bg := canvas.NewRectangle(color.NRGBA{R: 255, A: 255})
//	label := canvas.NewText("Hello", color.White)
//
//	w := widget.NewSimpleWidget(
//	    func() []core.CanvasObject { return []core.CanvasObject{bg, label} },
//	    func(size geo.Size) {
//	        bg.Resize(size)
//	        label.Move(geo.NewPos(8, 4))
//	    },
//	)
//
// For even simpler cases where you just want to stack objects:
//
//	w := widget.NewSimpleWidget(
//	    func() []core.CanvasObject { return []core.CanvasObject{bg, label} },
//	    nil, // nil layout = all objects fill the widget size
//	)
type SimpleWidget struct {
	BaseWidget

	objects   func() []core.CanvasObject
	layout    func(geo.Size)
	minSize   func() geo.Size
	height    func(width float32) float32
	onRefresh func()
}

// NewSimpleWidget creates a widget from an objects function and an optional layout function.
// The objects function returns the canvas objects to render.
// The layout function positions them when the widget is resized (nil = fill).
func NewSimpleWidget(objects func() []core.CanvasObject, layout func(geo.Size)) *SimpleWidget {
	w := &SimpleWidget{
		objects: objects,
		layout:  layout,
	}
	w.ExtendBaseWidget(w)
	return w
}

// SetMinSizeFunc sets a custom minimum size calculator.
func (w *SimpleWidget) SetMinSizeFunc(fn func() geo.Size) *SimpleWidget {
	w.minSize = fn
	w.node.Changed()
	return w
}

// SetHeightForWidthFunc sets the height the widget needs at a width, for one
// that wraps text or lays out objects that may: see [core.WidthRenderer].
// Without it, that is the height of its minimum size, or with neither a layout
// function nor a minimum size one, the tallest object's at the width.
//
// Since: 2.0
func (w *SimpleWidget) SetHeightForWidthFunc(fn func(width float32) float32) *SimpleWidget {
	w.height = fn
	w.node.Changed()
	return w
}

// SetRefreshFunc sets a function called when the widget is refreshed.
// Use this to update canvas object properties (colors, text, etc.) based on state.
func (w *SimpleWidget) SetRefreshFunc(fn func()) *SimpleWidget {
	w.onRefresh = fn
	return w
}

// CreateRenderer returns the widget renderer.
func (w *SimpleWidget) CreateRenderer() core.WidgetRenderer {
	return &simpleRenderer{widget: w}
}

type simpleRenderer struct {
	widget *SimpleWidget
}

func (r *simpleRenderer) Destroy() {}

func (r *simpleRenderer) Layout(size geo.Size) {
	if r.widget.layout != nil {
		r.widget.layout(size)
		return
	}
	// Default: all objects fill the widget size.
	for _, obj := range r.widget.objects() {
		obj.Resize(size)
	}
}

func (r *simpleRenderer) MinSize() geo.Size {
	if r.widget.minSize != nil {
		return r.widget.minSize()
	}
	// Default: largest child's MinSize.
	var min geo.Size
	for _, obj := range r.widget.objects() {
		objMin := obj.MinSize()
		if objMin.Width > min.Width {
			min.Width = objMin.Width
		}
		if objMin.Height > min.Height {
			min.Height = objMin.Height
		}
	}
	return min
}

func (r *simpleRenderer) HeightForWidth(width float32) float32 {
	if r.widget.height != nil {
		return r.widget.height(width)
	}
	if r.widget.minSize != nil || r.widget.layout != nil {
		return r.MinSize().Height
	}
	height := float32(0)
	for _, obj := range r.widget.objects() {
		height = geo.Max(height, obj.HeightForWidth(width)) // each fills the widget
	}
	return height
}

func (r *simpleRenderer) WidthForHeight(height float32) float32 {
	if r.widget.layout != nil {
		return 0
	}
	return widestAt(r.widget.objects(), height)
}

func (r *simpleRenderer) Objects() []core.CanvasObject {
	return r.widget.objects()
}

func (r *simpleRenderer) Refresh() {
	if r.widget.onRefresh != nil {
		r.widget.onRefresh()
	}
}
