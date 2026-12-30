//go:build darwin && !ci

package realloop_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/driver"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/widget"
)

// nativeView notes the window handle of each attempt to attach it.
type nativeView struct{ handles []uintptr }

func (v *nativeView) Attach(w bellui.Window) error {
	w.(driver.NativeWindow).RunNative(func(ctx any) {
		v.handles = append(v.handles, ctx.(driver.MacWindowContext).NSWindow)
	})
	return nil
}
func (v *nativeView) SetGeometry(geo.Rectangle, geo.Rectangle, float32) {}
func (v *nativeView) SetVisible(bool)                                   {}
func (v *nativeView) Destroy()                                          {}

// A host attaches its view once. In the first content of a window it has to wait for the
// window to open, as there is no native window before (#2277).
func TestNativeViewWaitsForItsWindow(t *testing.T) {
	view := &nativeView{}
	var w bellui.Window
	bellui.DoAndWait(func() {
		w = testApp.NewWindow("native view")
		w.SetContent(widget.NewNativeViewHost(view))
		w.Resize(geo.NewSize(300, 200))
	})
	time.Sleep(200 * time.Millisecond) // frames in which the window isn't open
	bellui.DoAndWait(func() { assert.Empty(t, view.handles, "attached before the window opened") })

	bellui.DoAndWait(w.Show)
	defer bellui.DoAndWait(w.Hide)
	var handles []uintptr
	for deadline := time.Now().Add(2 * time.Second); time.Now().Before(deadline) && len(handles) == 0; {
		time.Sleep(50 * time.Millisecond)
		bellui.DoAndWait(func() { handles = append(handles, view.handles...) })
	}
	if assert.Len(t, handles, 1, "attached once") {
		assert.NotZero(t, handles[0], "attached without a native window")
	}
}
