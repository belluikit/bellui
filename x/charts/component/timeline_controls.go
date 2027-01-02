package component

import (
	"fmt"
	"image/color"
	"slices"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

// TimelineControls are the default controls of a timeline: step back, play or
// pause, step forward, a slider over the steps and the name of the current one.
// The app places them anywhere, usually under the chart whose steps they are.
// TimelineConfig.AutoPlay starts playback when they are first shown. Playback
// they started pauses when they are taken out of their window or it closes, and
// goes on when they are shown again.
//
// An app that wants other controls calls the TimelineState's own methods.
//
// Experimental: added in #343 and may change until a second app uses it. The
// stable route is TimelineState's methods.
//
// Since: 1.8
type TimelineControls struct {
	widget.BaseWidget

	labels            []string // the names of the steps
	drawn             bool     // CreateRenderer has run
	state             *TimelineState
	prev, play, next  *widget.IconButton
	slider            *timelineSlider
	label             *widget.Label
	sizer             *canvas.Rectangle // as wide as the widest label, so the slider stays put
	ours              bool              // these controls started the playback
	resume            bool              // and go on with it when they are shown again
	stopWatch, stopAt func()
}

// NewTimelineControls returns controls for ts, with the names of its steps.
func NewTimelineControls(ts *TimelineState, labels ...string) *TimelineControls {
	t := &TimelineControls{state: ts, labels: slices.Clone(labels)}
	t.prev = iconButton("Previous step", theme.MediaSkipPreviousIcon(), ts.Prev)
	t.play = iconButton("Play", theme.MediaPlayIcon(), t.togglePlay)
	t.next = iconButton("Next step", theme.MediaSkipNextIcon(), ts.Next)
	t.slider = &timelineSlider{}
	t.slider.ExtendBaseWidget(t.slider)
	t.slider.SetStep(1)
	t.slider.SetOnChanged(func(v float64) { ts.GoTo(int(v + 0.5)) })
	t.slider.SetAccessibilityLabel("Step")
	t.label = widget.NewLabel("")
	t.sizer = canvas.NewRectangle(color.Transparent)
	t.ExtendBaseWidget(t)
	t.sync()
	return t
}

// Labels returns the names of the steps.
func (t *TimelineControls) Labels() []string { return slices.Clone(t.labels) }

// SetLabels names the steps, such as the year each one shows. A step without a name
// shows its number and the total.
func (t *TimelineControls) SetLabels(labels []string) {
	if slices.Equal(t.labels, labels) {
		return
	}
	t.labels = slices.Clone(labels)
	if t.drawn {
		t.Refresh()
	}
}

// togglePlay pauses, or plays on. At the last step it starts over.
func (t *TimelineControls) togglePlay() {
	ts := t.state
	if ts.playing {
		ts.Stop()
		return
	}
	if !ts.config.Loop && ts.current >= ts.total-1 {
		ts.GoTo(0)
	}
	t.start()
}

func (t *TimelineControls) start() {
	t.state.Play()
	t.ours = t.state.playing
}

// stepName is what the label says at step i.
func (t *TimelineControls) stepName(i int) string {
	if i >= 0 && i < len(t.labels) && t.labels[i] != "" {
		return t.labels[i]
	}
	if t.state.total <= 0 {
		return ""
	}
	return fmt.Sprintf("%d / %d", i+1, t.state.total)
}

// sync shows the state in the controls.
func (t *TimelineControls) sync() {
	ts := t.state
	if !ts.playing {
		t.ours = false
	}
	icon, name := theme.MediaPlayIcon(), "Play"
	if ts.playing {
		icon, name = theme.MediaPauseIcon(), "Pause"
	}
	if t.play.AccessibilityLabel() != name {
		t.play.SetAccessibilityLabel(name)
		t.play.SetIcon(icon)
	}
	many := ts.total > 1
	enable(t.prev, many && ts.current > 0)
	enable(t.play, many)
	enable(t.next, many && (ts.config.Loop || ts.current < ts.total-1))
	enable(t.slider, many)
	name = t.stepName(ts.current)
	t.slider.step = name
	if last := float64(max(1, ts.total-1)); t.slider.Max() != last {
		t.slider.SetMax(last)
	}
	t.slider.SetValueSilently(float64(ts.current))
	if t.label.Text() != name {
		t.label.SetText(name)
	}
}

func enable(w interface {
	Enable()
	Disable()
	Disabled() bool
}, on bool,
) {
	switch {
	case on && w.Disabled():
		w.Enable()
	case !on && !w.Disabled():
		w.Disable()
	}
}

// measure makes room for the widest name.
func (t *TimelineControls) measure() {
	var widest geo.Size
	for i := range max(1, t.state.total) {
		widest = widest.Max(theme.MeasureTextForWidget(t.stepName(i), t.Theme().Size(theme.SizeNameText), t.label.TextStyle(), t))
	}
	widest.Width += 2 * t.Theme().Size(theme.SizeNameInnerPadding)
	t.sizer.SetMinSize(geo.NewSize(widest.Width, 0))
}

// CreateRenderer implements core.Widget.
func (t *TimelineControls) CreateRenderer() core.WidgetRenderer {
	t.drawn = true
	t.measure()
	t.sync()
	t.stopWatch = t.state.watch(t.sync)
	if t.resume || t.state.config.AutoPlay && !t.state.autoPlayed {
		t.stopAt = whenOnScreen(t, func() {
			t.resume, t.state.autoPlayed = false, true
			t.start()
		})
	}
	buttons := container.NewHBox(t.prev, t.play, t.next)
	return &timelineRenderer{
		WidgetRenderer: widget.NewSimpleRenderer(container.NewBorder(nil, nil, buttons, container.NewStack(t.sizer, t.label), t.slider)),
		controls:       t,
	}
}

type timelineRenderer struct {
	core.WidgetRenderer
	controls *TimelineControls
}

// Refresh implements core.WidgetRenderer.
func (r *timelineRenderer) Refresh() {
	r.controls.measure()
	r.controls.sync()
	r.WidgetRenderer.Refresh()
}

// Destroy implements core.WidgetRenderer.
func (r *timelineRenderer) Destroy() {
	t := r.controls
	t.stopWatch()
	if t.stopAt != nil {
		t.stopAt()
		t.stopAt = nil
	}
	if t.ours && t.state.playing {
		t.state.Stop()
		t.ours, t.resume = false, true
	}
	r.WidgetRenderer.Destroy()
}

// whenOnScreen calls f once, on the main goroutine, when obj is first seen on
// screen, unless the returned function is called before. The toolkit answers
// whether an object is on screen but does not announce it, so this asks a few
// times a second.
func whenOnScreen(obj core.CanvasObject, f func()) (cancel func()) {
	done := make(chan struct{})
	ended := false // only used on the main goroutine, as cancel is called there
	end := func() {
		if !ended {
			ended = true
			close(done)
		}
	}
	go func() {
		ticker := time.NewTicker(250 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				bellui.Do(func() {
					if !ended && bellui.IsOnScreen(obj) {
						end()
						f()
					}
				})
			}
		}
	}()
	return end
}

// iconButton is an icon button with a name for screen readers.
func iconButton(name string, icon bellui.Resource, tapped func()) *widget.IconButton {
	b := widget.NewIconButton(icon, tapped)
	b.SetAccessibilityLabel(name)
	return b
}

// timelineSlider is a slider that says the name of its step to screen readers.
type timelineSlider struct {
	widget.Slider
	step string
}

// AccessibleValue implements core.AccessibleValuer.
func (s *timelineSlider) AccessibleValue() string { return s.step }
