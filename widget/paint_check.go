package widget

import (
	"fmt"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/build"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/internal/tree"
)

// A widget that says a change is only paint, with Repaint, and has another size
// after it keeps the old one on screen. So debug builds, and Bellui's own tests,
// measure it again after a Repaint, and say so if its size did change (#2162).

// checkPaint turns that on.
var checkPaint = paintPanics || build.Mode == bellui.BuildDebug

// lastMin is a widget's last answer to MinSize, and what it was given under.
type lastMin struct {
	min, size geo.Size
	in        tree.Conditions
}

// noteMin records that w answered min.
func (w *BaseWidget) noteMin(min geo.Size) {
	if w.lastMin == nil {
		w.lastMin = &lastMin{}
	}
	*w.lastMin = lastMin{min, w.size, w.node.Conditions()}
	w.node.Measured()
}

// checkPainted reports impl, which was just repainted, if its smallest size
// changed with that. It can tell only if w was measured since its last other
// change, under the same theme and at the same size.
func (w *BaseWidget) checkPainted(impl core.Widget) {
	was := w.lastMin
	if was == nil || !w.node.StillMeasured() || was.size != w.size || was.in != w.node.Conditions() {
		return
	}
	now := cache.Renderer(impl).MinSize()
	if now == was.min {
		return
	}
	msg := fmt.Sprintf("bellui: Repaint of a %T changed its smallest size from %v to %v: call Refresh for such a change", impl, was.min, now)
	if paintPanics {
		panic(msg)
	}
	bellui.LogError(msg, nil)
}
