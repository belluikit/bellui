package container

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/driver/desktop"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

func TestInnerWindow_Alignment(t *testing.T) {
	w := NewInnerWindow("Title", widget.NewLabel("Content"))
	w.Resize(geo.NewSize(150, 100))
	assert.Equal(t, widget.ButtonAlignCenter, w.alignment)
	assert.NotEqual(t, widget.ButtonAlignCenter, w.buttonPosition())

	buttons := test.WidgetRenderer(w).(*innerWindowRenderer).buttonBox
	w.alignment = widget.ButtonAlignLeading
	w.Refresh()
	assert.Zero(t, buttons.Position().X)

	w.alignment = widget.ButtonAlignTrailing
	w.Refresh()
	// The bar is inset by one padding each side; trailing buttons sit at its
	// right edge. Derived rather than a literal so it holds for the larger
	// mobile touch-target buttons too (#254).
	barWidth := w.Size().Width - theme.Padding()*2
	assert.Equal(t, barWidth-buttons.MinSize().Width, buttons.Position().X)
}

func TestInnerWindow_Close(t *testing.T) {
	w := NewInnerWindow("Thing", widget.NewLabel("Content"))

	outer := test.NewTempWindow(t, w)
	outer.SetPadded(false)
	outer.Resize(w.MinSize())
	assert.True(t, w.Visible())

	closePos := geo.NewPos(10, 10)
	if w.buttonPosition() == widget.ButtonAlignTrailing {
		closePos = geo.NewPos(w.Size().Width-10, 10)
	}
	test.TapCanvas(outer.Canvas(), closePos)
	assert.False(t, w.Visible())

	w.Show()
	assert.True(t, w.Visible())

	closing := true
	w.closeIntercept = func() {
		closing = true
	}

	test.TapCanvas(outer.Canvas(), closePos)
	assert.True(t, closing)
	assert.True(t, w.Visible())
}

func TestInnerWindow_MinSize(t *testing.T) {
	content := widget.NewLabel("Content")
	w := NewInnerWindow("Thing", content)

	btnMin := theme.Size(theme.SizeNameWindowButtonHeight)

	winMin := w.MinSize()
	assert.Equal(t, content.MinSize().Height+w.barHeight()+theme.Padding()*3, winMin.Height)
	assert.Greater(t, winMin.Width, btnMin*3+theme.Padding()*5)

	w2 := NewInnerWindow("Much longer title that will truncate", widget.NewLabel("Content"))
	assert.Equal(t, winMin, w2.MinSize())
}

func TestInnerWindow_CornerResizeCursor(t *testing.T) {
	w := NewInnerWindow("Title", widget.NewLabel("Content"))

	// Asserted on the corner the renderer installs, not a throwaway one, so
	// swapping the corner out cannot silently drop the affordance. It sits
	// bottom-right, so the shape is the northwest–southeast diagonal (#269).
	corner, ok := test.WidgetRenderer(w).(*innerWindowRenderer).corner.(desktop.Cursorable)
	require.True(t, ok, "the resize corner must offer a desktop cursor")
	assert.Equal(t, desktop.NWSEResizeCursor, corner.Cursor())
}

func TestInnerWindow_SetContent(t *testing.T) {
	w := NewInnerWindow("Title", widget.NewLabel("Content"))
	r := cache.Renderer(w).(*innerWindowRenderer)
	title := r.Objects()[4].(*bellui.Container)
	assert.Equal(t, "Content", title.Objects()[0].(*widget.Label).Text())

	w.SetContent(widget.NewLabel("Content2"))
	assert.Equal(t, "Content2", title.Objects()[0].(*widget.Label).Text())
}

func TestInnerWindow_SetMaximized(t *testing.T) {
	w := NewInnerWindow("Title", widget.NewLabel("Content"))

	icon := test.WidgetRenderer(w).(*innerWindowRenderer).buttons[2]
	assert.Equal(t, "foreground_maximize.svg", icon.b.Icon().Name())

	w.SetMaximized(true)
	assert.Equal(t, "foreground_fullscreen-exit.svg", icon.b.Icon().Name())
}

func TestInnerWindow_SetPadded(t *testing.T) {
	w := NewInnerWindow("Title", widget.NewLabel("Content"))
	minPadded := w.MinSize()

	w.SetPadded(false)
	assert.Less(t, w.MinSize().Height, minPadded.Height)

	w.SetPadded(true)
	assert.Equal(t, minPadded, w.MinSize())
}

func TestInnerWindow_SetTitle(t *testing.T) {
	w := NewInnerWindow("Title1", widget.NewLabel("Content"))
	r := cache.Renderer(w).(*innerWindowRenderer)
	title := r.bar.Objects()[2].(*bellui.Container).Objects()[0].(*draggableLabel)
	assert.Equal(t, "Title1", title.Text())

	w.SetTitle("Title2")
	assert.Equal(t, "Title2", title.Text())
}
