package mmedia

import (
	"io"
	"strings"
	"sync"
	"time"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/canvas"
	"github.com/belluikit/bellui/container"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/layout"
	"github.com/belluikit/bellui/theme"
	"github.com/belluikit/bellui/widget"

	"github.com/belluikit/bellui/x/mmedia/internal/subtitle"
)

// SubtitleTrack is a list of timed subtitle cues, as LoadSRT and LoadWebVTT
// parse them. Build one to give a SubtitleOverlay cues from another source,
// such as a stream's embedded subtitles or a format this package does not
// parse, and pass it to [SubtitleOverlay.LoadTrack].
type SubtitleTrack = subtitle.Track

// SubtitleCue is one subtitle in a [SubtitleTrack]: its text, shown from
// Start to End inclusive. Settings carries WebVTT cue settings verbatim; the
// overlay does not apply them.
type SubtitleCue = subtitle.Cue

// SubtitleOverlay is a Bellui widget that renders timed subtitle text
// over a video player. It supports SRT and WebVTT formats.
type SubtitleOverlay struct {
	widget.BaseWidget

	mu       sync.Mutex
	track    *subtitle.Track
	label    *canvas.Text
	position time.Duration
}

// NewSubtitleOverlay creates a new subtitle overlay widget.
func NewSubtitleOverlay() *SubtitleOverlay {
	so := &SubtitleOverlay{}
	so.label = canvas.NewText("", theme.Color(theme.ColorNameForeground))
	so.label.TextSize = 20
	so.label.Alignment = bellui.TextAlignCenter
	so.label.TextStyle = bellui.TextStyle{Bold: true}
	so.ExtendBaseWidget(so)
	return so
}

// LoadSRT loads subtitles from an SRT file. A cue that does not parse is
// skipped; the error reports a file that cannot be read or holds no cue.
func (so *SubtitleOverlay) LoadSRT(r io.Reader) error {
	track, err := subtitle.ParseSRT(r)
	if err != nil {
		return err
	}
	so.mu.Lock()
	so.track = track
	so.mu.Unlock()
	return nil
}

// LoadWebVTT loads subtitles from a WebVTT file. A cue that does not parse is
// skipped; the error reports a file that cannot be read, has no WEBVTT
// header or holds no cue.
func (so *SubtitleOverlay) LoadWebVTT(r io.Reader) error {
	track, err := subtitle.ParseWebVTT(r)
	if err != nil {
		return err
	}
	so.mu.Lock()
	so.track = track
	so.mu.Unlock()
	return nil
}

// LoadTrack sets the subtitle track directly, replacing any loaded one. The
// overlay reads the track whenever SetPosition is called, so do not change it
// after loading.
func (so *SubtitleOverlay) LoadTrack(track *SubtitleTrack) {
	so.mu.Lock()
	so.track = track
	so.mu.Unlock()
}

// SetPosition updates the current playback position and refreshes the subtitle.
func (so *SubtitleOverlay) SetPosition(pos time.Duration) {
	so.mu.Lock()
	so.position = pos
	track := so.track
	so.mu.Unlock()

	if track == nil {
		so.updateText("")
		return
	}

	cues := track.CuesAt(pos)
	if len(cues) == 0 {
		so.updateText("")
		return
	}

	// Join multiple simultaneous cues.
	var texts []string
	for _, c := range cues {
		texts = append(texts, c.Text)
	}
	so.updateText(strings.Join(texts, "\n"))
}

func (so *SubtitleOverlay) updateText(text string) {
	if so.label.Text != text {
		so.label.Text = text
		so.label.Refresh()
	}
}

// CreateRenderer returns the Bellui widget renderer.
func (so *SubtitleOverlay) CreateRenderer() core.WidgetRenderer {
	bg := canvas.NewRectangle(theme.Color(theme.ColorNameShadow))
	bg.SetMinSize(geo.NewSize(0, 0))

	content := container.New(
		layout.NewStackLayout(),
		bg,
		container.NewPadded(so.label),
	)

	return widget.NewSimpleRenderer(content)
}

// --- Integration with MediaPlayer ---

// MediaPlayerWithSubtitles creates a MediaPlayer with a subtitle overlay.
// The subtitle position auto-updates with playback time. The player's
// WithOnTimeUpdate callback keeps running alongside it.
func MediaPlayerWithSubtitles(player *MediaPlayer, subtitleOverlay *SubtitleOverlay) *bellui.Container {
	// The player's own time callback feeds the overlay. Replacing the
	// pipeline's callback instead raced playback already running, and
	// dropped the app's WithOnTimeUpdate (#1827).
	player.subtitles.Store(subtitleOverlay)

	// Stack the subtitle overlay on top of the video, controls at the bottom.
	// The video sits in an aspect-preserving container because a streaming
	// raster is always drawn stretched.
	vw, vh := player.pipe.VideoSize()
	video := container.New(&aspectLayout{width: vw, height: vh}, player.surface.Object())
	videoWithSubs := container.NewStack(
		video,
		container.NewVBox(
			layout.NewSpacer(),
			subtitleOverlay,
		),
	)

	return container.NewBorder(
		nil,
		player.controls,
		nil,
		nil,
		videoWithSubs,
	)
}
