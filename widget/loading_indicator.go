package widget

import (
	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"
	internalWidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/theme"
)

// LoadingShape determines the shape of a loading indicator.
type LoadingShape int

const (
	LoadingShapeRect   LoadingShape = iota // Rectangular placeholder (cards, images)
	LoadingShapeCircle                     // Circular placeholder (avatars)
	LoadingShapeText                       // Thin rectangles (text lines)
)

// LoadingIndicator is an MD3 skeleton/shimmer placeholder shown while content loads.
type LoadingIndicator struct {
	BaseWidget
	shape LoadingShape

	anim    *bellui.Animation
	opacity float32
}

// NewLoadingIndicator creates a loading indicator with the given shape.
func NewLoadingIndicator(shape LoadingShape) *LoadingIndicator {
	l := &LoadingIndicator{shape: shape, opacity: 0.3}
	l.ExtendBaseWidget(l)
	return l
}

// Shape is the shape of the placeholder.
//
// Since: 2.0
func (l *LoadingIndicator) Shape() LoadingShape {
	own.Check()
	return l.shape
}

// SetShape sets the shape of the placeholder.
//
// Since: 2.0
func (l *LoadingIndicator) SetShape(shape LoadingShape) {
	own.Check()
	if l.shape == shape {
		return
	}
	l.shape = shape
	l.stateChanged(tree.Layout)
}

func (l *LoadingIndicator) MinSize() geo.Size {
	l.ExtendBaseWidget(l)
	switch l.shape {
	case LoadingShapeCircle:
		return geo.NewSize(40, 40)
	case LoadingShapeText:
		return geo.NewSize(200, 14)
	default:
		return geo.NewSize(200, 100)
	}
}

// HeightForWidth is the height of MinSize, at every width.
//
// Since: 2.0
func (l *LoadingIndicator) HeightForWidth(width float32) float32 {
	l.ExtendBaseWidget(l)
	return l.BaseWidget.HeightForWidth(width)
}

func (l *LoadingIndicator) CreateRenderer() core.WidgetRenderer {
	l.ExtendBaseWidget(l)

	r := &loadingRenderer{indicator: l}
	r.Refresh()

	// Start pulse animation.
	l.anim = &bellui.Animation{
		Duration:    canvas.DurationStandard * 3,
		RepeatCount: bellui.AnimationRepeatForever,
		AutoReverse: true,
		Curve:       bellui.AnimationEaseInOut,
		Tick: func(done float32) {
			l.opacity = 0.12 + done*0.24 // oscillate between 0.12 and 0.36
			r.updateOpacity()
		},
	}
	l.anim.Start()

	return r
}

type loadingRenderer struct {
	internalWidget.BaseRenderer
	shape     core.CanvasObject
	indicator *LoadingIndicator
}

func (r *loadingRenderer) MinSize() geo.Size {
	return r.indicator.MinSize()
}

func (r *loadingRenderer) Layout(size geo.Size) {
	r.shape.Resize(size)
}

// syncShape draws a circle, or a rectangle with the corners of the shape.
func (r *loadingRenderer) syncShape() {
	if r.indicator.shape == LoadingShapeCircle {
		if _, ok := r.shape.(*canvas.Circle); !ok {
			r.shape = &canvas.Circle{}
		}
	} else {
		rect, ok := r.shape.(*canvas.Rectangle)
		if !ok {
			rect = canvas.NewRectangle(nil)
			r.shape = rect
		}
		rect.SetCornerRadius(8)
		if r.indicator.shape == LoadingShapeText {
			rect.SetCornerRadius(4)
		}
	}
	r.SetObjects([]core.CanvasObject{r.shape})
}

func (r *loadingRenderer) Refresh() {
	r.syncShape()
	r.updateOpacity()
	r.Layout(r.indicator.Size())
	canvas.Refresh(r.indicator.super())
}

func (r *loadingRenderer) updateOpacity() {
	th := r.indicator.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()
	baseColor := th.Color(theme.ColorNameOnSurface, v)

	// Apply opacity to base color.
	nr, ng, nb, _ := baseColor.RGBA()
	a := uint8(r.indicator.opacity * 255)

	c := &nrgbaColor{uint8(nr >> 8), uint8(ng >> 8), uint8(nb >> 8), a}

	switch s := r.shape.(type) {
	case *canvas.Circle:
		s.SetFillColor(c)
		s.Refresh()
	case *canvas.Rectangle:
		s.SetFillColor(c)
		s.Refresh()
	}
}

func (r *loadingRenderer) Destroy() {
	if r.indicator.anim != nil {
		r.indicator.anim.Stop()
	}
}

type nrgbaColor struct {
	r, g, b, a uint8
}

func (c *nrgbaColor) RGBA() (r, g, b, a uint32) {
	return uint32(c.r) * 257, uint32(c.g) * 257, uint32(c.b) * 257, uint32(c.a) * 257
}
