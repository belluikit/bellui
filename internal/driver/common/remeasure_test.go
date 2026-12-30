package common

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

// minSet is a widget with a smallest size of its own, as a chart is.
type minSet struct {
	widget.BaseWidget
	height float32
	drawn  int
}

type minSetRenderer struct {
	core.WidgetRenderer
	of *minSet
}

func (r minSetRenderer) Refresh() { r.of.drawn++ }

func (m *minSet) CreateRenderer() core.WidgetRenderer {
	return minSetRenderer{widget.NewSimpleRenderer(canvas.NewRectangle(nil)), m}
}

func (m *minSet) MinSize() geo.Size { return geo.NewSize(10, m.height) }

func (m *minSet) HeightForWidth(float32) float32 { return m.height }

type frameCounter struct {
	markingCanvas
	asked int
}

func (f *frameCounter) SetDirty() { f.asked++ }

// A new smallest size reaches the layout around the widget in the next frame,
// and the widget is not redrawn for it (#2127).
func TestRemeasure_LaysOutWhatHoldsTheWidget(t *testing.T) {
	test.NewTempApp(t)
	m := &minSet{height: 50}
	m.ExtendBaseWidget(m)
	m.Remeasure() // on no canvas yet: nothing to do, and no harm
	below := widget.NewLabel("below")
	box := container.NewVBox(m, below)
	box.Resize(geo.NewSize(200, 800))
	c := &Canvas{}
	impl := &frameCounter{markingCanvas: markingCanvas{sizedCanvas: sizedCanvas{Canvas: test.NewCanvas()}, c: c}}
	impl.SetContent(box)
	c.Initialize(impl, func() {})
	c.SetContentTreeAndFocusMgr(box)
	for range 3 { // the first passes measure everything; then only changes
		c.EnsureMinSize()
	}
	require.EqualValues(t, 50, m.Size().Height)
	tall, y := box.HeightForWidth(200), below.Position().Y

	m.drawn, impl.asked = 0, 0
	m.height = 120
	m.Remeasure()
	assert.Positive(t, impl.asked, "it asks for a frame")
	assert.Equal(t, tall+70, box.HeightForWidth(200), "a question before it gets the new height")
	c.EnsureMinSize()
	assert.EqualValues(t, 120, m.Size().Height)
	assert.Equal(t, y+70, below.Position().Y, "what is below it moved down")
	assert.Zero(t, m.drawn, "nothing about its looks changed")
}
