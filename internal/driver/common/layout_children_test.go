package common

import (
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

// rowsWidget makes its rows anew each time it is laid out, as a widget does
// that draws only the rows in view.
type rowsWidget struct {
	widget.BaseWidget
	r *rowsRenderer
}

func (w *rowsWidget) CreateRenderer() core.WidgetRenderer {
	w.r = &rowsRenderer{}
	w.r.Layout(geo.Size{})
	return w.r
}

type rowsRenderer struct {
	quietRenderer
	row     *canvas.Text
	layouts int
}

func (r *rowsRenderer) Layout(geo.Size) {
	r.layouts++
	r.row = canvas.NewText("row", color.Black)
}

func (r *rowsRenderer) Objects() []core.CanvasObject { return []core.CanvasObject{r.row} }

// TestLayoutInAFrameMayMakeChildren pins that a frame that lays a widget out,
// because the size a child asks for changed, tells the tree of the children
// this layout made (#2255). It did not: a build that checks panicked, and any
// other had them in the tree a frame late.
func TestLayoutInAFrameMayMakeChildren(t *testing.T) {
	test.NewTempApp(t)
	w := &rowsWidget{}
	w.ExtendBaseWidget(w)
	c := walkedCanvas(container.NewWithoutLayout(w))
	w.Resize(geo.NewSize(100, 100))
	treeFrame(c)
	treeFrame(c)

	old, layouts := w.r.row, w.r.layouts
	old.SetText("a longer row")
	require.NotPanics(t, func() { treeFrame(c) })
	require.Greater(t, w.r.layouts, layouts, "the frame did not lay the widget out")
	require.NotSame(t, old, w.r.row)
	assert.Same(t, w, tree.Parent(w.r.row))
	assert.Equal(t, core.Canvas(c.impl), tree.Canvas(w.r.row))
	assert.NotPanics(t, func() { treeFrame(c) })
}
