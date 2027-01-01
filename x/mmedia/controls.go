package mmedia

import (
	"fmt"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/lang"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"
)

const (
	// volumeBarWidth is the volume slider's width when there is room for it.
	volumeBarWidth = 120
	// volumeBarMinWidth is the narrowest volume slider worth showing. Below it
	// only the mute button stays.
	volumeBarMinWidth = 48
	// seekBarMinWidth is the least the seek bar gets in one row. Below it the
	// bar takes a row of its own.
	seekBarMinWidth = 160
)

// liveLabel marks a source with no duration, where a position fraction is
// meaningless. SetTime keeps it in front of the elapsed time.
const liveLabel = "live"

// TransportControls provides play/pause, seek, mute, volume, and time display
// controls.
//
// The volume slider and mute are the playback's own volume, 0 to 1, reported
// through OnVolume. The device's volume applies on top and is separate: on a
// phone the hardware buttons do not move the slider, and the slider does not
// move the device volume. That is deliberate (#1095).
type TransportControls struct {
	widget.DisableableWidget // see Disable

	onPlay, onPause, onStop, onScrubEnd callback[func()]
	onSeek, onScrub                     callback[func(time.Duration)]
	onVolume                            callback[func(float64)]

	bar  core.CanvasObject // the controls themselves
	root *bellui.Container // the bar, and the preview when there is one

	playBtn   *widget.Button
	stopBtn   *widget.Button
	muteBtn   *widget.Button
	seekBar   *widget.Slider
	volumeBar *widget.Slider
	timeLabel *widget.Label

	duration time.Duration
	playing  bool

	// preview is the object floated above the seek bar while scrubbing, and
	// previewSize the space to give it. previewAt is the hovered fraction, which
	// is where along the bar it sits. Installed by SetScrubPreview; nil until
	// then, and the layout below simply has nothing to place.
	preview      core.CanvasObject
	previewSize  geo.Size
	previewAt    float64
	previewShown bool

	// muted tracks the toggle state; preMute remembers the level to restore,
	// so unmuting returns to the previous volume rather than to full.
	muted   bool
	preMute float64

	// unseekable is SetSeekable(false): a live source. The seek bar stays
	// disabled for it when the controls are enabled again (#1278).
	unseekable bool
}

// NewTransportControls creates a new transport controls widget.
func NewTransportControls() *TransportControls {
	tc := &TransportControls{}

	tc.playBtn = widget.NewButtonWithIcon("", theme.MediaPlayIcon(), func() {
		if tc.playing {
			tc.onPause.fire(func(f func()) { f() })
		} else {
			tc.onPlay.fire(func(f func()) { f() })
		}
	})

	tc.playBtn.SetAccessibilityLabel(lang.L("Play"))

	tc.stopBtn = widget.NewButtonWithIcon("", theme.MediaStopIcon(), func() {
		tc.onStop.fire(func(f func()) { f() })
	})

	tc.stopBtn.SetAccessibilityLabel(lang.L("Stop"))

	tc.seekBar = widget.NewSlider(0, 1)
	tc.seekBar.SetAccessibilityLabel(lang.L("Position"))
	tc.seekBar.SetStep(0.001)
	// Dragging only previews. OnChanged fires on every drag increment, and with
	// Step = 0.001 one gesture across a long video produces hundreds of them —
	// each a full seek, which decodes and discards frames up to the target while
	// holding the pipeline's decode lock. The label moves here; the seek waits.
	tc.seekBar.SetOnChanged(tc.previewTime)
	// OnChangeEnded fires once, on DragEnd or Tapped, so a whole gesture costs
	// exactly one seek.
	tc.seekBar.SetOnChangeEnded(func(v float64) {
		if tc.duration > 0 {
			at := time.Duration(v * float64(tc.duration))
			tc.onSeek.fire(func(f func(time.Duration)) { f(at) })
		}
	})
	tc.seekBar.SetOnHover(tc.scrubTo)
	tc.seekBar.SetOnHoverEnd(tc.endScrub)

	tc.muteBtn = widget.NewButtonWithIcon("", theme.VolumeUpIcon(), func() {
		if tc.muted {
			restore := tc.preMute
			if restore <= 0 {
				restore = 1.0
			}
			tc.applyVolume(restore)
			return
		}
		tc.preMute = tc.volumeBar.Value()
		tc.applyVolume(0)
	})

	tc.muteBtn.SetAccessibilityLabel(lang.L("Mute"))

	tc.preMute = 1.0
	tc.volumeBar = widget.NewSlider(0, 1)
	tc.volumeBar.SetAccessibilityLabel(lang.L("Volume"))
	tc.volumeBar.SetValueSilently(1)
	tc.volumeBar.SetStep(0.01)
	tc.volumeBar.SetOnChanged(func(v float64) {
		// Dragging to zero is a mute too, so keep the button in step.
		tc.setMuted(v <= 0)
		if v > 0 {
			tc.preMute = v
		}
		tc.fireVolume(v)
	})

	tc.timeLabel = widget.NewLabel("00:00 / 00:00")

	buttons := container.NewHBox(tc.playBtn, tc.stopBtn)
	tc.bar = container.New(&transportLayout{controls: tc, buttons: buttons},
		buttons, tc.timeLabel, tc.seekBar, tc.muteBtn, tc.volumeBar)
	tc.root = container.New(&scrubPreviewLayout{controls: tc}, tc.bar)

	tc.ExtendBaseWidget(tc)
	return tc
}

// SetPlaying updates the play/pause button state.
func (tc *TransportControls) SetPlaying(playing bool) {
	tc.playing = playing
	if playing {
		tc.playBtn.SetIcon(theme.MediaPauseIcon())
		tc.playBtn.SetAccessibilityLabel(lang.L("Pause"))
	} else {
		tc.playBtn.SetIcon(theme.MediaPlayIcon())
		tc.playBtn.SetAccessibilityLabel(lang.L("Play"))
	}
}

// SetTime updates the time display and seek bar position. It runs from the
// pipeline's ticker, several times a second.
//
// While the user is scrubbing it updates neither: moving the thumb would pull it
// out from under the pointer, and rewriting the label would erase the scrub
// preview. The duration is still recorded, since the seek on release converts
// through it.
func (tc *TransportControls) SetTime(current, total time.Duration) {
	if total > 0 {
		tc.duration = total
	}
	if tc.seekBar.Dragging() {
		return
	}

	if total <= 0 {
		// Live source: elapsed time is meaningful, a position fraction is not.
		// The marker SetSeekable put here is kept alongside it — this runs every
		// tick, so writing the elapsed time alone would erase it immediately.
		tc.timeLabel.SetText(liveLabel + " · " + formatDuration(current))
		return
	}
	tc.timeLabel.SetText(fmt.Sprintf("%s / %s", formatDuration(current), formatDuration(total)))
	// Silently: this is the player advancing its own position bar, not the user
	// seeking, and SetValue would be indistinguishable from the latter.
	tc.seekBar.SetValueSilently(float64(current) / float64(total))
}

// scrubTo reports the position under the pointer and moves the preview to it.
//
// Hovering a disabled seek bar reports nothing: a live source has no timeline,
// so there is no position under the pointer to preview, and the bar is disabled
// for exactly that reason.
func (tc *TransportControls) scrubTo(v float64) {
	if tc.duration <= 0 || tc.seekBar.Disabled() {
		return
	}
	tc.previewAt = clampUnit(v)
	if tc.preview != nil && !tc.previewShown {
		tc.previewShown = true
		tc.preview.Show()
	}
	tc.placePreview(tc.root.Size().Width)
	at := time.Duration(tc.previewAt * float64(tc.duration))
	tc.onScrub.fire(func(f func(time.Duration)) { f(at) })
}

// endScrub takes the preview down again. It fires even when the pointer leaves
// mid-drag, which is why hiding is driven from here rather than from a drag end.
func (tc *TransportControls) endScrub() {
	if tc.preview != nil && tc.previewShown {
		tc.previewShown = false
		tc.preview.Hide()
	}
	tc.onScrubEnd.fire(func(f func()) { f() })
}

// SetScrubPreview installs the object to float above the seek bar while the
// pointer is over it, sized to size.
//
// The controls own the placement rather than the player, because the seek bar's
// geometry is theirs: the preview has to sit over the position under the
// pointer, and only the layout that placed the bar knows where that is.
//
// Pass a nil object to remove it.
func (tc *TransportControls) SetScrubPreview(obj core.CanvasObject, size geo.Size) {
	tc.preview = obj
	tc.previewSize = size
	switch {
	case obj == nil:
		tc.previewShown = false
	case !tc.previewShown:
		obj.Hide()
	}
	// Deliberately not hiding an already-shown preview: this is also how a
	// resize arrives, when the first decoded frame replaces the placeholder's
	// guessed aspect ratio, and that happens mid-hover.
	//
	// The preview is a child of its own, so nothing about the controls moves. It
	// comes last to be painted over them.
	if obj == nil {
		tc.root.SetObjects(tc.bar)
	} else {
		tc.root.SetObjects(tc.bar, obj)
	}
}

func clampUnit(v float64) float64 {
	switch {
	case v < 0:
		return 0
	case v > 1:
		return 1
	default:
		return v
	}
}

// previewTime shows where a scrub would land, without seeking there.
func (tc *TransportControls) previewTime(v float64) {
	if tc.duration <= 0 {
		return
	}
	at := time.Duration(v * float64(tc.duration))
	tc.timeLabel.SetText(fmt.Sprintf("%s / %s", formatDuration(at), formatDuration(tc.duration)))
}

// SetVolume updates the volume slider position without firing OnVolume.
func (tc *TransportControls) SetVolume(v float64) {
	tc.volumeBar.SetValueSilently(v)
	tc.setMuted(v <= 0)
	if v > 0 {
		tc.preMute = v
	}
}

// applyVolume moves the slider and notifies, used by the mute toggle. The move
// itself is silent and the change is reported directly: the notification belongs to
// the button press, not to the slider having been repositioned.
func (tc *TransportControls) applyVolume(v float64) {
	tc.volumeBar.SetValueSilently(v)
	tc.setMuted(v <= 0)
	tc.fireVolume(v)
}

func (tc *TransportControls) fireVolume(v float64) {
	tc.onVolume.fire(func(f func(float64)) { f(v) })
}

// setMuted updates the toggle state and its icon.
func (tc *TransportControls) setMuted(muted bool) {
	tc.muted = muted
	if muted {
		tc.muteBtn.SetIcon(theme.VolumeMuteIcon())
		tc.muteBtn.SetAccessibilityLabel(lang.L("Unmute"))
	} else {
		tc.muteBtn.SetIcon(theme.VolumeUpIcon())
		tc.muteBtn.SetAccessibilityLabel(lang.L("Mute"))
	}
}

// SetSeekable enables or disables the seek bar. A live source — a camera or an
// endless stream — reports no duration and cannot be sought, so the control is
// disabled rather than left inviting an operation that cannot work.
func (tc *TransportControls) SetSeekable(seekable bool) {
	tc.unseekable = !seekable
	if seekable {
		if !tc.Disabled() {
			tc.seekBar.Enable()
		}
		return
	}
	tc.seekBar.Disable()
	tc.timeLabel.SetText(liveLabel)
}

// Reset returns the seek bar and time display to the start. Stopping halts the
// pipeline's time updates, so without this the bar keeps the position it had
// when playback stopped.
func (tc *TransportControls) Reset() {
	tc.seekBar.SetValueSilently(0)
	tc.timeLabel.SetText(fmt.Sprintf("%s / %s", formatDuration(0), formatDuration(tc.duration)))
}

// scrubPreviewGap is the space between the top of the controls and the bottom
// of the preview.
const scrubPreviewGap = 6

// CreateRenderer returns the Bellui renderer for this widget.
func (tc *TransportControls) CreateRenderer() core.WidgetRenderer {
	return widget.NewSimpleRenderer(tc.root)
}

// scrubPreviewLayout gives the bar the whole widget and floats the preview
// above it, centred on the position under the pointer.
//
// The preview is placed at a *negative* Y, so it is drawn outside the controls
// and over the video. A plain bellui.Container does not clip its children, so
// that renders; what it does require is that the controls are painted after the
// video, which is why the player orders them that way. It also has to be a
// non-interactive object — an image, not a widget that wants the pointer — or it
// would take the hover that is driving it and the preview would flicker itself
// out of existence.
type scrubPreviewLayout struct {
	controls *TransportControls
}

func (l *scrubPreviewLayout) Layout(objects []core.CanvasObject, size geo.Size) {
	if len(objects) == 0 {
		return
	}
	objects[0].Resize(size)
	objects[0].Move(geo.NewPos(0, 0))
	l.controls.placePreview(size.Width)
}

// placePreview puts the preview over the position under the pointer, inside
// controls of the given width. The layout calls it, and so does each move of the
// pointer, which changes nothing else.
func (tc *TransportControls) placePreview(width float32) {
	if tc.preview == nil || !tc.previewShown {
		return
	}

	pw, ph := tc.previewSize.Width, tc.previewSize.Height
	// The bar is at the origin of the container the preview is in, so the
	// slider's position is already in these coordinates.
	track := tc.seekBar.Size().Width
	x := tc.seekBar.Position().X + float32(tc.previewAt)*track - pw/2
	// Kept inside the widget: a preview half off the window is worse than one
	// no longer exactly over the thumb.
	x = max(min(x, width-pw), 0)

	tc.preview.Resize(tc.previewSize)
	tc.preview.Move(geo.NewPos(x, -ph-scrubPreviewGap))
}

// MinSize reports the bar's own minimum. The preview deliberately contributes
// nothing: it is drawn above the controls, not inside them, so reserving space
// for it would leave a permanent gap for something usually not there.
func (l *scrubPreviewLayout) MinSize(objects []core.CanvasObject) geo.Size {
	if len(objects) == 0 {
		return geo.Size{}
	}
	return objects[0].MinSize()
}

func (l *scrubPreviewLayout) HeightForWidth(objects []core.CanvasObject, width float32) float32 {
	if len(objects) == 0 {
		return 0
	}
	return objects[0].HeightForWidth(width)
}

// transportLayout puts the controls in one row when the seek bar has room
// there. When it has not, the seek bar takes a row of its own above the rest,
// so a narrow window or a phone still shows the position. The volume slider
// gives way first: it takes what is left of its row, and goes when too little
// is left, because the mute button and the device's own volume still work.
type transportLayout struct {
	controls *TransportControls
	buttons  core.CanvasObject
}

func (l *transportLayout) Layout(_ []core.CanvasObject, size geo.Size) {
	tc := l.controls
	pad := theme.Padding()
	buttons, clock, mute := l.buttons.MinSize(), tc.timeLabel.MinSize(), tc.muteBtn.MinSize()
	seekHeight := tc.seekBar.MinSize().Height

	row := size.Height
	y := float32(0)
	if !tc.oneRow(size.Width) {
		tc.seekBar.Move(geo.NewPos(0, 0))
		tc.seekBar.Resize(geo.NewSize(size.Width, seekHeight))
		y = seekHeight
		row -= seekHeight
	}
	centred := func(o core.CanvasObject, x float32, s geo.Size) {
		o.Move(geo.NewPos(x, y+(row-s.Height)/2))
		o.Resize(s)
	}

	centred(l.buttons, 0, buttons)
	centred(tc.timeLabel, buttons.Width+pad, clock)
	start := buttons.Width + clock.Width + 2*pad

	if tc.oneRow(size.Width) {
		volume := geo.NewSize(volumeBarWidth, tc.volumeBar.MinSize().Height)
		tc.volumeBar.Show()
		centred(tc.volumeBar, size.Width-volumeBarWidth, volume)
		centred(tc.muteBtn, size.Width-volumeBarWidth-pad-mute.Width, mute)
		centred(tc.seekBar, start, geo.NewSize(size.Width-volumeBarWidth-mute.Width-2*pad-start, seekHeight))
		return
	}

	width := min(size.Width-start-mute.Width-pad, volumeBarWidth)
	if width < volumeBarMinWidth {
		tc.volumeBar.Hide()
		centred(tc.muteBtn, size.Width-mute.Width, mute)
		return
	}
	tc.volumeBar.Show()
	centred(tc.volumeBar, size.Width-width, geo.NewSize(width, tc.volumeBar.MinSize().Height))
	centred(tc.muteBtn, size.Width-width-pad-mute.Width, mute)
}

// MinSize is the narrowest the controls can be, and the two rows they take then.
func (l *transportLayout) MinSize(objects []core.CanvasObject) geo.Size {
	width := l.controls.fixedWidth()
	return geo.NewSize(width, l.HeightForWidth(objects, width))
}

// HeightForWidth is the height of one row at a width that fits everything in
// one, and of two below it.
func (l *transportLayout) HeightForWidth(_ []core.CanvasObject, width float32) float32 {
	tc := l.controls
	row := max(tc.playBtn.MinSize().Height, tc.timeLabel.MinSize().Height, tc.muteBtn.MinSize().Height)
	if !tc.oneRow(width) {
		row += tc.seekBar.MinSize().Height
	}
	return row
}

// fixedWidth is what the controls other than the seek bar and volume slider
// take in a row.
func (tc *TransportControls) fixedWidth() float32 {
	return 2*tc.playBtn.MinSize().Width + tc.timeLabel.MinSize().Width + tc.muteBtn.MinSize().Width + 3*theme.Padding()
}

// oneRow reports whether every control fits one row at this width.
func (tc *TransportControls) oneRow(width float32) bool {
	return width >= tc.fixedWidth()+volumeBarWidth+seekBarMinWidth+theme.Padding()
}

func formatDuration(d time.Duration) string {
	totalSeconds := int(d.Seconds())
	minutes := totalSeconds / 60
	seconds := totalSeconds % 60
	if minutes >= 60 {
		hours := minutes / 60
		minutes = minutes % 60
		return fmt.Sprintf("%d:%02d:%02d", hours, minutes, seconds)
	}
	return fmt.Sprintf("%02d:%02d", minutes, seconds)
}

var _ core.Widget = (*TransportControls)(nil)
