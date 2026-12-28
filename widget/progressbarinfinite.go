package widget

import (
	"time"

	"github.com/belluikit/bellui/v2/internal/cache"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/theme"
)

const (
	infiniteRefreshRate              = 50 * time.Millisecond
	maxProgressBarInfiniteWidthRatio = 1.0 / 5
	minProgressBarInfiniteWidthRatio = 1.0 / 20
	progressBarInfiniteStepSizeRatio = 1.0 / 50
)

type infProgressRenderer struct {
	widget.BaseRenderer
	background, bar canvas.Rectangle
	animation       bellui.Animation
	wasRunning      bool
	progress        *ProgressBarInfinite
	// rtl is the direction the bar was last laid out in. The animation ticks
	// outside a layout walk, where only a tree lookup could tell, so it reads
	// the direction Layout saw instead.
	rtl bool
}

// MinSize calculates the minimum size of a progress bar.
func (p *infProgressRenderer) MinSize() geo.Size {
	th := p.progress.Theme()
	innerPad2 := th.Size(theme.SizeNameInnerPadding) * 2
	// this is to create the same size infinite progress bar as regular progress bar
	text := bellui.MeasureText("100%", th.Size(theme.SizeNameText), bellui.TextStyle{})

	return geo.NewSize(text.Width+innerPad2, text.Height+innerPad2)
}

func (p *infProgressRenderer) updateBar(done float32) {
	if !bellui.IsOnScreen(p.progress) {
		// On a tab not selected or under a hidden container: the animation
		// keeps its place in time and draws it once seen again (#1061).
		return
	}
	size := p.progress.Size()
	progressWidth := size.Width
	spanWidth := progressWidth + (progressWidth * (maxProgressBarInfiniteWidthRatio / 2))
	maxBarWidth := progressWidth * maxProgressBarInfiniteWidthRatio

	barCenterX := spanWidth*done - (spanWidth-progressWidth)/2
	barPos := geo.NewPos(barCenterX-maxBarWidth/2, 0)
	barSize := geo.NewSize(maxBarWidth, size.Height)
	if barPos.X < 0 {
		barSize.Width += barPos.X
		barPos.X = 0
	}
	if barPos.X+barSize.Width > progressWidth {
		barSize.Width = progressWidth - barPos.X
	}
	if p.rtl {
		// Right-to-left, the sweep starts from the right (#779).
		barPos.X = progressWidth - barPos.X - barSize.Width
	}

	p.bar.Resize(barSize)
	p.bar.Move(barPos)
	canvas.Refresh(&p.bar)
}

// Layout the components of the infinite progress bar
func (p *infProgressRenderer) Layout(size geo.Size) {
	p.rtl = lang.IsRTLDirection()
	p.background.Resize(size)
}

// Refresh updates the size and position of the horizontal scrolling infinite progress bar
func (p *infProgressRenderer) Refresh() {
	running := p.progress.Running()
	if running {
		if !p.wasRunning {
			p.start()
		}
		return // we refresh from the goroutine
	} else if p.wasRunning {
		p.stop()
		return
	}

	th := p.progress.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()
	cornerRadius := th.Size(theme.SizeNameInputRadius)
	primaryColor := th.Color(theme.ColorNamePrimary, v)

	p.background.FillColor = progressBlendColor(primaryColor)
	p.background.CornerRadius = cornerRadius
	p.bar.FillColor = primaryColor
	p.bar.CornerRadius = cornerRadius
	p.background.Refresh()
	p.bar.Refresh()
	canvas.Refresh(p.progress.super())
}

// Start the infinite progress bar background thread to update it continuously
func (p *infProgressRenderer) start() {
	p.animation.Duration = time.Second * 3
	p.animation.Tick = p.updateBar
	p.animation.Curve = bellui.AnimationLinear
	p.animation.RepeatCount = bellui.AnimationRepeatForever
	p.animation.AutoReverse = true

	p.wasRunning = true
	p.animation.Start()
}

// Stop the background thread from updating the infinite progress bar
func (p *infProgressRenderer) stop() {
	p.wasRunning = false
	p.animation.Stop()
}

func (p *infProgressRenderer) Destroy() {
	p.progress.running = false

	p.stop()
}

// ProgressBarInfinite widget creates a horizontal panel that indicates waiting indefinitely
// An infinite progress bar loops 0% -> 100% repeatedly until Stop() is called
type ProgressBarInfinite struct {
	BaseWidget
	running bool
	stopped bool // by Stop or Hide, for the next renderer
}

// Show this widget, if it was previously hidden
func (p *ProgressBarInfinite) Show() {
	p.running, p.stopped = true, false

	p.BaseWidget.Show()
}

// Hide this widget, if it was previously visible
func (p *ProgressBarInfinite) Hide() {
	p.running, p.stopped = false, true

	p.BaseWidget.Hide()
	// BaseWidget.Hide refreshes only the canvas; the renderer must hear of it
	// to stop the animation, which would otherwise run on while hidden (#497).
	if cache.IsRendered(p) {
		cache.Renderer(p).Refresh()
	}
}

// Start the infinite progress bar animation
func (p *ProgressBarInfinite) Start() {
	p.stopped = false
	if p.running {
		return
	}

	p.running = true
	p.BaseWidget.Refresh()
}

// Stop the infinite progress bar animation
func (p *ProgressBarInfinite) Stop() {
	p.stopped = true
	if !p.running {
		return
	}

	p.running = false
	p.BaseWidget.Refresh()
}

// Running returns the current state of the infinite progress animation
func (p *ProgressBarInfinite) Running() bool {
	return p.running
}

// MinSize returns the size that this widget should not shrink below
func (p *ProgressBarInfinite) MinSize() geo.Size {
	p.ExtendBaseWidget(p)
	return p.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (p *ProgressBarInfinite) HeightForWidth(width float32) float32 {
	p.ExtendBaseWidget(p)
	return p.BaseWidget.HeightForWidth(width)
}

// CreateRenderer is a private method to Bellui which links this widget to its renderer
func (p *ProgressBarInfinite) CreateRenderer() core.WidgetRenderer {
	p.ExtendBaseWidget(p)
	th := p.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	primaryColor := th.Color(theme.ColorNamePrimary, v)
	cornerRadius := th.Size(theme.SizeNameInputRadius)

	render := &infProgressRenderer{
		background: canvas.Rectangle{
			FillColor:    progressBlendColor(primaryColor),
			CornerRadius: cornerRadius,
		},
		bar: canvas.Rectangle{
			FillColor:    primaryColor,
			CornerRadius: cornerRadius,
		},
		progress: p,
	}

	render.SetObjects([]core.CanvasObject{&render.background, &render.bar})

	if !p.stopped {
		p.running = true
		render.start() // nothing else refreshes a new renderer to start it (#497)
	}
	return render
}

// NewProgressBarInfinite creates a new progress bar widget that loops indefinitely from 0% -> 100%
// SetValue() is not defined for infinite progress bar
// To stop the looping progress and set the progress bar to 100%, call ProgressBarInfinite.Stop()
func NewProgressBarInfinite() *ProgressBarInfinite {
	bar := &ProgressBarInfinite{}
	bar.ExtendBaseWidget(bar)
	return bar
}
