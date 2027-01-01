package widget

import (
	"image/color"
	"math"
	"strconv"

	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/tree"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/data/binding"
	"github.com/belluikit/bellui/v2/geo"
	col "github.com/belluikit/bellui/v2/internal/color"
	"github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/theme"
)

type progressRenderer struct {
	widget.BaseRenderer
	background, bar canvas.Rectangle
	label           canvas.Text
	ratio           float32
	progress        *ProgressBar
	textMemo        measureMemo // MinSize's text measurement (#487)
}

// MinSize calculates the minimum size of a progress bar.
// This is simply the "100%" label size plus padding.
func (p *progressRenderer) MinSize() geo.Size {
	text := "100%"
	if format := p.progress.textFormatter; format != nil {
		text = format()
	}

	th := p.progress.Theme()
	padding := th.Size(theme.SizeNameInnerPadding) * 2
	size := p.textMemo.measure(p.progress, text, p.label.TextSize(), p.label.TextStyle())
	return size.AddWidthHeight(padding, padding)
}

func (p *progressRenderer) calculateRatio() {
	p.ratio = float32(p.progress.done())
}

func (p *progressRenderer) updateBar() {
	p.Layout(p.progress.Size()) // Make sure that bar length updates.

	// Don't draw rectangles when they can't be seen.
	widget.ShowIf(&p.background, p.ratio != 1.0)
	widget.ShowIf(&p.bar, p.ratio != 0.0)

	if text := p.progress.textFormatter; text != nil {
		p.label.SetText(text())
		return
	}

	p.label.SetText(strconv.Itoa(int(p.ratio*100)) + "%")
}

// Layout the components of the check widget
func (p *progressRenderer) Layout(size geo.Size) {
	p.calculateRatio()

	p.bar.Move(geo.Position{})
	p.bar.Resize(geo.NewSize(size.Width*p.ratio, size.Height))
	p.background.Resize(size)
	p.label.Resize(size)
	// Right-to-left, the bar fills from the right (#779), as Flutter's
	// LinearProgressIndicator does. An app that wants it left-to-right
	// wraps it in a container.DirectionScope.
	mirrorIfRTL([]core.CanvasObject{&p.bar}, size.Width)
}

// applyTheme updates the progress bar to match the current theme
func (p *progressRenderer) applyTheme() {
	th := p.progress.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	primaryColor := th.Color(theme.ColorNamePrimary, v)
	inputRadius := th.Size(theme.SizeNameInputRadius)

	p.background.SetFillColor(progressBlendColor(primaryColor))
	p.background.SetCornerRadius(inputRadius)
	p.bar.SetFillColor(primaryColor)
	p.bar.SetCornerRadius(inputRadius)
	p.label.SetColor(th.Color(theme.ColorNameForegroundOnPrimary, v))
	p.label.SetTextSize(th.Size(theme.SizeNameText))
}

func (p *progressRenderer) Refresh() {
	p.applyTheme()
	p.updateBar()
	p.background.Refresh()
	p.bar.Refresh()
	p.label.Refresh()
	canvas.Refresh(p.progress.super())
}

var (
	_ core.Accessible       = (*ProgressBar)(nil)
	_ core.AccessibleValuer = (*ProgressBar)(nil)
)

// ProgressBar widget creates a horizontal panel that indicates progress
type ProgressBar struct {
	BaseWidget

	min, max float64
	value    float64 // as it was set; shown is what is within the range

	textFormatter func() string

	binder basicBinder
}

// AccessibleRole returns [core.RoleProgressBar].
func (p *ProgressBar) AccessibleRole() core.AccessibleRole { return core.RoleProgressBar }

// AccessibleLabel returns an empty string; progress bars have no intrinsic label.
func (p *ProgressBar) AccessibleLabel() string { return "" }

// AccessibleValue returns a human-readable percentage string.
func (p *ProgressBar) AccessibleValue() string {
	if p.textFormatter != nil {
		return p.textFormatter()
	}
	return strconv.Itoa(int(p.done()*100)) + "%"
}

// AccessibleRange returns the minimum, maximum, and current progress values.
func (p *ProgressBar) AccessibleRange() (min, max, current float64) {
	min, max = p.limits()
	return min, max, p.shown()
}

// limits is the range the bar shows: from 0 to 1 while it has none.
func (p *ProgressBar) limits() (min, max float64) {
	if p.min == 0 && p.max == 0 {
		return 0, 1
	}
	return p.min, p.max
}

// shown is the value within the range.
func (p *ProgressBar) shown() float64 {
	min, max := p.limits()
	return math.Min(max, math.Max(min, p.value))
}

// done is how much of the range is done, from 0 to 1.
func (p *ProgressBar) done() float64 {
	min, max := p.limits()
	if max <= min {
		return 0
	}
	return (p.shown() - min) / (max - min)
}

// Bind connects the specified data source to this ProgressBar.
// The current value will be displayed and any changes in the data will cause the widget to update.
//
// Since: 1.0
func (p *ProgressBar) Bind(data binding.Float) {
	p.binder.SetCallback(p.updateFromData)
	p.binder.Bind(data)
}

// Value is the current value. It is never outside [ProgressBar.Min] and
// [ProgressBar.Max].
//
// Since: 2.0
func (p *ProgressBar) Value() float64 {
	own.Check()
	return p.shown()
}

// SetValue sets the current value, between [ProgressBar.Min] and
// [ProgressBar.Max]. One outside them shows as the nearest of the two, and in
// full once they are set to hold it.
func (p *ProgressBar) SetValue(v float64) {
	own.Check()
	if p.value == v {
		return
	}
	p.value = v
	p.progressed()
}

// progressed draws the bar again. Only a text of the app's own can change its
// size: without one there is always room for "100%".
func (p *ProgressBar) progressed() {
	if p.textFormatter != nil {
		p.stateChanged(tree.Layout)
		return
	}
	p.stateChanged(tree.Paint)
}

// Min is the value at which nothing is done, at first 0.
//
// Since: 2.0
func (p *ProgressBar) Min() float64 {
	own.Check()
	return p.min
}

// SetMin sets the value at which nothing is done.
//
// Since: 2.0
func (p *ProgressBar) SetMin(min float64) {
	own.Check()
	if p.min == min {
		return
	}
	p.min = min
	p.progressed()
}

// Max is the value at which everything is done, at first 1.
//
// Since: 2.0
func (p *ProgressBar) Max() float64 {
	own.Check()
	return p.max
}

// SetMax sets the value at which everything is done.
//
// Since: 2.0
func (p *ProgressBar) SetMax(max float64) {
	own.Check()
	if p.max == max {
		return
	}
	p.max = max
	p.progressed()
}

// TextFormatter is the function [ProgressBar.SetTextFormatter] set, or nil.
//
// Since: 2.0
func (p *ProgressBar) TextFormatter() func() string {
	own.Check()
	return p.textFormatter
}

// SetTextFormatter sets a function that gives the text on the bar, in place of
// the percentage, or nil for the percentage again. The bar calls it each time it
// is measured or drawn.
//
// Since: 2.0
func (p *ProgressBar) SetTextFormatter(format func() string) {
	own.Check()
	if format == nil && p.textFormatter == nil {
		return
	}
	p.textFormatter = format
	p.stateChanged(tree.Layout)
}

// MinSize returns the size that this widget should not shrink below
func (p *ProgressBar) MinSize() geo.Size {
	p.ExtendBaseWidget(p)
	return p.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (p *ProgressBar) HeightForWidth(width float32) float32 {
	p.ExtendBaseWidget(p)
	return p.BaseWidget.HeightForWidth(width)
}

// CreateRenderer is a private method to Bellui which links this widget to its renderer
func (p *ProgressBar) CreateRenderer() core.WidgetRenderer {
	p.ExtendBaseWidget(p)
	renderer := &progressRenderer{progress: p}
	renderer.label.SetAlignment(bellui.TextAlignCenter)
	renderer.applyTheme()
	renderer.updateBar()

	renderer.SetObjects([]core.CanvasObject{&renderer.background, &renderer.bar, &renderer.label})
	return renderer
}

// Unbind disconnects any configured data source from this ProgressBar.
// The current value will remain at the last value of the data source.
//
// Since: 1.0
func (p *ProgressBar) Unbind() {
	p.binder.Unbind()
}

// NewProgressBar creates a new progress bar widget.
// It goes from 0 to 1: see [ProgressBar.SetMin] and [ProgressBar.SetMax].
// The display will convert this to a percentage.
func NewProgressBar() *ProgressBar {
	bar := &ProgressBar{min: 0, max: 1}
	bar.ExtendBaseWidget(bar)
	return bar
}

// NewProgressBarWithData returns a progress bar connected with the specified data source.
//
// Since: 1.0
func NewProgressBarWithData(data binding.Float) *ProgressBar {
	p := NewProgressBar()
	p.Bind(data)
	return p
}

func progressBlendColor(clr color.Color) color.Color {
	r, g, b, a := col.ToNRGBA(clr)
	faded := uint8(a) / 2
	return &color.NRGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: faded}
}

func (p *ProgressBar) updateFromData(data binding.DataItem) {
	if data == nil {
		return
	}
	floatSource, ok := data.(binding.Float)
	if !ok {
		return
	}

	val, err := floatSource.Get()
	if err != nil {
		bellui.LogError("Error getting current data value", err)
		return
	}
	p.SetValue(val)
}
