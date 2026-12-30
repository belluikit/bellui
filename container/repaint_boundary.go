package container

import (
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"
	intWidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/widget"
)

// Declare conformity with Widget interface
var _ core.Widget = (*RepaintBoundary)(nil)

// RepaintBoundary isolates its content subtree for repaint purposes.
// When the subtree is unchanged, it is rendered from a cached framebuffer
// object (FBO) as a single textured quad, avoiding the cost of walking
// and drawing the entire subtree each frame.
//
// Use this to wrap independently-updating regions of the UI (e.g. charts,
// video players, animated panels) so that refreshing one region does not
// force a full repaint of the entire canvas.
//
// Since: 1.0
type RepaintBoundary struct {
	widget.BaseWidget
	content core.CanvasObject
}

// NewRepaintBoundary creates a new RepaintBoundary wrapping the given content.
//
// Since: 1.0
func NewRepaintBoundary(content core.CanvasObject) *RepaintBoundary {
	rb := &RepaintBoundary{content: content}
	rb.ExtendBaseWidget(rb)
	return rb
}

// Content returns what is repainted on its own.
//
// Since: 2.0
func (rb *RepaintBoundary) Content() core.CanvasObject {
	own.Check()
	return rb.content
}

// SetContent changes what is repainted on its own. Setting the content it has already does nothing.
//
// Since: 2.0
func (rb *RepaintBoundary) SetContent(content core.CanvasObject) {
	own.Check()
	if rb.content == content {
		return
	}
	rb.content = content
	intWidget.StateChanged(rb, tree.Layout)
}

// CreateRenderer returns a renderer for the RepaintBoundary.
func (rb *RepaintBoundary) CreateRenderer() core.WidgetRenderer {
	rb.ExtendBaseWidget(rb)
	return &repaintBoundaryRenderer{
		boundary: rb,
		objects:  []core.CanvasObject{rb.content},
	}
}

type repaintBoundaryRenderer struct {
	boundary *RepaintBoundary
	objects  []core.CanvasObject
}

func (r *repaintBoundaryRenderer) Destroy() {}

func (r *repaintBoundaryRenderer) Layout(s geo.Size) {
	if r.objects[0] != nil {
		r.objects[0].Resize(s)
	}
}

func (r *repaintBoundaryRenderer) MinSize() geo.Size {
	if r.objects[0] != nil {
		return r.objects[0].MinSize()
	}
	return geo.Size{}
}

func (r *repaintBoundaryRenderer) HeightForWidth(width float32) float32 {
	if r.objects[0] != nil {
		return r.objects[0].HeightForWidth(width)
	}
	return 0
}

func (r *repaintBoundaryRenderer) WidthForHeight(height float32) float32 {
	if f, ok := r.objects[0].(core.WidthForHeighter); ok {
		return f.WidthForHeight(height)
	}
	return 0
}

func (r *repaintBoundaryRenderer) Objects() []core.CanvasObject {
	return r.objects
}

func (r *repaintBoundaryRenderer) Refresh() {
	r.objects[0] = r.boundary.content
	if r.objects[0] != nil {
		r.Layout(r.boundary.Size())
		r.objects[0].Refresh()
	}
}

// IsRepaintBoundary is a marker method detected by the paint walk to enable
// FBO-cached rendering of this widget's subtree.
func (r *repaintBoundaryRenderer) IsRepaintBoundary() {}
