package render

import (
	"image/color"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/widget"
)

// LoadingOverlay displays a semi-transparent overlay with a loading message.
type LoadingOverlay struct {
	widget.BaseWidget

	message string
	visible bool
	drawn   bool
}

// NewLoadingOverlay creates a loading overlay.
func NewLoadingOverlay() *LoadingOverlay {
	o := &LoadingOverlay{message: "Loading..."}
	o.ExtendBaseWidget(o)
	return o
}

// Show displays the overlay.
func (o *LoadingOverlay) Show() {
	o.visible = true
	o.BaseWidget.Show()
	o.Refresh()
}

// Hide hides the overlay.
func (o *LoadingOverlay) Hide() {
	o.visible = false
	o.BaseWidget.Hide()
}

// Message returns the text on the overlay.
func (o *LoadingOverlay) Message() string { return o.message }

// SetMessage sets the text on the overlay. A new one says "Loading...".
func (o *LoadingOverlay) SetMessage(msg string) {
	if o.message == msg {
		return
	}
	o.message = msg
	if o.drawn {
		o.Refresh()
	}
}

func (o *LoadingOverlay) CreateRenderer() core.WidgetRenderer {
	o.ExtendBaseWidget(o)
	o.drawn = true
	r := &loadingRenderer{
		overlay: o,
		bg:      canvas.NewRectangle(nil),
		label:   canvas.NewText("", nil),
	}
	r.label.SetTextSize(14)
	r.label.SetAlignment(bellui.TextAlignCenter)
	r.Refresh()
	return r
}

type loadingRenderer struct {
	overlay *LoadingOverlay
	bg      *canvas.Rectangle
	label   *canvas.Text
}

func (r *loadingRenderer) Layout(size geo.Size) {
	r.bg.Resize(size)
	r.label.Move(geo.NewPos(0, size.Height/2-10))
	r.label.Resize(geo.NewSize(size.Width, 20))
}

func (r *loadingRenderer) MinSize() geo.Size {
	return geo.NewSize(100, 50)
}

func (r *loadingRenderer) Refresh() {
	tc := ResolveThemeColors()
	red, green, blue, _ := tc.Background.RGBA()
	r.bg.SetFillColor(color.NRGBA{R: uint8(red >> 8), G: uint8(green >> 8), B: uint8(blue >> 8), A: 180})
	r.label.SetColor(tc.Foreground)
	r.label.SetText(r.overlay.message)
}

func (r *loadingRenderer) Objects() []core.CanvasObject {
	return []core.CanvasObject{r.bg, r.label}
}

func (r *loadingRenderer) Destroy() {}
