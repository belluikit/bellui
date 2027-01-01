//go:build !no_glfw && !ci && !mobile && !wasm

package glfw

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/widget"
)

// statefulWidget's renderer counts the times it is destroyed, as a renderer
// holding a decoder or a stream would notice.
type statefulWidget struct {
	widget.BaseWidget

	destroyed int
}

func newStatefulWidget() *statefulWidget {
	w := &statefulWidget{}
	w.ExtendBaseWidget(w)
	return w
}

func (w *statefulWidget) CreateRenderer() core.WidgetRenderer {
	return &statefulRenderer{w: w, rect: canvas.NewRectangle(nil)}
}

type statefulRenderer struct {
	w    *statefulWidget
	rect *canvas.Rectangle
}

func (r *statefulRenderer) Destroy()                     { r.w.destroyed++ }
func (r *statefulRenderer) Layout(size geo.Size)         { r.rect.Resize(size) }
func (r *statefulRenderer) MinSize() geo.Size            { return geo.NewSize(10, 10) }
func (r *statefulRenderer) Objects() []core.CanvasObject { return []core.CanvasObject{r.rect} }
func (r *statefulRenderer) Refresh()                     {}

// TestPaintedWidgetKeepsItsRendererPastValidDuration is #1146's first
// done-when on desktop: a widget the paint walk reaches every frame keeps its
// renderer however long it is painted, and however long it is not. It goes when
// the widget leaves the window.
func TestPaintedWidgetKeepsItsRendererPastValidDuration(t *testing.T) {
	if onLoop(t, TestPaintedWidgetKeepsItsRendererPastValidDuration) {
		return
	}
	now := time.Date(2026, time.November, 11, 0, 0, 0, 0, time.UTC)
	inLoop(func() { cache.SetClockForTests(t, func() time.Time { return now }) })
	step := func() { // clock and Clean belong to the main goroutine
		inLoop(func() { now = now.Add(cache.ValidDuration + 11*time.Second) })
	}

	w := createWindow("Renderer lifetime")
	defer w.Close()
	sw := newStatefulWidget()
	w.SetContent(container.NewVBox(widget.NewLabel("above"), sw))
	w.Resize(geo.NewSize(100, 100))
	inLoop(func() { w.window.Show() })
	begun := func() uint64 {
		var n uint64
		inLoop(func() {
			n = w.canvas.Painter().(interface{ FramesBegun() uint64 }).FramesBegun()
		})
		return n
	}
	// What drawSingleFrame does with a dirty window: paint it, then clean the
	// caches with the canvas refreshed.
	frame := func() {
		repaintWindow(w)
		inLoop(func() { cache.Clean() })
	}

	var first core.WidgetRenderer
	for deadline := time.Now().Add(2 * time.Second); first == nil; {
		if time.Now().After(deadline) {
			t.Skip("the window began no frame for 2s (occluded, or no GPU surface)")
		}
		frame()
		inLoop(func() { first, _ = cache.CachedRenderer(sw) })
	}
	require.NotNil(t, first)

	// Clean runs at most every 10 s; step further than that and than
	// ValidDuration, so that every frame's Clean drops all that has an expiry.
	began := begun()
	for i := 0; i < 5; i++ {
		step()
		frame()
	}
	if begun()-began < 5 {
		t.Skipf("the window began %d of 5 frames (occluded)", begun()-began)
	}

	var r core.WidgetRenderer
	var destroyed int
	inLoop(func() { r, _ = cache.CachedRenderer(sw); destroyed = sw.destroyed })
	assert.Same(t, first, r, "the painted widget got a new renderer")
	assert.Zero(t, destroyed, "the painted widget's renderer was destroyed")

	for range 3 { // no frame draws it
		step()
		inLoop(func() { cache.Clean() })
	}
	inLoop(func() { destroyed = sw.destroyed })
	assert.Zero(t, destroyed, "a widget in the window lost its renderer for not being drawn")

	w.SetContent(widget.NewLabel("next"))
	frame()
	inLoop(func() { destroyed = sw.destroyed })
	assert.Equal(t, 1, destroyed, "a widget that left kept its renderer")
}
