package container

import (
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"
	intWidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/widget"
)

// Declare conformity with Widget interface
var _ core.Widget = (*PathClip)(nil)

// PathClip clips its content to an arbitrary path shape using stencil-based
// clipping. The clip path defines the region inside which content is visible.
type PathClip struct {
	widget.BaseWidget
	clipPath *canvas.Path
	content  core.CanvasObject
}

// NewPathClip returns a new path-clipping container.
func NewPathClip(clipPath *canvas.Path, content core.CanvasObject) *PathClip {
	pc := &PathClip{clipPath: clipPath, content: content}
	pc.ExtendBaseWidget(pc)
	return pc
}

// ClipPath returns the path the content shows inside of.
//
// Since: 2.0
func (pc *PathClip) ClipPath() *canvas.Path {
	own.Check()
	return pc.clipPath
}

// SetClipPath changes the path the content shows inside of. Setting the path it
// has already does nothing. After a change inside that path, call Refresh.
//
// Since: 2.0
func (pc *PathClip) SetClipPath(path *canvas.Path) {
	own.Check()
	if pc.clipPath == path {
		return
	}
	pc.clipPath = path
	intWidget.StateChanged(pc, tree.Paint)
}

// Content returns what the path clips.
//
// Since: 2.0
func (pc *PathClip) Content() core.CanvasObject {
	own.Check()
	return pc.content
}

// SetContent changes what the path clips. Setting the content it has already does nothing.
//
// Since: 2.0
func (pc *PathClip) SetContent(content core.CanvasObject) {
	own.Check()
	if pc.content == content {
		return
	}
	pc.content = content
	intWidget.StateChanged(pc, tree.Layout)
}

// CreateRenderer returns a new renderer for PathClip.
func (pc *PathClip) CreateRenderer() core.WidgetRenderer {
	pc.ExtendBaseWidget(pc)
	return &pathClipRenderer{pc: pc, objects: []core.CanvasObject{pc.content}}
}

// MinSize returns the minimum size — delegates to content.
func (pc *PathClip) MinSize() geo.Size {
	pc.ExtendBaseWidget(pc)
	if pc.content == nil {
		return geo.NewSize(1, 1)
	}
	return pc.content.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (pc *PathClip) HeightForWidth(width float32) float32 {
	pc.ExtendBaseWidget(pc)
	if pc.content == nil {
		return 1
	}
	return pc.content.HeightForWidth(width)
}

type pathClipRenderer struct {
	pc      *PathClip
	objects []core.CanvasObject
}

func (r *pathClipRenderer) Destroy() {}

func (r *pathClipRenderer) Layout(s geo.Size) {
	if r.pc.content != nil {
		r.pc.content.Resize(grownToContent(r.pc.content, s))
	}
}

func (r *pathClipRenderer) MinSize() geo.Size {
	if r.pc.content == nil {
		return geo.NewSize(1, 1)
	}
	return r.pc.content.MinSize()
}

func (r *pathClipRenderer) WidthForHeight(height float32) float32 {
	if f, ok := r.pc.content.(core.WidthForHeighter); ok {
		return f.WidthForHeight(height)
	}
	return 0
}

func (r *pathClipRenderer) Objects() []core.CanvasObject {
	return r.objects
}

func (r *pathClipRenderer) Refresh() {
	r.objects[0] = r.pc.content
	r.Layout(r.pc.Size())
	if r.pc.content != nil {
		r.pc.content.Refresh()
	}
}

// ClipPath returns the path used for clipping. Returns any to avoid import
// cycles in the internal/driver package. This is a marker method detected
// by the paint loop to enable stencil-based path clipping.
func (r *pathClipRenderer) ClipPath() any {
	return r.pc.clipPath
}
