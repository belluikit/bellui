//go:build !no_glfw && !ci && !mobile && !wasm

package glfw

import (
	"image/color"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/widget"
)

// TestSettersDrawOneFrame pins, on the driver's own loop, that setters called in
// one handler are drawn without a Refresh, in one frame: what brings the widget
// up to date marks the canvas dirty, and must not ask for a second (#2162).
func TestSettersDrawOneFrame(t *testing.T) {
	if onLoop(t, TestSettersDrawOneFrame) {
		return
	}
	w := createWindow("Setters")
	defer w.Close()
	label := widget.NewLabel("d9")
	w.SetContent(container.NewVBox(label))
	inLoop(w.window.Show)
	repaintWindow(w)

	was := stillWindow(t, w)
	// The digits are of one width: a text of another size is laid out inside the
	// frame, which asks for one more (#2188).
	for i, last := range []string{"d0", "d1", "d2"} {
		inLoop(func() {
			for _, s := range []string{"b", "c", last} {
				label.SetText(s)
			}
		})
		pause(settleTime)
		now := framesBegun(t, w)
		if now == was {
			t.Skip("the window can't draw now (it is covered, or the screen is locked)")
		}
		assert.Equal(t, was+1, now, "three setters, one frame (change %d)", i)
		was = now
	}
}

// TestPrimitiveSettersDrawAFrame pins that a primitive shown, given a transform
// or another smallest size is drawn with no Refresh (#2162), and so is a
// container given another layout or clip (#2126).
func TestPrimitiveSettersDrawAFrame(t *testing.T) {
	if onLoop(t, TestPrimitiveSettersDrawAFrame) {
		return
	}
	w := createWindow("Primitives")
	defer w.Close()
	dot := canvas.NewRectangle(color.White)
	dot.SetMinSize(geo.NewSize(20, 20))
	box := container.NewHBox(dot, widget.NewLabel("beside"))
	w.SetContent(container.NewVBox(box, widget.NewLabel("below")))
	inLoop(w.window.Show)
	repaintWindow(w)
	was := stillWindow(t, w)

	for _, change := range []struct {
		name string
		do   func()
	}{
		{"control", func() { w.canvas.SetDirty() }},
		{"SetTransform", func() { dot.SetTransform(geo.NewRotation(1)) }},
		{"Hide", dot.Hide},
		{"Show", dot.Show},
		{"SetMinSize", func() { dot.SetMinSize(geo.NewSize(30, 30)) }},
		{"SetLayout", func() { box.SetLayout(layout.NewVBoxLayout()) }},
		{"SetClipToBounds", func() { box.SetClipToBounds(true) }},
		{"SetClipCornerRadius", func() { box.SetClipCornerRadius(8) }},
	} {
		inLoop(change.do)
		pause(settleTime)
		now := framesBegun(t, w)
		if now == was && change.name == "control" {
			t.Skip("the window can't draw now (it is covered, or the screen is locked)")
		}
		assert.Greater(t, now, was, change.name)
		was = now
	}
}

const settleTime = 300 * time.Millisecond

func framesBegun(t *testing.T, w *safeWindow) (n uint64) {
	inLoop(func() {
		p, ok := w.canvas.Painter().(interface{ FramesBegun() uint64 })
		require.True(t, ok)
		n = p.FramesBegun()
	})
	return n
}

// stillWindow waits until w draws nothing by itself, as one does while the
// window system opens it, and returns the frames it began so far.
func stillWindow(t *testing.T, w *safeWindow) uint64 {
	pause(settleTime)
	was := framesBegun(t, w)
	pause(settleTime)
	if n := framesBegun(t, w); n != was {
		t.Skipf("the window still draws by itself, %d frames", n-was)
	}
	return was
}
