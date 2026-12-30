package mmedia

import (
	"errors"
	"fmt"
	"time"

	"github.com/belluikit/bellui/x/mmedia/v2/internal/source"
)

// NetworkBuffer is how much of an http or https file is fetched ahead of what
// is being played. More rides out a longer gap in the network, and costs more
// data for a listener who skips on. mmedia does not look at what kind of
// network it is on. An app that wants a different buffer on a metered one
// passes it with [WithNetworkBuffer], and changes it with SetNetworkBuffer when
// the network does.
//
// The times are turned into bytes by the file's average bitrate. A file that
// does not say how long it plays, and a live stream, are fetched MaxBytes
// ahead. Before the length is known, and so at the open, it is the least there
// is: 256 KiB. That is also the least a buffer can be set to, since a
// connection holds that much unread whatever was asked for, and on Linux and
// Android up to twice that over HTTP/1.1.
//
// A zero field takes its default.
type NetworkBuffer struct {
	// Prefetch is how much is fetched before playback first starts: 15
	// seconds by default, or Ahead if that is less.
	Prefetch time.Duration

	// Ahead is how far ahead of playback is fetched once it has started, also
	// while it is paused: 90 seconds by default, which rides out a gap of about
	// 40 seconds in the network.
	Ahead time.Duration

	// MaxBytes is the most that is fetched ahead, however long the times are:
	// 4 MiB by default. It is also about the most memory it takes.
	MaxBytes int64
}

// WithNetworkBuffer fetches an http or https file as nb says, rather than as
// the platform's reader does. Without it, an https file on Android is fetched
// as the zero NetworkBuffer says, and everything else as FFmpeg does, which
// cannot be told to fetch more.
//
// So the option moves the file to the reader Android uses for https, Go's
// net/http, on every platform. It has the platform's own certificates and the
// proxy settings of http.DefaultTransport. From a server that ignores Range it
// reads a file forward, so one that says how long it plays only at its end has
// no duration there (Ogg Opus, MPEG-TS), and an MP4 with its index at the end
// is downloaded whole before it plays. HLS, and a stream the server gives no
// length for, such as a radio station, stay with FFmpeg, and nb does nothing
// for them; nor does it for a local file.
//
// It is for the URL constructors and [NewAudioPlaybackLayers], where it applies
// to every layer opened from a URL. A constructor with no URL to fetch refuses
// it with an error. The scrub preview ([WithScrubPreview]) is not fetched ahead.
func WithNetworkBuffer(nb NetworkBuffer) Option {
	return func(o *options) {
		o.networkBuffer = &nb
	}
}

// ErrNoNetworkBuffer reports SetNetworkBuffer on media that is not fetched
// through a NetworkBuffer: anything but an http(s) file opened with
// [WithNetworkBuffer], or on Android any https file.
var ErrNoNetworkBuffer = errors.New("mmedia: this media is not fetched through a NetworkBuffer (see WithNetworkBuffer)")

// refuseNetworkBuffer is the error of a constructor that fetches nothing. Nil
// when the option was not given.
func (o *options) refuseNetworkBuffer(constructor string) error {
	if o.networkBuffer == nil {
		return nil
	}
	return fmt.Errorf("mmedia: %s does not take WithNetworkBuffer; it is for the URL players", constructor)
}

// urlOptions is how the options say to open a URL.
func (o *options) urlOptions() []source.URLOption {
	if o.networkBuffer == nil {
		return nil
	}
	return []source.URLOption{source.WithBuffer(source.Buffer(*o.networkBuffer))}
}

// setNetworkBuffer is SetNetworkBuffer for every player.
func setNetworkBuffer(pipe interface{ SetBuffer(source.Buffer) bool }, nb NetworkBuffer) error {
	if !pipe.SetBuffer(source.Buffer(nb)) {
		return ErrNoNetworkBuffer
	}
	return nil
}

// SetNetworkBuffer changes how much is fetched ahead, while playing or not. Less
// than is already fetched takes nothing back; fetching waits until it has been
// played. It returns [ErrNoNetworkBuffer] when the media is not fetched through
// a NetworkBuffer. It is safe to call from any goroutine.
func (mp *MediaPlayer) SetNetworkBuffer(nb NetworkBuffer) error {
	return setNetworkBuffer(mp.pipe, nb)
}

// SetNetworkBuffer changes how much is fetched ahead; see
// [MediaPlayer.SetNetworkBuffer].
func (vp *VideoPlayer) SetNetworkBuffer(nb NetworkBuffer) error {
	return setNetworkBuffer(vp.pipe, nb)
}

// SetNetworkBuffer changes how much is fetched ahead, for every layer fetched
// through a NetworkBuffer; see [MediaPlayer.SetNetworkBuffer].
func (pb *AudioPlayback) SetNetworkBuffer(nb NetworkBuffer) error {
	return setNetworkBuffer(pb.pipe, nb)
}

// SetNetworkBuffer changes how much the playback shown fetches ahead; see
// [MediaPlayer.SetNetworkBuffer]. A detached widget has none.
func (ap *AudioPlayer) SetNetworkBuffer(nb NetworkBuffer) error {
	pb := ap.Playback()
	if pb == nil {
		return ErrNoNetworkBuffer
	}
	return pb.SetNetworkBuffer(nb)
}
