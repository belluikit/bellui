package mmedia

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/belluikit/bellui/x/mmedia/v2/internal/pipeline"
)

// AudioPlayback plays audio with no user interface. It needs no widget, window
// or app, so playback can outlive any screen that shows it: an app keeps the
// AudioPlayback and attaches an [AudioPlayer] to it with [NewAudioPlayerFor]
// whenever a screen wants transport controls (#881).
//
// Like AudioPlayer, it plays only a file's audio. The options are the players'
// own; WithOnEnd, WithOnError and WithOnTimeUpdate run on the pipeline's
// goroutines, so a callback that waits for Stop or Close deadlocks.
// WithOnSeek runs on the goroutine that called Seek.
type AudioPlayback struct {
	pipe *pipeline.Pipeline
	opts *options
	loop atomic.Bool

	transport transport // orders Play/Pause/Stop/Close against a loop restart (#527)

	mu    sync.Mutex
	views []*AudioPlayer // attached, told of every change

	layers []string // the names of a layered playback's layers, in order; nil otherwise
}

// NewAudioPlayback opens audio from an io.Reader for playback with no widget.
//
// It fails when the audio device will not open or the stream cannot be
// converted to its format; see the package documentation.
func NewAudioPlayback(r io.Reader, opts ...Option) (*AudioPlayback, error) {
	o := buildOptions(opts)
	if err := o.refuseWithoutAudio("NewAudioPlayback"); err != nil {
		return nil, err
	}
	if err := o.refuseNetworkBuffer("NewAudioPlayback"); err != nil {
		return nil, err
	}
	pipe, err := pipeline.NewAudioPipeline(r)
	if err != nil {
		return nil, err
	}
	return newAudioPlaybackFromPipeline(pipe, o), nil
}

// NewAudioPlaybackURL opens a file path or network URL for playback with no
// widget. What it can open is what [NewAudioPlayerURL] can.
func NewAudioPlaybackURL(url string, opts ...Option) (*AudioPlayback, error) {
	o := buildOptions(opts)
	if err := o.refuseWithoutAudio("NewAudioPlaybackURL"); err != nil {
		return nil, err
	}
	pipe, err := pipeline.NewAudioPipelineURL(url, o.urlOptions()...)
	if err != nil {
		return nil, err
	}
	return newAudioPlaybackFromPipeline(pipe, o), nil
}

// Layer is one file of a layered playback (NewAudioPlaybackLayers): a song's
// instrumental, say, or its vocal track.
type Layer struct {
	// Name is what SetLayerVolume calls the layer, and errors name it by. Each
	// layer's must be different, and not empty.
	Name string
	// URL is a file path or network URL, as NewAudioPlaybackURL takes, and
	// Reader the audio itself, as NewAudioPlayback takes. Give one of them.
	URL    string
	Reader io.Reader
	// Volume is the layer's volume, 0.0 to 1.0, as it starts. 0 is silent,
	// so a layer given none is not heard until SetLayerVolume.
	Volume float64
}

// NewAudioPlaybackLayers plays several files as one song, kept to the same
// sample, each at its own volume (#1544): a karaoke song's instrumental with
// its vocal track under it, at a level the listener changes as it plays.
//
// It is one playback in every other way. One position, Seek, Pause, end,
// Level and WithVolume cover every layer, and they come out of the device as
// one sound. The first layer is the song: the playback is as long as it, a
// shorter layer goes silent at its end, and a longer one is cut. A seek lands
// every layer on the same sample, whatever their encodings. A layer whose
// network read stalls holds the others, so they resume together. A layer that
// cannot be opened fails the call, and one that stops on an error stops the
// playback, through WithOnError, with the layer's name.
//
// Each layer's time starts at its own first sample. FFmpeg removes an MP3's
// encoder delay and an AAC's priming when the file says how long they are:
// LAME writes it in its header, and an MP4 (M4A) file in its edit list. Such
// files line up whatever their encoding: measured, an MP3 with a LAME header
// (CBR or VBR) and an M4A of the same audio start on the same sample. A file
// that does not say starts that much late: 25 ms for an MP3 with no LAME
// header, and 23 ms for raw AAC (.aac), measured at 44.1 kHz. Stems made by
// one encoder start alike, so they line up with each other either way.
//
// The layers are read and decoded together, so each costs what its own
// playback would. An http(s) layer is not seeked with the fast byte-position
// seek a CBR MP3 gets elsewhere, which stamps its frames up to a frame off,
// so a far seek in one reads through to the target. A layer read from a
// Reader whose Read blocks cannot be interrupted by Stop or Close.
func NewAudioPlaybackLayers(layers []Layer, opts ...Option) (*AudioPlayback, error) {
	if len(layers) == 0 {
		return nil, errors.New("mmedia: NewAudioPlaybackLayers needs a layer")
	}
	o := buildOptions(opts)
	if err := o.refuseWithoutAudio("NewAudioPlaybackLayers"); err != nil {
		return nil, err
	}
	inputs := make([]pipeline.LayerInput, len(layers))
	names := make([]string, len(layers))
	for i, l := range layers {
		switch {
		case l.Name == "":
			return nil, fmt.Errorf("mmedia: layer %d has no name", i)
		case slices.Contains(names[:i], l.Name):
			return nil, fmt.Errorf("mmedia: two layers are named %q", l.Name)
		case (l.URL == "") == (l.Reader == nil):
			return nil, fmt.Errorf("mmedia: layer %q needs a URL or a Reader, and not both", l.Name)
		}
		names[i] = l.Name
		inputs[i] = pipeline.LayerInput{Name: l.Name, URL: l.URL, Reader: l.Reader, Volume: l.Volume}
	}
	pipe, err := pipeline.NewLayeredAudioPipeline(inputs, o.urlOptions()...)
	if err != nil {
		return nil, err
	}
	pb := newAudioPlaybackFromPipeline(pipe, o)
	pb.layers = names
	return pb, nil
}

// SetLayerVolume sets the volume, 0.0 to 1.0, of the layer of a layered
// playback (NewAudioPlaybackLayers) called name. It can change as the song
// plays: the level moves over a few milliseconds, so it does not click, and
// takes effect once the device has played what its player already holds, 150
// to 300 ms (measured 160 to 190 ms on a Mac mini's speaker). The
// playback's own volume (SetVolume) applies on top. A name that is not one of
// the layers, or a playback that is not layered, is ignored.
func (pb *AudioPlayback) SetLayerVolume(name string, v float64) {
	if i := slices.Index(pb.layers, name); i >= 0 {
		pb.pipe.SetLayerVolume(i, v)
	}
}

// LayerVolume is the volume the layer called name is set to, or 0 when there
// is no such layer.
func (pb *AudioPlayback) LayerVolume(name string) float64 {
	if i := slices.Index(pb.layers, name); i >= 0 {
		return pb.pipe.LayerVolume(i)
	}
	return 0
}

func newAudioPlaybackFromPipeline(pipe *pipeline.Pipeline, o *options) *AudioPlayback {
	pb := &AudioPlayback{pipe: pipe, opts: o}
	pb.loop.Store(o.loop)

	pipe.SetOnTime(func(current, total time.Duration) {
		for _, v := range pb.attached() {
			v.showTime(pb, current, total)
		}
		if o.onTime != nil {
			o.onTime(current, total)
		}
	})

	pipe.SetOnEnd(func() {
		pb.showPlaying(false)
		if pb.loop.Load() {
			// Not on this goroutine: OnEnd runs on the pipeline's decode
			// goroutine, and Stop waits for it to finish (#502, #527).
			go func() {
				if pb.transport.restart(pb.pipe) {
					pb.showPlaying(true)
				}
			}()
			return
		}
		if o.onEnd != nil {
			o.onEnd()
		}
	})

	pipe.SetOnError(func(err error) {
		// Playback stopped, on a lost connection or a read error (#839).
		pb.showPlaying(false)
		if o.onError != nil {
			o.onError(err)
		}
	})

	pipe.SetOnSeek(o.onSeek)
	pipe.SetVolume(o.volume)

	if o.autoPlay {
		pb.Play()
	}
	return pb
}

// Play starts playback, or resumes it from a pause.
func (pb *AudioPlayback) Play() {
	pb.transport.play(pb.pipe)
	pb.showPlaying(true)
}

// Pause pauses playback.
func (pb *AudioPlayback) Pause() {
	pb.transport.pause(pb.pipe)
	pb.showPlaying(false)
}

// Stop stops playback and resets to the beginning.
func (pb *AudioPlayback) Stop() {
	pb.transport.stop(pb.pipe)
	pb.showStopped()
}

// Seek seeks to the given position.
func (pb *AudioPlayback) Seek(pos time.Duration) {
	pb.pipe.Seek(pos)
}

// SetVolume sets audio volume (0.0 to 1.0).
func (pb *AudioPlayback) SetVolume(v float64) {
	pb.pipe.SetVolume(v)
	for _, view := range pb.attached() {
		view.showVolume(pb, v)
	}
}

// Volume returns the current audio volume.
func (pb *AudioPlayback) Volume() float64 {
	return pb.pipe.Volume()
}

// Duration returns the total media duration, or 0 for a live stream.
func (pb *AudioPlayback) Duration() time.Duration {
	return pb.pipe.Duration()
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
// and some headsets do not. Then CurrentTime, and anything shown at it, run
// ahead of the sound by that much: by about 440 ms, filmed, with one such
// headset on an Android phone (bellui#1718). SetExtraOutputDelay adds what is
// missing, from a value the user sets.
func (pb *AudioPlayback) CurrentTime() time.Duration {
	return pb.pipe.CurrentTime()
}

// OutputDelay is how far the sound lags what has been handed to the sound
// device: what the device has queued and not yet sounded, as the platform
// reports it. CurrentTime has already taken it off; it is here for callers
// that schedule against the device themselves, or show it. It is zero before
// the device starts and where the platform does not report it (Windows
// today). Over Bluetooth it is often 100 to 300 ms or more, and it varies by
// headset. It can fall short of the headset's real delay: see CurrentTime.
// It includes the delay SetExtraOutputDelay adds.
func (pb *AudioPlayback) OutputDelay() time.Duration {
	return pb.pipe.OutputDelay()
}

// Level is how loud the playback is right now: the RMS, 0 to 1, of the 20 ms
// of audio being heard, with the volume applied. It is 0 while paused or
// stopped. It is a pull API, cheap enough to call once a frame, for a
// visualizer or an animation that follows the music (belluikit/player#258).
func (pb *AudioPlayback) Level() float32 {
	return pb.pipe.Level()
}

// IsPlaying returns true if playback is active.
func (pb *AudioPlayback) IsPlaying() bool {
	return pb.pipe.State() == pipeline.StatePlaying
}

// SetLoop enables or disables looping.
func (pb *AudioPlayback) SetLoop(loop bool) {
	pb.loop.Store(loop)
}

// Close stops playback and releases the decoder. Attached views stay attached
// and show it stopped.
func (pb *AudioPlayback) Close() {
	pb.transport.close(pb.pipe)
	pb.showStopped()
}

func (pb *AudioPlayback) attach(v *AudioPlayer) {
	pb.mu.Lock()
	defer pb.mu.Unlock()
	pb.views = append(pb.views, v)
}

func (pb *AudioPlayback) detach(v *AudioPlayer) {
	pb.mu.Lock()
	defer pb.mu.Unlock()
	pb.views = slices.DeleteFunc(pb.views, func(w *AudioPlayer) bool { return w == v })
}

// attached returns the views to tell of a change. It is a copy, so a view can
// attach or detach while one is being told.
func (pb *AudioPlayback) attached() []*AudioPlayer {
	pb.mu.Lock()
	defer pb.mu.Unlock()
	return slices.Clone(pb.views)
}

func (pb *AudioPlayback) showPlaying(playing bool) {
	for _, v := range pb.attached() {
		v.showPlaying(pb, playing)
	}
}

func (pb *AudioPlayback) showStopped() {
	for _, v := range pb.attached() {
		v.showStopped(pb)
	}
}
