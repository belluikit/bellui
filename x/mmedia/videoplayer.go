package mmedia

import (
	"io"
	"sync/atomic"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/widget"

	"github.com/belluikit/bellui/x/mmedia/v2/internal/pipeline"
)

// VideoPlayer is a Bellui widget that displays video frames.
// Decoding is handled by FFmpeg, so any container and codec the bundled
// libraries support will play.
//
// It has no controls and takes no input, so it is deliberately not
// core.Disableable: there is nothing for disabled to make inert, and dimming
// the picture is not a disabled look (owner decision on #1278). Put
// TransportControls beside it for controls that can be disabled.
type VideoPlayer struct {
	widget.BaseWidget

	pipe    *pipeline.Pipeline
	surface *videoSurface
	minSize geo.Size
	opts    *options
	// loop is read by the end-of-playback callback on the pipeline's display
	// goroutine and set by SetLoop from any goroutine (#1827).
	loop atomic.Bool

	transport transport // orders Play/Pause/Stop/Close against a loop restart (#527)
}

// NewVideoPlayer creates a new video player widget from an io.Reader.
// The container and codecs are probed automatically. A reader that also
// implements io.Seeker supports seeking; a plain stream is forward-only.
//
// A stream with audio fails here when the audio device will not open or the
// stream cannot be converted to its format; see the package documentation.
// WithoutAudio leaves the sound out, and the device closed.
//
// Close the player when it is no longer needed; nothing else does. Taking it
// out of a window, or bellui destroying its renderer, leaves it playing
// (#1145).
func NewVideoPlayer(r io.Reader, opts ...Option) (*VideoPlayer, error) {
	o := buildOptions(opts)
	if err := o.refuseNetworkBuffer("NewVideoPlayer"); err != nil {
		return nil, err
	}
	open := pipeline.NewPipeline
	if o.withoutAudio {
		open = pipeline.NewPipelineWithoutAudio
	}
	pipe, err := open(r)
	if err != nil {
		return nil, err
	}
	return newVideoPlayerFromPipeline(pipe, o)
}

// NewVideoPlayerURL plays from a file path or network URL, letting FFmpeg own
// the I/O rather than reading through Go. Unlike the io.Reader form this
// supports seeking within a network stream (via range requests) and formats
// that fetch their own data, such as HLS — a playlist read as a byte stream
// is only text.
//
// http and https are compiled in, as are the hls and rtsp demuxers and the
// rtmp protocol. On Android, where FFmpeg has no TLS, an https URL is read through
// Go instead; it streams and seeks as on other platforms, but an https HLS
// playlist fails to open.
// WithNetworkBuffer reads an http(s) file through Go on every platform, as far
// ahead as it says.
//
// A stream with audio fails here when the audio device will not open or the
// stream cannot be converted to its format; see the package documentation.
// WithoutAudio leaves the sound out, and the device closed.
//
// Close the player when it is no longer needed; nothing else does. Taking it
// out of a window, or bellui destroying its renderer, leaves it playing
// (#1145).
func NewVideoPlayerURL(url string, opts ...Option) (*VideoPlayer, error) {
	o := buildOptions(opts)
	open := pipeline.NewPipelineURL
	if o.withoutAudio {
		open = pipeline.NewPipelineWithoutAudioURL
	}
	pipe, err := open(url, o.urlOptions()...)
	if err != nil {
		return nil, err
	}
	return newVideoPlayerFromPipeline(pipe, o)
}

// newVideoPlayerFromPipeline wires a widget around an already-built pipeline,
// shared by the reader and URL constructors.
//
// The constructors can be called on any goroutine, as opening a file over the
// network takes time. The widget is made on the main one.
func newVideoPlayerFromPipeline(pipe *pipeline.Pipeline, o *options) (vp *VideoPlayer, err error) {
	bellui.RunOnMain(func() { vp, err = buildVideoPlayer(pipe, o) })
	return vp, err
}

func buildVideoPlayer(pipe *pipeline.Pipeline, o *options) (*VideoPlayer, error) {
	vp := &VideoPlayer{
		pipe:    pipe,
		opts:    o,
		minSize: geo.NewSize(320, 240),
	}
	vp.loop.Store(o.loop)

	// Set initial video size as min size.
	if pipe.HasVideo() {
		w, h := pipe.VideoSize()
		if w > 0 && h > 0 {
			vp.minSize = geo.NewSize(float32(w), float32(h))
		}
	}

	// Video renders through a streaming raster; WriteFrame copies the pixels
	// synchronously, because the pipeline recycles each frame as soon as the
	// callback returns.
	vw, vh := pipe.VideoSize()
	vp.surface = newVideoSurface(vw, vh)

	// Wire up pipeline callbacks.
	pipe.SetOnFrame(vp.surface.WriteFrame)

	pipe.SetOnTime(func(current, total time.Duration) {
		if o.onTime != nil {
			o.onTime(current, total)
		}
	})

	pipe.SetOnEnd(func() {
		if vp.loop.Load() {
			// Off the pipeline's goroutine, which Stop waits for (#502; see
			// MediaPlayer).
			go vp.transport.restart(vp.pipe)
			return
		}
		if o.onEnd != nil {
			o.onEnd()
		}
	})

	pipe.SetOnError(func(err error) {
		if o.onError != nil {
			o.onError(err)
		}
	})

	pipe.SetOnSeek(o.onSeek)
	pipe.SetVolume(o.volume)

	vp.ExtendBaseWidget(vp)

	if o.autoPlay {
		vp.Play()
	}

	return vp, nil
}

// Play starts video playback.
func (vp *VideoPlayer) Play() {
	vp.transport.play(vp.pipe)
}

// Pause pauses video playback.
func (vp *VideoPlayer) Pause() {
	vp.transport.pause(vp.pipe)
}

// Stop stops playback and resets to the beginning.
func (vp *VideoPlayer) Stop() {
	vp.transport.stop(vp.pipe)
}

// Seek seeks to the given position.
func (vp *VideoPlayer) Seek(pos time.Duration) {
	vp.pipe.Seek(pos)
}

// SetVolume sets audio volume (0.0 to 1.0).
func (vp *VideoPlayer) SetVolume(v float64) {
	vp.pipe.SetVolume(v)
}

// Volume returns the current audio volume.
func (vp *VideoPlayer) Volume() float64 {
	return vp.pipe.Volume()
}

// Duration returns the total media duration.
func (vp *VideoPlayer) Duration() time.Duration {
	return vp.pipe.Duration()
}

// CurrentTime returns the current playback position: the one the listener
// hears, what has been handed to the sound device less the device's delay
// (OutputDelay). A highlight or a picture shown at it keeps time with what
// is heard, as closely as the platform reports that delay. Where the platform
// does not report that delay (Windows today) it is what has been handed to the
// device, ahead of the sound by the delay.
//
// A Bluetooth headset's own delay, the time it takes to decode what it
// receives and play it, reaches the platform only if the headset reports it,
// and some headsets do not. Then CurrentTime, and the picture paced on it, run
// ahead of the sound by that much: by about 440 ms, filmed, with one such
// headset on an Android phone (bellui#1718). SetExtraOutputDelay adds what is
// missing, from a value the user sets.
func (vp *VideoPlayer) CurrentTime() time.Duration {
	return vp.pipe.CurrentTime()
}

// OutputDelay is how far the sound lags what has been handed to the sound
// device: what the device has queued and not yet sounded, as the platform
// reports it. CurrentTime, and the picture paced on it, have already taken
// it off; it is here for callers that schedule against the device
// themselves, or show it. It is zero before the device starts and where the
// platform does not report it (Windows today). Over Bluetooth it is often
// 100 to 300 ms or more, and it varies by headset. It can fall short of the
// headset's real delay: see CurrentTime.
// It includes the delay SetExtraOutputDelay adds.
func (vp *VideoPlayer) OutputDelay() time.Duration {
	return vp.pipe.OutputDelay()
}

// IsPlaying returns true if playback is active.
func (vp *VideoPlayer) IsPlaying() bool {
	return vp.pipe.State() == pipeline.StatePlaying
}

// SetLoop enables or disables looping.
func (vp *VideoPlayer) SetLoop(loop bool) {
	vp.loop.Store(loop)
}

// Close releases all resources.
func (vp *VideoPlayer) Close() {
	vp.transport.close(vp.pipe)
}

// CreateRenderer returns the Bellui widget renderer.
func (vp *VideoPlayer) CreateRenderer() core.WidgetRenderer {
	return &videoRenderer{player: vp}
}

type videoRenderer struct {
	player *VideoPlayer
}

func (r *videoRenderer) Layout(size geo.Size) {
	r.player.surface.Resize(size)
}

func (r *videoRenderer) MinSize() geo.Size {
	return r.player.minSize
}

func (r *videoRenderer) Refresh() {
	r.player.surface.Refresh()
}

func (r *videoRenderer) Objects() []core.CanvasObject {
	return []core.CanvasObject{r.player.surface}
}

// Destroy does not close the player: bellui destroys and rebuilds the renderer
// of a widget it still shows, and a closed player stays stopped (#1145).
// Closing is the owner's call, VideoPlayer.Close, as for every mmedia widget.
func (r *videoRenderer) Destroy() {}
