//go:build !ci && !no_glfw && !mobile && !wasm && ((linux && (!x11 || wayland)) || (wayland && !x11 && (freebsd || openbsd || netbsd)))

package glfw

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/driver"
	"github.com/belluikit/bellui/v2/internal/build"
)

// RunNative called off the main goroutine returns. On Wayland it waited there
// for a reply from the compositor while the event loop read from the same
// connection, so it could crash, or never return (#2086). GLFW keeps a
// window's handle, so only the first call on each window asks for it: hence a
// new window each time.
func TestWindow_RunNativeOffMainGoroutine(t *testing.T) {
	if !build.IsWayland {
		t.Skip("reads a Wayland window's handles")
	}
	for i := range 30 {
		var w *safeWindow
		runOnMain(func() { w = createWindow("RunNative") })
		runOnMain(w.window.Show)

		got := make(chan driver.WaylandWindowContext, 1)
		go w.window.RunNative(func(ctx any) { got <- ctx.(driver.WaylandWindowContext) })
		select {
		case ctx := <-got:
			assert.NotZero(t, ctx.WaylandSurface)
			onMain := driver.WaylandWindowContext{}
			runOnMain(func() {
				w.window.RunNative(func(c any) { onMain = c.(driver.WaylandWindowContext) })
			})
			assert.Equal(t, onMain, ctx, "the same handles as on the main goroutine")
		case <-time.After(5 * time.Second):
			require.FailNow(t, "RunNative did not return", "window %d", i)
		}
		runOnMain(w.window.Close)
	}
}
