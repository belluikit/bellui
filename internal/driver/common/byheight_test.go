package common

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

// layoutCounter is a row that counts how often it is laid out.
type layoutCounter struct {
	row core.Layout
	n   int
}

func (l *layoutCounter) Layout(objs []core.CanvasObject, s geo.Size) {
	l.n++
	l.row.Layout(objs, s)
}

func (l *layoutCounter) MinSize(objs []core.CanvasObject) geo.Size { return l.row.MinSize(objs) }

func (l *layoutCounter) HeightForWidth(objs []core.CanvasObject, w float32) float32 {
	return l.row.HeightForWidth(objs, w)
}

func (l *layoutCounter) WidthForHeight(objs []core.CanvasObject, h float32) float32 {
	return l.row.(core.WidthForHeightLayout).WidthForHeight(objs, h)
}

// A picture that is replaced by one of another shape gets another width in the
// next frame, with its own Refresh and no other: its MinSize is what it was, so
// nothing else tells the rows it is in (#2161). A frame in which nothing changed
// lays out nothing.
func TestAnotherWidthForTheHeightIsLaidOut(t *testing.T) {
	test.NewTempApp(t)
	img := canvas.NewImageFromImage(image.NewRGBA(image.Rect(0, 0, 80, 40)))
	img.SetFillMode(canvas.ImageFillContain)
	below := widget.NewLabel("x")
	inner := &layoutCounter{row: layout.NewHBoxLayout()}
	outer := &layoutCounter{row: layout.NewHBoxLayout()}
	row := bellui.NewContainer(outer, container.NewStack(bellui.NewContainer(inner, img)), below)
	c := walkedCanvas(container.NewWithoutLayout(row))
	row.Resize(geo.NewSize(600, 100))
	c.EnsureMinSize()
	require.Equal(t, geo.NewSize(200, 100), img.Size())
	at := below.Position().X

	was := inner.n + outer.n
	c.EnsureMinSize()
	require.Equal(t, was, inner.n+outer.n, "nothing changed")

	img.SetImage(image.NewRGBA(image.Rect(0, 0, 40, 40)))
	img.Refresh()
	c.MarkMinSizeDirty(img)
	c.EnsureMinSize()
	assert.Equal(t, geo.NewSize(100, 100), img.Size())
	assert.Equal(t, at-100, below.Position().X, "what is beside it moves along")

	was = inner.n + outer.n
	c.EnsureMinSize()
	assert.Equal(t, was, inner.n+outer.n, "it is settled in one frame")
	img.Refresh()
	c.MarkMinSizeDirty(img)
	c.EnsureMinSize()
	assert.Equal(t, was, inner.n+outer.n, "the same picture, drawn again")

	// Replaced in the frame in which the row gets another height too, after the
	// row was laid out at it.
	row.Resize(geo.NewSize(600, 150))
	require.Equal(t, geo.NewSize(150, 150), img.Size())
	img.SetImage(image.NewRGBA(image.Rect(0, 0, 80, 40)))
	img.Refresh()
	c.MarkMinSizeDirty(img)
	c.EnsureMinSize()
	assert.Equal(t, geo.NewSize(300, 150), img.Size())
}
