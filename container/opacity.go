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

var (
	_ core.Widget       = (*Opacity)(nil)
	_ core.OpacityGroup = (*Opacity)(nil)
)

// Opacity draws its content translucent: everything in it is drawn with its
// alpha multiplied by the Opacity, between 0 (not drawn) and 1 (unchanged).
// Opacity containers nest, multiplying. Each draw is faded on its own, so
// where two objects in the content overlap, the lower one shows through.
//
// It is a [core.OpacityGroup], which the desktop and mobile drivers and the
// software painter behind test images all honour.
type Opacity struct {
	widget.BaseWidget
	content core.CanvasObject
	opacity float32
}

// NewOpacity wraps content to draw it at the given opacity.
func NewOpacity(content core.CanvasObject, opacity float32) *Opacity {
	o := &Opacity{content: content, opacity: opacity}
	o.ExtendBaseWidget(o)
	return o
}

// Content returns what is drawn translucent.
//
// Since: 2.0
func (o *Opacity) Content() core.CanvasObject {
	own.Check()
	return o.content
}

// SetContent changes what is drawn translucent. Setting the content it has already does nothing.
//
// Since: 2.0
func (o *Opacity) SetContent(content core.CanvasObject) {
	own.Check()
	if o.content == content {
		return
	}
	o.content = content
	intWidget.StateChanged(o, tree.Layout)
}

// Opacity returns the opacity [Opacity.SetOpacity] set, which can lie outside
// 0 to 1. [Opacity.GroupOpacity] is what is drawn.
//
// Since: 2.0
func (o *Opacity) Opacity() float32 {
	own.Check()
	return o.opacity
}

// SetOpacity changes the content's opacity and redraws it. The content is not
// refreshed: the painters apply the opacity per draw, so nothing in it changes,
// and an animated opacity would otherwise refresh every object under it on
// every frame, an image re-reading its file each time (#1138).
func (o *Opacity) SetOpacity(opacity float32) {
	own.Check()
	if o.opacity == opacity {
		return
	}
	o.opacity = opacity
	canvas.Refresh(o)
}

// GroupOpacity returns the Opacity clamped to [0, 1].
func (o *Opacity) GroupOpacity() float32 {
	return max(0, min(1, o.opacity))
}

func (o *Opacity) CreateRenderer() core.WidgetRenderer {
	o.ExtendBaseWidget(o)
	return &opacityRenderer{o: o, objects: []core.CanvasObject{o.content}}
}

// MinSize is the content's.
func (o *Opacity) MinSize() geo.Size {
	o.ExtendBaseWidget(o)
	return o.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (o *Opacity) HeightForWidth(width float32) float32 {
	o.ExtendBaseWidget(o)
	return o.BaseWidget.HeightForWidth(width)
}

type opacityRenderer struct {
	o       *Opacity
	objects []core.CanvasObject
}

func (r *opacityRenderer) Destroy() {}

func (r *opacityRenderer) Layout(s geo.Size) {
	r.objects[0].Move(geo.Position{})
	r.objects[0].Resize(s)
}

func (r *opacityRenderer) MinSize() geo.Size { return r.objects[0].MinSize() }

func (r *opacityRenderer) HeightForWidth(width float32) float32 {
	return r.objects[0].HeightForWidth(width)
}

func (r *opacityRenderer) WidthForHeight(height float32) float32 {
	if f, ok := r.objects[0].(core.WidthForHeighter); ok {
		return f.WidthForHeight(height)
	}
	return 0
}

func (r *opacityRenderer) Objects() []core.CanvasObject { return r.objects }

func (r *opacityRenderer) Refresh() {
	r.objects[0] = r.o.content
	r.Layout(r.o.Size())
	r.objects[0].Refresh()
}
