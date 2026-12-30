//go:build !gl && !wasm

package mobile

import (
	"testing"

	"github.com/stretchr/testify/assert"

	bcanvas "github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/geo"
)

// releasePainter counts the releases of its GPU device.
type releasePainter struct {
	framePainter
	released int
}

func (p *releasePainter) Release() {
	p.released++
	p.surface = false // no frame begins without a device
}

// TestWindowCloseReleasesPainter pins #1623: closing a window releases its
// painter's GPU device, whether it is the top window or lies under another.
// Hiding one does not: a hidden window can be shown again. The device itself
// needs a phone, where hack/multiwindowprobe -auto checks it.
func TestWindowCloseReleasesPainter(t *testing.T) {
	// On main, as an app does it: a scroll another test left coasting refreshes
	// the driver's current window there, whichever test made that.
	d.DoFromGoroutine(func() { windowCloseReleasesPainter(t) }, true)
}

func windowCloseReleasesPainter(t *testing.T) {
	t.Helper()
	open := func() (*window, *releasePainter) {
		w := d.CreateWindow("Release").(*window)
		w.SetContent(bcanvas.NewRectangle(nil))
		p := &releasePainter{framePainter: framePainter{surface: true}}
		w.canvas.SetPainter(p)
		w.Show()
		return w, p
	}
	under, underP := open()
	top, topP := open()

	top.Hide()
	assert.Zero(t, topP.released, "hiding keeps the device")
	top.Show()

	under.Close()
	assert.Equal(t, 1, underP.released, "closed while under another window")
	assert.Zero(t, topP.released, "the window above keeps its device")

	closedDuring := -1
	top.SetOnClosed(func() { closedDuring = topP.released })
	top.Close()
	assert.Zero(t, closedDuring, "the window's OnClosed still has the device")
	assert.Equal(t, 1, topP.released, "closed on top")

	// A frame under way for the window when it closed (an animation's tick
	// closed it) goes on to paint, and draws nothing.
	d.paintWindow(top, geo.NewSize(100, 100))
	d.presentPainter(top.canvas)
	assert.Zero(t, topP.draws)
}
