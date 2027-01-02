package container_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"

	"github.com/belluikit/bellui/v2"
)

// What v1 wrote as box.Objects = nil becomes box.SetObjects(nil), which Go reads as one
// child that is nil. It empties the container, and a nil among others is left out (#2164).
func TestSetChildren_NilIsNone(t *testing.T) {
	test.NewTempApp(t)
	one := canvas.NewText("one", nil)

	box := container.NewVBox(one)
	w := test.NewTempWindow(t, box)
	box.SetObjects(nil)
	assert.Empty(t, box.Objects())
	test.Frame(w.Canvas())
	box.SetObjects(nil, one)
	assert.Len(t, box.Objects(), 1)
	assert.Empty(t, bellui.NewContainer(layout.NewVBoxLayout(), nil).Objects())

	paned := container.NewHPaned(one)
	w.SetContent(paned)
	test.Frame(w.Canvas())
	paned.SetPanels(nil)
	assert.Empty(t, paned.Panels())
	assert.Empty(t, paned.Weights())
	test.Frame(w.Canvas())
	w.SetContent(container.NewVPaned(nil))
	test.Frame(w.Canvas())

	windows := container.NewMultipleWindows(container.NewInnerWindow("one", widget.NewLabel("one")))
	w.SetContent(windows)
	test.Frame(w.Canvas())
	windows.SetWindows(nil)
	assert.Empty(t, windows.Windows())
	test.Frame(w.Canvas())
	assert.Empty(t, container.NewMultipleWindows(nil).Windows())
}
