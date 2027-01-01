package memcanvas_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/tree"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

// ownObject has none of Bellui's bases, so nothing tells of a change of its size.
type ownObject struct {
	pos       geo.Position
	size, min geo.Size
}

func (o *ownObject) MinSize() geo.Size              { return o.min }
func (o *ownObject) HeightForWidth(float32) float32 { return o.min.Height }
func (o *ownObject) Move(p geo.Position)            { o.pos = p }
func (o *ownObject) Position() geo.Position         { return o.pos }
func (o *ownObject) Resize(s geo.Size)              { o.size = s }
func (o *ownObject) Size() geo.Size                 { return o.size }
func (*ownObject) Hide()                            {}
func (*ownObject) Show()                            {}
func (*ownObject) Visible() bool                    { return true }
func (*ownObject) Refresh()                         {}

// An object of the app's own kind is given its room too.
func TestEnsureMinSize_ObjectOfItsOwnKind(t *testing.T) {
	test.NewTempApp(t)
	o := &ownObject{min: geo.NewSize(10, 10)}
	below := widget.NewLabel("b")
	box := container.NewVBox(o, below)
	w := test.NewTempWindow(t, container.NewVScroll(container.NewVBox(box)))
	w.Resize(geo.NewSize(100, 100))
	test.Frame(w.Canvas())
	height := box.HeightForWidth(80)
	o.min.Height = 200
	test.Frame(w.Canvas())
	assert.Equal(t, float32(200), o.size.Height)
	assert.Greater(t, below.Position().Y, float32(200))
	assert.Equal(t, height+190, box.HeightForWidth(80), "a height that was kept is used")
}

// turning shows one of two objects, by how wide it is.
type turning struct {
	widget.BaseWidget
	narrow, wide core.CanvasObject
}

func (w *turning) CreateRenderer() core.WidgetRenderer {
	return &turningRenderer{w: w, shown: w.narrow}
}

type turningRenderer struct {
	w     *turning
	shown core.CanvasObject
}

func (r *turningRenderer) Destroy()                     {}
func (r *turningRenderer) MinSize() geo.Size            { return r.w.narrow.MinSize() }
func (r *turningRenderer) Objects() []core.CanvasObject { return []core.CanvasObject{r.shown} }
func (r *turningRenderer) Refresh()                     {}
func (r *turningRenderer) Layout(s geo.Size) {
	if r.w.narrow.MinSize().Width > 50 {
		r.shown = r.w.wide
	}
	r.shown.Resize(s)
}

// What a widget shows from its layout on is on the canvas.
func TestEnsureMinSize_LayoutThatChangesTheChildren(t *testing.T) {
	test.NewTempApp(t)
	narrow, wide := canvas.NewRectangle(nil), canvas.NewRectangle(nil)
	narrow.SetMinSize(geo.NewSize(10, 10))
	o := &turning{narrow: narrow, wide: wide}
	o.ExtendBaseWidget(o)
	w := test.NewTempWindow(t, container.NewStack(o))
	w.Resize(geo.NewSize(200, 200))
	test.Frame(w.Canvas())
	require.Nil(t, tree.Canvas(wide))
	narrow.SetMinSize(geo.NewSize(60, 10))
	test.Frame(w.Canvas())
	assert.NotNil(t, tree.Canvas(wide))
	assert.Nil(t, tree.Canvas(narrow))
}

// A window that is right to left is laid out so.
func TestEnsureMinSize_DirectionOfTheWindow(t *testing.T) {
	test.NewTempApp(t)
	first, second := widget.NewLabel("a"), widget.NewLabel("b")
	w := test.NewTempWindow(t, container.NewHBox(first, second))
	w.Resize(geo.NewSize(300, 100))
	w.Canvas().(interface{ SetDirection(bellui.Direction) }).SetDirection(bellui.DirectionRTL)
	test.Frame(w.Canvas())
	first.SetText("wider")
	test.Frame(w.Canvas())
	assert.Greater(t, first.Position().X, second.Position().X)
	assert.Equal(t, 300-2*theme.Padding(), first.Position().X+first.Size().Width)
}
