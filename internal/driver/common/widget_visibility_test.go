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
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

// settledCanvas is a canvas over content whose min-size walk has settled, so
// the next pass walks only what changed.
func settledCanvas(t *testing.T, content core.CanvasObject) *Canvas {
	t.Helper()
	content.Resize(geo.NewSize(360, 200))
	c := &Canvas{}
	impl := &markingCanvas{sizedCanvas: sizedCanvas{Canvas: test.NewCanvas()}, c: c}
	impl.SetContent(content)
	c.Initialize(impl, func() {})
	c.SetContentTreeAndFocusMgr(content)
	for range 3 { // the first passes measure everything; then only changes
		c.EnsureMinSize()
	}
	require.Equal(t, 1, c.MinSizeVisits(), "the walk has not settled")
	return c
}

// TestWidgetShownLaterIsLaidOut is player#278: a widget hidden before any walk
// has no node, so its own refresh marks nothing. Shown later, it must still be
// laid out by the next pass, not by the full walk up to fullMinSizeEvery later.
// Until then it sits at size 0, and a button's centred label hangs off its
// left edge at a negative offset.
func TestWidgetShownLaterIsLaidOut(t *testing.T) {
	test.NewTempApp(t)
	newer, older := widget.NewButton("Newer", nil), widget.NewButton("Older", nil)
	newer.Hide()
	older.Hide()
	c := settledCanvas(t, container.NewVBox(container.NewHBox(newer, older), widget.NewLabel("list")))

	older.Show()
	c.EnsureMinSize()
	assert.Equal(t, older.MinSize(), older.Size(), "Older, shown, was not laid out")
	assert.Equal(t, geo.Position{}, older.Position(), "Older does not start the row")
}

// TestWidgetHiddenLaterGivesUpItsSpace is the other direction: a sibling of a
// widget hidden later moves into the space it left.
func TestWidgetHiddenLaterGivesUpItsSpace(t *testing.T) {
	test.NewTempApp(t)
	newer, older := widget.NewButton("Newer", nil), widget.NewButton("Older", nil)
	c := settledCanvas(t, container.NewVBox(container.NewHBox(newer, older), widget.NewLabel("list")))
	require.Greater(t, older.Position().X, float32(0))

	newer.Hide()
	c.EnsureMinSize()
	assert.Equal(t, geo.Position{}, older.Position(), "Older did not move into the space Newer left")
}

// TestOnlyWhatHoldsItIsMeasuredAgain pins that a size set, or an object shown
// or hidden, has its canvas measure what holds it, and not every object of
// every canvas as in v1 (#2162).
func TestOnlyWhatHoldsItIsMeasuredAgain(t *testing.T) {
	test.NewTempApp(t)
	dot := canvas.NewRectangle(color.White)
	dot.SetMinSize(geo.NewSize(10, 10))
	row := container.NewHBox(dot, widget.NewLabel("x"))
	list := container.NewVBox(row)
	for range 100 {
		list.Add(widget.NewLabel("other"))
	}
	c := settledCanvas(t, list)
	for name, change := range map[string]func(){
		"SetMinSize": func() { dot.SetMinSize(dot.MinSize().AddWidthHeight(5, 5)) },
		"Hide":       dot.Hide,
	} {
		change()
		c.EnsureMinSize()
		// The row grew, so the list lays out its children; none is measured.
		assert.Less(t, c.MinSizeVisits(), 110, name)
		assert.Equal(t, row.MinSize().Height, list.Objects()[1].Position().Y-theme.Padding(), name)
	}
}

// TestHiddenLastOneIsLaidOutAround pins that what holds a hidden object lays the
// others out again though it keeps its own size, and though the hidden one was
// the last, after which no other one moves up.
func TestHiddenLastOneIsLaidOutAround(t *testing.T) {
	test.NewTempApp(t)
	first, last := canvas.NewRectangle(color.White), canvas.NewRectangle(color.White)
	row := container.New(evenly{}, first, last)
	c := settledCanvas(t, container.NewVBox(row))
	require.Equal(t, row.Size().Width/2, first.Size().Width)
	last.Hide()
	c.EnsureMinSize()
	assert.Equal(t, row.Size().Width, first.Size().Width)
	last.Show()
	c.EnsureMinSize()
	assert.Equal(t, row.Size().Width/2, first.Size().Width)
}

// evenly shares the width among the visible objects, and asks for none.
type evenly struct{}

func (evenly) MinSize([]core.CanvasObject) geo.Size { return geo.NewSize(10, 10) }

func (evenly) HeightForWidth([]core.CanvasObject, float32) float32 { return 10 }

func (evenly) Layout(objs []core.CanvasObject, size geo.Size) {
	n := float32(0)
	for _, o := range objs {
		if o.Visible() {
			n++
		}
	}
	for i, o := range objs {
		o.Resize(geo.NewSize(size.Width/n, size.Height))
		o.Move(geo.NewPos(float32(i)*size.Width/n, 0))
	}
}
