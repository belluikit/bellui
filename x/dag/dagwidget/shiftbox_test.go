package dagwidget

import (
	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/widget"
)

// shiftBox is a widget with a transform, holding one object where it is put:
// the (#1010) stand-in for a swiped card or any other transformed parent.
type shiftBox struct {
	widget.BaseWidget
	m   geo.Matrix
	obj core.CanvasObject
}

func newShiftBox(m geo.Matrix, obj core.CanvasObject) *shiftBox {
	b := &shiftBox{m: m, obj: obj}
	b.ExtendBaseWidget(b)
	return b
}

func (b *shiftBox) Transform() geo.Matrix     { return b.m }
func (b *shiftBox) SetTransform(m geo.Matrix) { b.m = m }

func (b *shiftBox) CreateRenderer() core.WidgetRenderer {
	return widget.NewSimpleRenderer(&bellui.Container{Objects: []core.CanvasObject{b.obj}})
}
