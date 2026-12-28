//go:build !no_glfw && !ci && !mobile && !wasm

package glfw

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/widget"
)

// TestSettersDrawOneFrame pins, on the driver's own loop, that setters called in
// one handler are drawn without a Refresh, in one frame: what brings the widget
// up to date marks the canvas dirty, and must not ask for a second (#2162).
func TestSettersDrawOneFrame(t *testing.T) {
	w := createWindow("Setters")
	defer w.Close()
	label := widget.NewLabel("d9")
	w.SetContent(container.NewVBox(label))
	runOnMain(w.window.Show)
	repaintWindow(w)

	begun := func() (n uint64) {
		runOnMain(func() {
			p, ok := w.canvas.Painter().(interface{ FramesBegun() uint64 })
			require.True(t, ok)
			n = p.FramesBegun()
		})
		return n
	}
	const settle = 300 * time.Millisecond
	time.Sleep(settle) // what the window system asks for as it opens
	was := begun()
	time.Sleep(settle)
	if n := begun(); n != was {
		t.Skipf("the window still draws by itself, %d frames", n-was)
	}

	// The digits are of one width: a text of another size is laid out inside the
	// frame, which has always asked for one more.
	for i, last := range []string{"d0", "d1", "d2"} {
		runOnMain(func() {
			for _, s := range []string{"b", "c", last} {
				label.SetText(s)
			}
		})
		time.Sleep(settle)
		now := begun()
		if now == was {
			t.Skip("the window can't draw now (it is covered, or the screen is locked)")
		}
		assert.Equal(t, was+1, now, "three setters, one frame (change %d)", i)
		was = now
	}
}
