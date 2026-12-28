//go:build !no_glfw && !ci && !mobile && !wasm

package glfw

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/internal/build"
	"github.com/belluikit/bellui/v2/widget"
)

// watcher reports what it is told.
type watcher struct {
	widget.BaseWidget
	told chan bool
}

func (w *watcher) CreateRenderer() core.WidgetRenderer {
	return widget.NewSimpleRenderer(canvas.NewRectangle(nil))
}
func (w *watcher) Appeared()    { w.told <- true }
func (w *watcher) Disappeared() { w.told <- false }

// TestAppeared_RealWindow hides, minimizes and restores a real window, and
// hides the app, with nothing else that would draw a frame (#2165).
func TestAppeared_RealWindow(t *testing.T) {
	w := createWindow("Sight")
	defer w.Close()
	see := &watcher{told: make(chan bool, 8)}
	see.ExtendBaseWidget(see)
	w.SetContent(see)

	wait := func(want bool, after string) {
		t.Helper()
		select {
		case got := <-see.told:
			assert.Equal(t, want, got, after)
			runOnMain(func() { assert.Equal(t, want, d.IsOnScreen(see), after) })
		case <-time.After(5 * time.Second):
			t.Fatalf("told nothing: %s", after)
		}
	}
	runOnMain(w.window.Show)
	wait(true, "shown")
	runOnMain(w.window.Hide)
	wait(false, "hidden")
	runOnMain(w.window.Show)
	wait(true, "shown again")

	was := platformAppHidden
	runOnMain(func() { platformAppHidden = func() bool { return true } })
	wait(false, "the app hidden")
	runOnMain(func() { platformAppHidden = was })
	wait(true, "the app shown again")

	if build.IsWayland {
		return // it does not tell a window that it was minimized
	}
	runOnMain(func() { w.viewport.Iconify() })
	wait(false, "minimized")
	runOnMain(func() { w.viewport.Restore() })
	wait(true, "restored")
	assert.Empty(t, see.told, "told more than once")
}
