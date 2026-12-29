//go:build !wasm

package mobile

import (
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2"
	belluicanvas "github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/layout"
)

// oneCanvasApp has a driver that finds every object on c.
type oneCanvasApp struct {
	bellui.App
	c core.Canvas
}

func (a *oneCanvasApp) Driver() bellui.Driver { return &oneCanvasDriver{a.App.Driver(), a.c} }

type oneCanvasDriver struct {
	bellui.Driver
	c core.Canvas
}

func (d *oneCanvasDriver) CanvasForObject(core.CanvasObject) core.Canvas { return d.c }

// Every setter of a container shows its change by itself, with no Refresh, and
// asks for nothing when the container has the value already (#2126).
func TestContainerSettersAskForAFrame(t *testing.T) {
	content := container.NewWithoutLayout(belluicanvas.NewRectangle(color.Black))
	c := newCanvas(bellui.CurrentDevice()).(*canvas)
	was := bellui.CurrentApp()
	bellui.SetCurrentApp(&oneCanvasApp{was, c})
	t.Cleanup(func() { bellui.SetCurrentApp(was) })

	bellui.DoAndWait(func() {
		c.SetContent(content)
		c.Resize(geo.NewSize(100, 100))
		c.EnsureMinSize()
		c.CheckDirtyAndClear()
		require.False(t, c.IsDirty())

		content.SetObjects(belluicanvas.NewRectangle(color.White))
		assert.True(t, c.IsDirty())

		grid := layout.NewGridLayoutWithColumns(1)
		for _, set := range []struct {
			name string
			do   func()
		}{
			{"SetLayout", func() { content.SetLayout(grid) }},
			{"SetClipToBounds", func() { content.SetClipToBounds(true) }},
			{"SetClipCornerRadius", func() { content.SetClipCornerRadius(4) }},
			{"SetClipToBounds off", func() { content.SetClipToBounds(false) }},
		} {
			for _, want := range []bool{true, false} {
				c.EnsureMinSize()
				c.CheckDirtyAndClear()
				require.False(t, c.IsDirty(), set.name)
				set.do()
				assert.Equal(t, want, c.IsDirty(), set.name)
			}
		}
	})
}
