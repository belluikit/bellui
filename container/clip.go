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
var _ core.Widget = (*Clip)(nil)

// Clip describes a rectangular region  that will clip anything outside its bounds.
//
// Since: 1.0
type Clip struct {
	widget.BaseWidget
	content core.CanvasObject
}

// NewClip returns a new rectangular clipping object.
//
// Since: 1.0
func NewClip(content core.CanvasObject) *Clip {
	c := &Clip{content: content}
	c.ExtendBaseWidget(c)
	return c
}

// Content returns what the clip cuts off at its bounds.
//
// Since: 2.0
func (c *Clip) Content() core.CanvasObject {
	own.Check()
	return c.content
}

// SetContent changes what the clip cuts off at its bounds. Setting the content it has already does nothing.
//
// Since: 2.0
func (c *Clip) SetContent(content core.CanvasObject) {
	own.Check()
	if c.content == content {
		return
	}
	c.content = content
	intWidget.StateChanged(c, tree.Layout)
}

func (c *Clip) CreateRenderer() core.WidgetRenderer {
	c.ExtendBaseWidget(c)
	return newClipRenderer(c)
}

// MinSize for a Clip simply returns Size{1, 1} as there is no
// explicit content
func (c *Clip) MinSize() geo.Size {
	c.ExtendBaseWidget(c)
	return geo.NewSize(1, 1)
}

// HeightForWidth is the height of MinSize, at every width.
//
// Since: 2.0
func (c *Clip) HeightForWidth(width float32) float32 {
	c.ExtendBaseWidget(c)
	return c.BaseWidget.HeightForWidth(width)
}

type clipRenderer struct {
	c       *Clip
	objects []core.CanvasObject
}

func newClipRenderer(c *Clip) *clipRenderer {
	return &clipRenderer{c: c, objects: []core.CanvasObject{c.content}}
}

func (r *clipRenderer) Destroy() {
}

func (r *clipRenderer) Layout(s geo.Size) {
	r.objects[0].Resize(grownToContent(r.objects[0], s))
}

// grownToContent is the size o gets in a clip of size s: that size, or what o
// needs where that is more. Its height is the one it needs at the width it gets.
func grownToContent(o core.CanvasObject, s geo.Size) geo.Size {
	width := geo.Max(s.Width, o.MinSize().Width)
	return geo.NewSize(width, geo.Max(s.Height, o.HeightForWidth(width)))
}

func (r *clipRenderer) MinSize() geo.Size {
	return r.objects[0].MinSize()
}

func (r *clipRenderer) Objects() []core.CanvasObject {
	return r.objects
}

func (r *clipRenderer) Refresh() {
	r.objects[0] = r.c.content
	r.Layout(r.c.Size())
	r.objects[0].Refresh()
}

// IsClip marks this widget as clipping. It is on the renderer to avoid a public API addition.
func (r *clipRenderer) IsClip() {}
