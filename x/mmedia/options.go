package mmedia

import (
	"fmt"
	"time"
)

// Option configures a player.
type Option func(*options)

type options struct {
	autoPlay bool
	loop     bool
	volume   float64
	onEnd    func()
	onError  func(error)
	onTime   func(current, total time.Duration)
	onSeek   func(from, to time.Duration)
	// captureOptions is forwarded to libavdevice when opening a capture device;
	// it has no meaning for file or url playback.
	captureOptions string
	// scrubPreview asks for a preview frame while the seek bar is hovered. It
	// needs a second decoder, so it is only honourable for a source FFmpeg can
	// reopen; see WithScrubPreview.
	scrubPreview bool
	// withoutAudio leaves the sound track out; see WithoutAudio.
	withoutAudio bool
	// networkBuffer is how far ahead a URL is fetched; see WithNetworkBuffer.
	networkBuffer *NetworkBuffer
}

// buildOptions applies the functional options over the defaults.
func buildOptions(opts []Option) *options {
	o := defaultOptions()
	for _, opt := range opts {
		opt(o)
	}
	return o
}

func defaultOptions() *options {
	return &options{
		volume: 1.0,
	}
}

// WithAutoPlay starts playback immediately after opening media.
func WithAutoPlay() Option {
	return func(o *options) {
		o.autoPlay = true
	}
}

// WithLoop enables looping playback.
//
// It has no effect on a capture player: a camera has no end to loop back from,
// and the end of a live stream is reported as an error rather than as completed
// playback.
func WithLoop() Option {
	return func(o *options) {
		o.loop = true
	}
}

// WithCaptureOptions forwards a comma-separated "key=value" list to libavdevice
// when opening a capture device, for example "framerate=30,pixel_format=nv12".
// The accepted keys are the device format's own, and differ per platform.
//
// Naming a framerate here also opts out of the fallback a zero-config open
// performs: the rate given is tried once and its failure is reported, rather
// than being quietly replaced by one the device happens to accept. Leave it out
// unless the device needs a specific rate.
//
// It is ignored by the file, reader and url constructors, which have no device to
// configure.
func WithCaptureOptions(deviceOptions string) Option {
	return func(o *options) {
		o.captureOptions = deviceOptions
	}
}

// WithScrubPreview shows the frame under the pointer while the seek bar is
// hovered, in a thumbnail floated above it.
//
// It needs a second decoder over the same media — the preview cannot share the
// playback one without moving the playback position — so the media has to be
// something FFmpeg can open twice. That means a path or a URL:
// NewMediaPlayerURL, NewVideoPlayerURL, or NewMediaPlayer handed an *os.File
// whose name is still reachable.
//
// Passing it to a constructor that cannot honour it is an error rather than a
// quiet no-op, so a caller finds out at the point of asking rather than by
// noticing nothing happens. A reader-backed player is the case: there is no
// second reader to give the preview decoder.
//
// A live source gets no preview either, but that is not an error — a camera has
// no timeline to preview along, the seek bar is disabled for the same reason,
// and a player can reasonably be written to handle both kinds of media.
//
// Nor does a URL whose server ignores requests for part of a file, which is
// not an error either, since nothing before the open can tell. There a seek
// reads the file forward, and back means downloading it again from its start,
// for every place the pointer rested on; FFmpeg's own seek showed pictures
// from the wrong place (#1695).
//
// The second decoder is opened lazily, on the first hover: a preview that is
// never used costs no file handle and, for a network URL, no connection.
func WithScrubPreview() Option {
	return func(o *options) {
		o.scrubPreview = true
	}
}

// WithoutAudio opens a video without its sound track (#1102). The audio is
// not converted, the audio device is not opened, and playback is paced by
// the video alone. A clip shown muted beside other sound plays this way
// without opening a second audio output, and plays where the device would
// not open. WithVolume(0) only silences the track: the device is still
// opened, and a player still fails when it will not open.
//
// It is for the video constructors: NewVideoPlayer, NewVideoPlayerURL,
// NewMediaPlayer and NewMediaPlayerURL. Media with no video stream then fails
// to open, since nothing would play. The audio and capture constructors
// refuse it with an error rather than ignoring it.
//
// FFmpeg still decodes the track's packets as it reads them; only the
// conversion and the output are left out.
func WithoutAudio() Option {
	return func(o *options) {
		o.withoutAudio = true
	}
}

// refuseWithoutAudio is the error of a constructor that cannot honour
// WithoutAudio: an audio player has nothing left to play without it, and a
// capture player does not support it. Nil when the option was not given.
func (o *options) refuseWithoutAudio(constructor string) error {
	if !o.withoutAudio {
		return nil
	}
	return fmt.Errorf("mmedia: %s does not take WithoutAudio; it is for the video players", constructor)
}

// WithVolume sets the initial playback volume (0.0 to 1.0).
func WithVolume(v float64) Option {
	return func(o *options) {
		o.volume = v
	}
}

// WithOnEnd sets a callback for when playback reaches the end of the media. It
// runs on a goroutine of the pipeline, so change widgets inside bellui.Do.
// A stream that stops on an error instead, such as a dropped network
// connection, goes to the WithOnError callback and does not call this one.
func WithOnEnd(f func()) Option {
	return func(o *options) {
		o.onEnd = f
	}
}

// WithOnError sets a callback for playback errors: a capture device that was
// lost, a file or stream that stopped on a read error before its end (a
// dropped network connection reads as an I/O error), or a seek that failed,
// such as one back into a stream the server cannot rewind. Playback stops, and
// the position stays where it stopped, not where a failed seek asked to go.
// The callback runs on a goroutine of the pipeline, so change widgets inside
// bellui.Do.
func WithOnError(f func(error)) Option {
	return func(o *options) {
		o.onError = f
	}
}

// WithOnTimeUpdate sets a callback for time updates. While playing it is
// called every 100 ms. Otherwise it is called once for each change: on Pause,
// with the position playback rests at; on Seek, in any state; and at the end,
// with the full duration. Nothing arrives while paused or after the end, so an
// update is a sign that the position moved or playback is running.
//
// It runs on a goroutine of the pipeline or on the one that called Pause or
// Seek, so change widgets inside bellui.Do.
func WithOnTimeUpdate(f func(current, total time.Duration)) Option {
	return func(o *options) {
		o.onTime = f
	}
}

// WithOnSeek sets a callback for seeks, with the position before the seek and
// the one it went to, clamped to the media. It is called once for every Seek,
// whoever made it: a drag or tap on the seek bar (once, on release) or the
// app's own call. It runs on the goroutine that called Seek, the main one for
// the seek bar, and before the WithOnTimeUpdate call that reports the new
// position, so an app can tell that update from playback.
//
// A seek is reported when it is asked for. One that then fails goes to the
// WithOnError callback, and playback stays where it was. Neither Stop's
// rewind nor a loop's restart is a seek, and a live source cannot seek.
func WithOnSeek(f func(from, to time.Duration)) Option {
	return func(o *options) {
		o.onSeek = f
	}
}

// WithDownmix asked for multichannel audio (5.1/7.1) to be downmixed to stereo.
//
// Deprecated: it has no effect. The audio device is stereo unless the app
// calls [SetAudioDeviceChannels], and every stream is converted to the
// device's channels, so surround is downmixed to stereo without this option
// (#707). An app that wants surround output calls SetAudioDeviceChannels
// before its first player.
func WithDownmix() Option {
	return func(*options) {}
}
