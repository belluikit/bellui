package source

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/belluikit/goffmpeg"
)

// FFmpegSource decodes any container/codec supported by the bundled FFmpeg
// libraries through goffmpeg's unified decoder bridge. Video and audio are
// demuxed and PTS-synchronized by the bridge; Decode drains frames up to the
// elapsed playback position.
type FFmpegSource struct {
	dec      goffmpeg.IDecoder
	vInfo    goffmpeg.VideoInfo
	aInfo    goffmpeg.AudioInfo
	hasVideo bool
	hasAudio bool

	// live marks an open-ended capture device, which has no duration, no
	// timeline to seek within, and no end it is supposed to reach.
	live bool
	// reopen reacquires a released capture device. Set only for a live source;
	// see Rewind for why a device is released rather than held.
	reopen func() (goffmpeg.IDecoder, error)
	// err records why the source stopped, for ErrorSource.
	err error
	// broken is how many packets in a row have been skipped; see skipBroken.
	broken int
	// stalledSince is when a live capture last started producing nothing; zero
	// while it is healthy. See tolerateStall.
	stalledSince time.Time
	// ptsOrigin is the first presentation timestamp seen from a live capture,
	// subtracted from the rest. See presentationTime.
	ptsOrigin time.Duration
	ptsBased  bool

	// wantChannels and wantRate are the audio format the pipeline asked for
	// through SetAudioChannels and SetAudioSampleRate; 0 is the stream's own.
	// They are kept because the decoder forgets them: a reacquired device opens
	// at its own format (see acquire), and a seek leaves swresample holding
	// audio from before it (see Seek).
	wantChannels int
	wantRate     int

	videoCallback VideoCallback
	audioCallback AudioCallback
	ended         bool

	// ahead is how far ahead a source opened by URL is fetched, when it is read
	// through Go (readerDecoder); nil otherwise.
	ahead *readAhead

	// url is what a source opened by URL was opened from, for asking the
	// server why a stream stopped early (truncatedErr); "" otherwise.
	url string

	// open opens the source again, for a source opened by URL; nil for a
	// reader or a device. Interrupt leaves the decoder good only for closing,
	// so only a source that can be reopened can be interrupted (#884).
	open func() (goffmpeg.IDecoder, error)
	// decMu orders Interrupt, which runs on whichever goroutine is stopping
	// the pipeline, against the decode goroutine replacing dec. It guards
	// writes to dec and every access to interrupts; the decode goroutine reads
	// dec without it, as the only writer besides Close.
	decMu sync.Mutex
	// interrupts counts Interrupt calls, so a reopen can tell whether another
	// came in while it was opening.
	interrupts uint64
	// interrupted is set by Interrupt and cleared by the reopen it calls for.
	interrupted atomic.Bool

	// fastOpen opens an http(s) URL again with fast seek, for a CBR MP3; nil
	// for anything else. seekChecked is set once the first seek has asked the
	// server how to seek (chooseSeek, #1098), and forwardOnly when its answer
	// was that it ignores Range, so seeks read forward (readForward, #1689).
	// stopSniff ends that check's requests, for Interrupt; it is guarded by
	// decMu.
	fastOpen    func() (goffmpeg.IDecoder, error)
	seekChecked bool
	forwardOnly bool
	// sized is set for a URL whose server says how long it is, so it is a file
	// even with no duration, as an Ogg one has where Range is ignored (#1691).
	sized     bool
	stopSniff context.CancelFunc
	// kind is what the server said as the URL was opened through FFmpeg's
	// http, for chooseSeek; nil when it was not asked (urlOpen.kind).
	kind *seekKind
	// noRange is set for a URL whose server was seen to ignore Range at the
	// open, and fragmented for a fragmented MP4, with whole what its index says
	// the whole file lasts: FFmpeg has only the first fragment's duration there
	// (#1694).
	noRange    bool
	fragmented bool
	whole      time.Duration

	// place puts the audio on the target's sample after a seek (#1560), and
	// seeked is what of it a Seek decoded, for the next Decode to deliver:
	// the pipeline drops audio delivered while a seek is in flight.
	place  audioPlace
	seeked []byte
}

// NewFFmpegSource decodes from r. Container and codec are probed by
// libavformat, so no format detection is needed up front. A reader that also
// implements io.Seeker gets working Seek and an accurate Duration; a plain
// stream is forward-only.
func NewFFmpegSource(r io.Reader) (*FFmpegSource, error) {
	dec, err := goffmpeg.OpenReader(r)
	if err != nil {
		return nil, err
	}
	return newFFmpegSource(dec), nil
}

// NewFFmpegSourceURL decodes from a file path or network URL, letting
// libavformat own the I/O rather than reading through Go. An http(s) URL
// reconnects on its own; see urlOpen.open. On Android an https URL is read through
// Go instead, since its FFmpeg has no TLS; see httpsInGo. WithBuffer has an
// http(s) file read through Go everywhere.
func NewFFmpegSourceURL(url string, opts ...URLOption) (*FFmpegSource, error) {
	var o urlOptions
	for _, opt := range opts {
		opt(&o)
	}
	var b Buffer
	if o.buffer != nil {
		b = *o.buffer
	}
	how := &urlOpen{url: url, ahead: newReadAhead(b), buffered: o.buffer != nil}
	dec, err := how.open()
	if err != nil {
		return nil, err
	}
	s := newFFmpegSource(dec)
	s.url = url
	s.kind = how.kind
	if d, ok := dec.(*readerDecoder); ok {
		s.ahead = how.ahead
		s.sized = !d.r.unsized()
		s.noRange = d.r.ignoresRange()
		s.fragmented, s.whole = d.r.fragments()
	} else {
		// FFmpeg's own, such as a playlist: not asked of Go again.
		how.buffered = false
		s.sized = how.file
		if k := how.kind; k != nil {
			s.noRange = k.forwardOnly
			s.fragmented, s.whole = k.fragmented, k.whole
		}
	}
	s.open = how.open
	if isHTTP(url) {
		fast := *how
		fast.extra = fastSeekOptions
		s.fastOpen = fast.open
	}
	return s, nil
}

// URLOption changes how NewFFmpegSourceURL opens a URL.
type URLOption func(*urlOptions)

type urlOptions struct {
	buffer *Buffer
}

// WithBuffer reads an http(s) file through Go on every platform, fetched ahead
// as b says, which FFmpeg's own http has no way to do. A URL the reader cannot
// carry stays with FFmpeg: a playlist, whose segments FFmpeg fetches, and a
// stream the server gives no length for. So does anything that is not http(s).
func WithBuffer(b Buffer) URLOption {
	return func(o *urlOptions) { o.buffer = &b }
}

// SetBuffer implements Buffered.
func (s *FFmpegSource) SetBuffer(b Buffer) bool {
	if s.ahead == nil {
		return false
	}
	s.ahead.set(b)
	return true
}

// PlaybackStarted implements Buffered.
func (s *FFmpegSource) PlaybackStarted() {
	if s.ahead != nil {
		s.ahead.start()
	}
}

func isHTTP(url string) bool {
	lower := strings.ToLower(url)
	return strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://")
}

// httpOptions make FFmpeg ride out a network that drops or stalls (#839).
// reconnect picks a dropped connection up again from the byte it stopped at,
// and rw_timeout (in microseconds) turns a server that goes silent without
// closing into a drop, which would otherwise block the read forever. A server
// that stays gone still fails, within a few seconds (reconnect_delay_max), and
// the pipeline reports it through OnError.
//
// Measured on an MP3 over HTTP: a drop and a 5 s stall both played on to the
// end; without these, a drop ended playback and a stall hung it. HLS did no
// better and no worse with them.
const httpOptions = "reconnect=1,reconnect_delay_max=2,rw_timeout=5000000"

// liveHTTPOptions add reconnect_streamed, which reconnects a stream the server
// cannot seek in. That is right for a live stream: a dropped one with it ends
// in OnError, and without it in a clean end, as if the station had finished.
// It is wrong for a file from a server that ignores Range. The reconnect asks
// for the rest, the server answers 200 from byte 0, and FFmpeg plays the
// file's start as the continuation, with no error (#868). Measured on a 180 s
// MP3 cut at byte 200000 and seeked to 177 s: decoding ran on to 192.5 s.
const liveHTTPOptions = httpOptions + ",reconnect_streamed=1"

// openURL opens url as urlOpen.open does.
func openURL(url string) (goffmpeg.IDecoder, error) {
	return (&urlOpen{url: url}).open()
}

// urlOpen is a way to open a URL.
type urlOpen struct {
	url   string
	extra string // options for the demuxer of an http(s) URL, such as fastSeekOptions
	// ahead is how far the Go reader reads ahead; nil for as little as it can,
	// which is what a scrub preview's seeks want.
	ahead *readAhead
	// buffered reads an http(s) file through Go even where FFmpeg can (WithBuffer).
	buffered bool
	// file is set by an open through FFmpeg that found no duration, where the
	// server says how long the file is.
	file bool
	// kind is what the server said at the first open through FFmpeg's http,
	// for the opens after it and the first seek; nil before that, and for a
	// URL read through Go, whose reader says it.
	kind *seekKind
}

// open opens the URL, with httpOptions for an http(s) URL. A purego
// libgoffmpeg too old for per-open options gets a plain open rather than none.
//
// FFmpeg reports nothing about the server, so the server is asked about the
// file while FFmpeg opens it (sniffSeek): a request more, and no wait. The
// first seek, which used to ask, is given the answer. It tells a live stream
// from a file: a stream with no duration and no length is opened again with
// liveHTTPOptions. A file has no duration where FFmpeg finds it by looking at
// the end, as an Ogg one's, and the server ignores Range (#1691). A server
// that sends no length for a file whose duration FFmpeg can still read (a VBR
// MP3's Xing header) is taken for a file, and a drop there ends cleanly, as
// every live stream's did without reconnect_streamed. It also tells an MP4
// FFmpeg cannot play where the server ignores Range, which is opened through
// Go instead (seekKind.throughGo, #1694).
func (u *urlOpen) open() (goffmpeg.IDecoder, error) {
	lower := strings.ToLower(u.url)
	if httpsInGo && strings.HasPrefix(lower, "https://") {
		return openHTTPSInGo(u.url, u.extra, u.ahead)
	}
	if !isHTTP(u.url) {
		return goffmpeg.Open(u.url)
	}
	if u.buffered {
		dec, err := u.openBuffered()
		if dec != nil || err != nil {
			return dec, err
		}
	}
	if u.kind != nil && u.kind.throughGo() {
		return u.openThroughGo()
	}
	answer := u.ask()
	opts := httpOptions
	if u.extra != "" {
		opts += "," + u.extra
	}
	dec, err := goffmpeg.OpenWithOptions(u.url, opts)
	if errors.Is(err, goffmpeg.ErrOpenOptionsUnavailable) {
		answer(false)
		return goffmpeg.Open(u.url)
	}
	if err != nil {
		answer(false)
		return nil, err
	}
	kind := answer(true)
	if kind.throughGo() {
		dec.Close()
		return u.openThroughGo()
	}
	if u.file || dec.Duration() > 0 {
		return dec, nil
	}
	dec.Close()
	if u.file = kind.sized; !u.file {
		return goffmpeg.OpenWithOptions(u.url, liveHTTPOptions)
	}
	return goffmpeg.OpenWithOptions(u.url, opts)
}

// ask asks the server about the file (sniffSeek) while FFmpeg opens it, unless
// an open before this one did. What it returns waits for the answer, keeps it
// in kind and returns it; given false, it gives up on it and returns nothing.
func (u *urlOpen) ask() func(wait bool) seekKind {
	if u.kind != nil {
		return func(bool) seekKind { return *u.kind }
	}
	ctx, cancel := context.WithTimeout(context.Background(), httpReadTimeout)
	asked := make(chan seekKind, 1)
	go func() { asked <- sniffSeek(ctx, client(), u.url) }()
	return func(wait bool) seekKind {
		defer cancel()
		if !wait {
			return seekKind{}
		}
		kind := <-asked
		u.kind = &kind
		return kind
	}
}

// openThroughGo opens an MP4 that FFmpeg's http cannot play through the Go
// reader (seekKind.throughGo). That reads the file again from its start, and
// once more from where its media starts.
func (u *urlOpen) openThroughGo() (goffmpeg.IDecoder, error) {
	r, err := newHTTPReader(u.url, u.ahead)
	if err == nil {
		var dec goffmpeg.IDecoder
		if dec, err = openReaderDecoder(r, u.extra); err == nil {
			return dec, nil
		}
	}
	return nil, fmt.Errorf("mmedia: %s cannot be played from its server, which ignores requests for part of a file: "+
		"it is an MP4 with its index after its media, and reading it through Go failed: %w", redactURL(u.url), err)
}

// openBuffered opens the URL through Go where FFmpeg could open it too, or
// returns nil and no error for one that is FFmpeg's to open: a playlist, or a
// stream with no length.
func (u *urlOpen) openBuffered() (goffmpeg.IDecoder, error) {
	r, err := newHTTPReader(u.url, u.ahead)
	if errors.Is(err, errHLSOverReader) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if r.unsized() {
		r.Close()
		return nil, nil
	}
	return openReaderDecoder(r, u.extra)
}

func newFFmpegSource(dec goffmpeg.IDecoder) *FFmpegSource {
	s := &FFmpegSource{
		dec:   dec,
		vInfo: dec.VideoInfo(),
		aInfo: dec.AudioInfo(),
	}
	// Stream, not the size: a capture device can open at 0x0 and take its
	// size from the first frame, which the bridge then reports (#1165).
	s.hasVideo = s.vInfo.Stream
	s.hasAudio = s.aInfo.SampleRate > 0
	s.place.fromStart = true
	return s
}

func (s *FFmpegSource) HasVideo() bool { return s.hasVideo }
func (s *FFmpegSource) HasAudio() bool { return s.hasAudio }
func (s *FFmpegSource) VideoSize() (int, int) {
	if !s.hasVideo {
		return 0, 0
	}
	return s.vInfo.Width, s.vInfo.Height
}

// IsLive implements LiveSource. A device source answers true; a file or stream
// opened by url or reader answers false.
func (s *FFmpegSource) IsLive() bool { return s.live }

// Err implements ErrorSource, reporting why the source stopped producing media.
func (s *FFmpegSource) Err() error { return s.err }

func (s *FFmpegSource) Duration() time.Duration {
	// A capture device has no duration, and after Rewind released it there is no
	// decoder to ask. Both answer zero, which is also the signal the transport
	// controls key their live presentation off.
	if s.live || s.dec == nil {
		return 0
	}
	// A fragmented MP4 from a server that ignores Range: FFmpeg's duration is
	// its first fragment's. A seek bar that long is worse than none, which a
	// file whose index does not say how long it is gets (#1694).
	if s.noRange && s.fragmented {
		return s.whole
	}
	return time.Duration(s.dec.Duration() * float64(time.Second))
}

// IgnoresRange is true for a URL whose server sends the whole file whatever
// part is asked for, as seen at the open.
func (s *FFmpegSource) IgnoresRange() bool { return s.noRange }

func (s *FFmpegSource) Framerate() float64 {
	if s.vInfo.Framerate > 0 {
		return s.vInfo.Framerate
	}
	return 30.0
}

func (s *FFmpegSource) SampleRate() int {
	if s.aInfo.SampleRate > 0 {
		return s.aInfo.SampleRate
	}
	return 44100
}

func (s *FFmpegSource) Channels() int {
	if s.aInfo.Channels > 0 {
		return s.aInfo.Channels
	}
	return 2
}

func (s *FFmpegSource) SetVideoCallback(f VideoCallback) { s.videoCallback = f }
func (s *FFmpegSource) SetAudioCallback(f AudioCallback) { s.audioCallback = f }

// SetAudioChannels reconfigures the decoder's resampler. swresample performs
// the mix, so a 5.1 source folded to stereo gets proper downmix coefficients
// rather than dropped channels.
func (s *FFmpegSource) SetAudioChannels(n int) error {
	if !s.hasAudio {
		return nil
	}
	s.wantChannels = n
	if s.dec == nil {
		return nil // a released device; acquire applies it on reopening
	}
	if err := s.dec.SetAudioChannels(n); err != nil {
		return err
	}
	s.aInfo = s.dec.AudioInfo()
	return nil
}

// SetAudioSampleRate has the decoder's swresample convert the rate too, so
// the audio device, fixed at one rate for the process, can play any stream.
func (s *FFmpegSource) SetAudioSampleRate(rate int) error {
	if !s.hasAudio {
		return nil
	}
	s.wantRate = rate
	if s.dec == nil {
		return nil // a released device; acquire applies it on reopening
	}
	if err := s.dec.SetAudioSampleRate(rate); err != nil {
		return err
	}
	s.aInfo = s.dec.AudioInfo()
	return nil
}

// IgnoreVideo makes the source audio-only: it reports no video, and Decode
// skips video packets. For a player with no picture, so that a video stream
// never paces its audio (#850). A song's embedded cover art is no longer one:
// goffmpeg skips it since v0.6.1. Call it before the source is handed to a
// pipeline.
func (s *FFmpegSource) IgnoreVideo() {
	s.hasVideo = false
	s.vInfo = goffmpeg.VideoInfo{}
	s.videoCallback = nil
}

// IgnoreAudio makes the source video-only: it reports no audio, and Decode
// skips audio packets without converting them, so a pipeline built on it
// opens no audio device and its clock runs on the video (#1102). For a video
// shown muted beside other sound. Call it before the source is handed to a
// pipeline.
func (s *FFmpegSource) IgnoreAudio() {
	s.hasAudio = false
	s.aInfo = goffmpeg.AudioInfo{}
	s.audioCallback = nil
}

// Decode decodes one unit of media per call: for video streams it decodes
// up to the next video frame (dispatching any interleaved audio along the
// way); for audio-only streams it decodes one audio packet. The pipeline's
// decode-ahead loop provides pacing through frame-queue and audio-buffer
// back-pressure, so the elapsed argument is ignored.
func (s *FFmpegSource) Decode(_ time.Duration) {
	// What the last Seek decoded from its target goes first. A video file
	// goes on to its next frame in the same call, so a Decode after a seek
	// still brings a picture, as a paused seek's needs (showPausedSeek).
	if len(s.seeked) > 0 && !s.interrupted.Load() {
		data := s.seeked
		s.seeked = nil
		if s.audioCallback != nil {
			s.audioCallback(data)
		}
		if !s.hasVideo {
			return // audio-only: that was the unit
		}
	}
	// An interrupted source is nowhere in particular until a Seek or Rewind
	// reopens it; see Interrupt.
	if s.ended || s.interrupted.Load() {
		return
	}
	if !s.acquire() {
		return
	}

	for {
		mt, err := s.dec.Next()
		if err != nil {
			if s.interrupted.Load() {
				return // asked to stop, not a failure
			}
			if s.live && s.tolerateStall(err) {
				return
			}
			if s.skipBroken() {
				continue
			}
			s.err = s.readErr(err)
			s.ended = true
			return
		}
		// A successful read clears any stall in progress, so a device that
		// hiccups and recovers does not carry an error forward.
		s.stalledSince = time.Time{}
		s.err = nil
		s.broken = 0

		switch mt {
		case goffmpeg.MediaTypeVideo:
			if !s.hasVideo {
				continue // IgnoreVideo
			}
			if s.vInfo.Width <= 0 || s.vInfo.Height <= 0 {
				// A stream that opened with no size has the first frame's
				// now: the bridge adopts it, and GetRGBA converts at it
				// (#1165).
				s.vInfo = s.dec.VideoInfo()
			}
			if s.videoCallback != nil {
				// Converted into the callback's buffer, not one of ours: the
				// pipeline reads it straight into a pool frame (#431). The
				// bridge converts only at the size it opened with, so that is
				// the frame's size. Position is the decoded frame's own PTS,
				// set by the bridge from best_effort_timestamp.
				s.videoCallback(VideoFrame{
					Width:  s.vInfo.Width,
					Height: s.vInfo.Height,
					PTS:    s.presentationTime(s.dec.Position()),
					Read:   s.dec.GetRGBA,
				})
			}
			return // one video frame per call
		case goffmpeg.MediaTypeAudio:
			if !s.hasAudio {
				continue // IgnoreAudio
			}
			// Converted even with no one to hand it to, so what is decoded
			// from the start calibrates the seeks (audioFrame).
			if data := s.audioFrame(); len(data) > 0 && s.audioCallback != nil {
				s.audioCallback(data)
			}
			if !s.hasVideo {
				return // audio-only: one packet per call
			}
		case goffmpeg.MediaTypeNone:
			// End of stream.
			s.ended = true
			return
		}
	}
}

// presentationTime converts a decoder position into the presentation timestamp
// the pipeline paces against, rebasing a live capture onto zero.
//
// A capture device stamps frames with absolute host time rather than from the
// start of a stream: a macOS camera reports around 4365842s — the machine's
// uptime, some 50 days — for its very first frame, with correct 16ms deltas after
// it. The pipeline holds each frame until its timestamp comes due on a clock that
// starts at zero, so passing those through stalls display for as long as the
// machine has been up: frames decode until the queue fills and then nothing is
// ever shown. Measured with hack/captureprobe -raw.
//
// Rebasing on the first frame keeps the inter-frame deltas, which is what the A/V
// sync actually needs, while starting where the clock does. The origin is retaken
// after a release, since a reacquired device resumes from absolute time while the
// pipeline clock has been reset.
func (s *FFmpegSource) presentationTime(pos float64) time.Duration {
	pts := time.Duration(pos * float64(time.Second))
	if !s.live {
		return pts
	}
	if !s.ptsBased {
		s.ptsOrigin = pts
		s.ptsBased = true
	}
	return pts - s.ptsOrigin
}

// liveStallTimeout is how long a live capture may produce nothing before the
// source is declared ended. Long enough to cover a slow camera starting up —
// avfoundation in particular takes a moment — and short enough that a device
// which really has gone away is reported rather than waited on forever.
const liveStallTimeout = 5 * time.Second

// liveRetryPause keeps a stalled live source from spinning the decode-ahead loop
// at full speed on a device that simply has no frame ready yet.
const liveRetryPause = 5 * time.Millisecond

// tolerateStall decides whether a failed read from a live capture is a hiccup or
// the end of it, reporting true to retry.
//
// A non-blocking capture device reports "no packet available yet" as an ordinary
// read error: av_read_frame returns EAGAIN. For a file that would mean the stream
// is over, but for a camera it means only that the next frame has not arrived.
// Treating the first one as terminal ends capture within milliseconds of starting
// it — measured on macOS/avfoundation, which stalls after about two frames.
//
// The bridge already retries EAGAIN from avcodec_receive_frame but not from
// av_read_frame, and goffmpeg surfaces the result as an opaque "decoder error:
// <n>" with no sentinel to match on, so there is nothing reliable to test for
// here. Rather than parse that text, every live read failure is treated as
// retryable and time decides: a camera that has produced nothing for
// liveStallTimeout is genuinely gone, which is what the pipeline reports through
// ErrCaptureStopped.
func (s *FFmpegSource) tolerateStall(err error) bool {
	now := time.Now()
	if s.stalledSince.IsZero() {
		s.stalledSince = now
	}
	if now.Sub(s.stalledSince) >= liveStallTimeout {
		return false
	}
	s.err = err
	time.Sleep(liveRetryPause)
	return true
}

// maxBroken is how many packets in a row skipBroken skips: a second or two of
// audio, and more than a decoder needs to find its place again.
const maxBroken = 64

// skipBroken reports whether a packet the decoder refused is to be skipped: one
// of a live stream picked up after a drop, whose join can be in the middle of a
// frame (#1682). The decoder goes on with the next packet.
func (s *FFmpegSource) skipBroken() bool {
	d, ok := s.dec.(*readerDecoder)
	if !ok || !d.r.brokenJoin() || s.broken == maxBroken {
		return false
	}
	s.broken++
	return true
}

// acquire makes sure there is a decoder to read from, reacquiring a capture
// device that Rewind released. It reports whether decoding can proceed; a
// failure to reacquire is terminal and is recorded for ErrorSource, since the
// pipeline surfaces it as a lost device rather than as an end of stream.
func (s *FFmpegSource) acquire() bool {
	if s.dec != nil {
		return true
	}
	if s.reopen == nil {
		s.ended = true
		return false
	}
	dec, err := s.reopen()
	if err != nil {
		s.err = err
		s.ended = true
		return false
	}
	// A reopened decoder emits the device's own rate and layout. The pipeline
	// asked for the audio device's format once, when it adopted this source, and
	// the audio device cannot follow the decoder back: its format is fixed for
	// the process. Without this, a 44.1 kHz mono microphone stopped and played
	// again wrote mono 44.1 kHz into a 48 kHz stereo device, garbled and fast.
	if err := applyAudioFormat(dec, s.wantChannels, s.wantRate); err != nil {
		dec.Close()
		s.err = err
		s.ended = true
		return false
	}
	s.dec = dec
	// A reacquired device is not required to come back with the geometry it had.
	// Refresh what the decoder reports so frames are allocated at the size it is
	// actually producing; the streaming raster handles a size change by dropping
	// its texture, and hasVideo/hasAudio stay as first negotiated because the
	// pipeline was assembled around them.
	s.vInfo, s.aInfo = dec.VideoInfo(), dec.AudioInfo()
	return true
}

// applyAudioFormat asks dec for the channels and rate a pipeline asked of the
// source (0: the stream's own). A decoder with no audio stream is left alone.
func applyAudioFormat(dec goffmpeg.IDecoder, channels, rate int) error {
	if dec.AudioInfo().SampleRate <= 0 {
		return nil
	}
	if channels != 0 {
		if err := dec.SetAudioChannels(channels); err != nil {
			return err
		}
	}
	if rate != 0 {
		return dec.SetAudioSampleRate(rate)
	}
	return nil
}

// release closes the current decoder but leaves the source usable: the next
// Decode reacquires it through acquire.
func (s *FFmpegSource) release() {
	if s.dec != nil {
		s.dec.Close()
		s.dec = nil
	}
	s.ended = false
	s.err = nil
	s.stalledSince = time.Time{}
	// A reacquired device resumes stamping from absolute time while the pipeline
	// clock restarts at zero, so the rebase origin has to be taken again.
	s.ptsBased = false
}

// Seek moves to the given position. A live capture has no timeline to move
// within — av_seek_frame on a device is undefined rather than merely wasteful —
// so this is a no-op for one. The transport controls disable the seek bar for a
// live source as well; this is the floor under that.
func (s *FFmpegSource) Seek(pos time.Duration) {
	s.seek(pos)
}

// The audio starts on the target's sample (audioPlace): the stream is moved
// to before pos, and what it decodes is trimmed to pos. The first Decode after
// it delivers that.
func (s *FFmpegSource) seek(pos time.Duration) {
	if s.live {
		return
	}
	if s.ahead != nil {
		s.ahead.seek(true)
		defer s.ahead.seek(false)
	}
	if !s.reopenIfInterrupted() {
		return
	}
	if s.dec == nil {
		return
	}
	// Calibrated before the fast-seek reopen, on the decoder that has read
	// only the start: k is the stream's, so it holds for the new one, and
	// that one seeks from where it opened.
	exact := s.hasAudio
	if exact && !s.calibrate() {
		return
	}
	if !s.chooseSeek() {
		return
	}
	s.seeked = nil
	from := pos
	if exact {
		from = max(0, pos-s.place.lead(s.hasVideo))
	}
	var err error
	if s.forwardOnly {
		var ok bool
		if ok, err = s.readForward(from); !ok {
			return
		}
	} else {
		err = s.dec.Seek(from.Seconds())
	}
	if err != nil {
		if s.interrupted.Load() {
			return // asked to stop, not a failure; the next Seek reopens
		}
		// Playing on from where it was let the caller believe the seek had
		// landed (#869). The source stops instead, and the pipeline reports
		// why through OnError.
		s.err = seekError(pos, s.url, s.readErr(err))
		s.ended = true
		return
	}
	s.ended = false
	s.err = nil

	// A rate conversion holds a few frames of filter delay, which seeking the
	// demuxer does not flush: the first audio after the seek would start with
	// audio from before it, a click at every seek and every loop. Rebuilding the
	// resampler discards what it buffered (goffmpeg's decoder_set_audio_channels).
	// Should the rebuild fail, goffmpeg restores a working resampler, so the cost
	// is only the stale frames this avoids.
	if s.hasAudio && s.wantRate != 0 {
		_ = s.dec.SetAudioSampleRate(s.wantRate)
	}
	s.place.fromStart = false
	if exact {
		s.place.start(int64(math.Round(pos.Seconds() * float64(s.aInfo.SampleRate))))
	}

	// av_seek_frame lands on the keyframe at or before from (which can be
	// several seconds earlier depending on the GOP size). Decode until the
	// stream reaches the requested position so the next Decode call delivers
	// frames from the seek target onward: video frames before it are
	// dropped, and audio is placed and trimmed to it, and kept for the next
	// Decode. Position() is only meaningful after a decode, so always decode
	// at least once.
	target := pos.Seconds()
	for {
		mt, err := s.dec.Next()
		if s.interrupted.Load() {
			return
		}
		if err != nil || mt == goffmpeg.MediaTypeNone {
			// Recorded as Decode does, so a seek into a dropped stream is
			// reported as the error it is, not as an end (#839).
			s.err = s.readErr(err)
			s.ended = true
			return
		}
		if mt == goffmpeg.MediaTypeAudio && exact {
			s.seeked = append(s.seeked, s.audioFrame()...)
		}
		if s.dec.Position() >= target {
			return
		}
	}
}

// frameBytes is one sample frame of the audio as it comes out.
func (s *FFmpegSource) frameBytes() int { return 2 * max(1, s.aInfo.Channels) }

// audioFrame converts the audio frame just decoded and returns what of it is
// to be played: all of it, but after a seek only from the target on
// (audioPlace). Decoded from the start, it also counts the frame towards
// calibrating the timestamps.
func (s *FFmpegSource) audioFrame() []byte {
	data, err := s.dec.GetAudio()
	if err != nil {
		return nil
	}
	pts, rate, fb := s.dec.Position(), s.aInfo.SampleRate, s.frameBytes()
	if !s.live {
		s.place.observe(pts, len(data)/fb, rate)
	}
	return s.place.add(data, pts, rate, fb)
}

// calibrate measures the timestamps' offset (audioPlace) before the first
// seek, if playing from the start has not yet: it decodes on to the stream's
// first few frames. Nothing seeks before it has, so decoding is still where
// it started. What it decodes is not played; the seek moves on from there.
// It reports false when Interrupt came meanwhile.
func (s *FFmpegSource) calibrate() bool {
	if s.place.calibrated || s.live {
		return true
	}
	if !s.place.fromStart {
		s.place.finish() // not reached: every decoder change restarts the count
		return true
	}
	for !s.place.calibrated {
		mt, err := s.dec.Next()
		if s.interrupted.Load() {
			return false
		}
		if err != nil || mt == goffmpeg.MediaTypeNone {
			s.place.finish() // a short or broken stream; the seek reports which
			break
		}
		if mt == goffmpeg.MediaTypeAudio {
			s.audioFrame()
		}
	}
	return true
}

// chooseSeek asks an http(s) server, once, at the first seek, how to seek in
// what it serves (sniffSeek). A CBR MP3 is opened again with fast seek. What a
// server that ignores Range serves is read forward (readForward). Anything
// else keeps FFmpeg's own seek. Asking costs a request or two of a few KB, and
// the reopen a connection; a far seek without it can cost the whole file. It
// reports whether there is a decoder to seek with: false only when Interrupt
// came meanwhile.
func (s *FFmpegSource) chooseSeek() bool {
	if s.seekChecked || s.open == nil || !isHTTP(s.url) || s.live {
		return true
	}
	s.seekChecked = true
	if s.dec.Duration() <= 0 && !s.sized {
		return true // a live stream has nothing to seek in
	}
	ctx, cancel := context.WithTimeout(context.Background(), httpOpenTimeout)
	defer cancel()
	s.decMu.Lock()
	if s.interrupted.Load() {
		s.decMu.Unlock()
		return false
	}
	s.stopSniff = cancel
	gen := s.interrupts
	s.decMu.Unlock()

	var how seekKind
	if d, ok := s.dec.(*readerDecoder); ok && d.r.forwardOnly() {
		how.forwardOnly = true // its open told
	} else if s.kind != nil {
		how = *s.kind // asked as it opened
	} else {
		how = sniffSeek(ctx, client(), s.url)
	}
	s.forwardOnly = how.forwardOnly
	var dec goffmpeg.IDecoder
	if how.cbr && !s.forwardOnly && s.fastOpen != nil {
		var err error
		if dec, err = s.fastOpen(); err == nil {
			if err = applyAudioFormat(dec, s.wantChannels, s.wantRate); err != nil {
				dec.Close()
				dec = nil
			}
		}
	}

	s.decMu.Lock()
	s.stopSniff = nil
	again := s.interrupts != gen
	var old goffmpeg.IDecoder
	if dec != nil {
		old, s.dec = s.dec, dec
		s.open = s.fastOpen
		if again {
			dec.Interrupt() // interrupted while this one was opening
		}
	}
	s.decMu.Unlock()
	if old != nil {
		old.Close()
		if s.hasVideo {
			s.vInfo = dec.VideoInfo()
		}
		if s.hasAudio {
			s.aInfo = dec.AudioInfo()
		}
		s.place.restart() // the new decoder is at the start
	}
	return !again
}

// DisableFastSeek keeps an http(s) MP3 from being reopened with FFmpeg's fast
// seek (chooseSeek). Fast seek finds a CBR file's frame from its byte
// position, quickly, but stamps it with the time it estimated rather than the
// frame's: measured on a 64 kbit/s CBR MP3, a seek to 3.5 s or later came out
// a whole frame (1152 samples) off, though Seek places the audio by them
// (audioPlace). One file played alone is a frame out against its position;
// layers that must stay together (LayeredSource) cannot be.
func (s *FFmpegSource) DisableFastSeek() { s.fastOpen = nil }

// seekError says why a seek failed. A stream that cannot seek there fails with
// ENOSYS, which FFmpeg returns for a server that ignores Range, and that is
// said in words rather than as FFmpeg's number (#1098).
func seekError(pos time.Duration, url string, err error) error {
	var averr goffmpeg.AVError
	if !errors.As(err, &averr) || int(averr) != -errnoENOSYS {
		return fmt.Errorf("mmedia: seek to %v failed: %w", pos, err)
	}
	why := "this stream cannot be seeked in"
	if isHTTP(url) {
		why = "the server does not let this stream be seeked in (it ignores requests for part of the file)"
	}
	return &unseekableError{msg: fmt.Sprintf("mmedia: cannot seek to %v: %s", pos, why), err: err}
}

// unseekableError is a seek the stream cannot make. Its message leaves out
// FFmpeg's number, which a listener cannot act on; Unwrap keeps it.
type unseekableError struct {
	msg string
	err error
}

func (e *unseekableError) Error() string { return e.msg }
func (e *unseekableError) Unwrap() error { return e.err }

// Rewind returns a finite source to its start.
//
// A capture device has no start to return to, so it is released instead. The
// pipeline calls this from Stop, and holding a camera open after the user pressed
// stop — with its indicator light on, and with the device unavailable to every
// other application — would be the wrong reading of the word. The next Decode
// reacquires it, so Stop followed by Play works as it does for a file.
func (s *FFmpegSource) Rewind() {
	if s.live {
		s.release()
		return
	}
	s.Seek(0)
}

// HasEnded reports whether the source has been fully consumed: a seek that
// reached the end has not, until the next Decode has delivered what it
// decoded after the target.
func (s *FFmpegSource) HasEnded() bool { return s.ended && len(s.seeked) == 0 }

// Interrupt implements Interruptible: it makes the decoder abandon the I/O it
// is blocked in, a far seek on a network stream above all, so the pipeline
// can stop without waiting for it (#884). Measured on an https MP3 with no
// seek table, FFmpeg returns about 2 ms after the interrupt from a seek that
// otherwise takes seconds.
//
// A source opened from a reader or a device cannot be reopened, so for one
// this does nothing.
func (s *FFmpegSource) Interrupt() {
	if s.open == nil || s.live {
		return
	}
	s.decMu.Lock()
	defer s.decMu.Unlock()
	s.interrupts++
	s.interrupted.Store(true)
	if s.stopSniff != nil {
		s.stopSniff()
	}
	if s.dec != nil {
		s.dec.Interrupt()
	}
}

// reopenIfInterrupted replaces an interrupted decoder with a fresh one, at the
// start of the media; the caller seeks from there. It reports whether there
// is a decoder to use. A failure to reopen ends the source with the reason.
func (s *FFmpegSource) reopenIfInterrupted() bool {
	if !s.interrupted.Load() {
		return true
	}
	return s.reopenAtStart("after an interrupt")
}

// readForward readies a stream on a connection that only reads forward for seek
// to decode on to from: it opens the stream again if it is past from, or has
// failed. FFmpeg's own seek does not work there (#1689). To land it steps back a
// little from where it has read to, and that is lost once the read buffer has
// moved on, which depends on the sizes the network read in. Measured on 200
// targets in a 12-minute file: 8 CBR seeks played the wrong audio with no error,
// 16 VBR ones failed, and every seek back failed. In video, seeks in a WebM all
// went on from the wrong place with no error, and so did seeks back in an MKV
// (#1691).
//
// The bytes up to from are downloaded either way. Audio is decoded on the way:
// 12 minutes of MP3 took 0.4 s on a Mac. A file with video skips there, since
// decoding every picture on the way takes about ten times as long. The decoder
// is asked whether it has any, since IgnoreVideo leaves it in the file.
//
// It reports false when the seek ends here, having failed to open or been
// interrupted, and an error the skip met.
func (s *FFmpegSource) readForward(from time.Duration) (ok bool, err error) {
	if s.dec.VideoInfo().Stream {
		err := goffmpeg.ErrSkipPassed
		if s.err == nil {
			err = s.dec.SkipTo(from.Seconds())
		}
		if errors.Is(err, goffmpeg.ErrSkipPassed) {
			if !s.reopenAtStart("to seek back") {
				return false, nil
			}
			err = s.dec.SkipTo(from.Seconds())
		}
		return true, err
	}
	if s.err == nil && s.dec.Position() <= from.Seconds() {
		return true, nil
	}
	return s.reopenAtStart("to seek back"), nil
}

// reopenAtStart replaces the decoder with a fresh one, at the start of the
// media; why says what for, in the error. It reports whether there is a
// decoder to use: not when the open failed, which ends the source with the
// reason, or when Interrupt came meanwhile.
func (s *FFmpegSource) reopenAtStart(why string) bool {
	s.decMu.Lock()
	gen := s.interrupts
	s.decMu.Unlock()

	dec, err := s.open()
	if err == nil {
		if err = applyAudioFormat(dec, s.wantChannels, s.wantRate); err != nil {
			dec.Close()
		}
	}
	if err != nil {
		s.err = fmt.Errorf("mmedia: reopening %s: %w", why, err)
		s.ended = true
		return false
	}

	s.decMu.Lock()
	old := s.dec
	s.dec = dec
	again := s.interrupts != gen
	if again {
		dec.Interrupt() // interrupted again while this one was opening
	} else {
		s.interrupted.Store(false)
	}
	s.decMu.Unlock()
	if old != nil {
		old.Close()
	}
	if s.hasVideo {
		s.vInfo = dec.VideoInfo()
	}
	if s.hasAudio {
		s.aInfo = dec.AudioInfo()
	}
	s.ended, s.err = false, nil
	s.place.restart() // opened at the start: what was counted towards k was of the old decoder
	return !again
}

// readErr is err, or for a source read through Go, the reason the read
// failed, which the decoder can only report as an opaque code.
func (s *FFmpegSource) readErr(err error) error {
	if d, ok := s.dec.(*readerDecoder); ok && err != nil {
		return d.readErr(err)
	}
	if errors.Is(err, goffmpeg.ErrStreamTruncated) {
		return s.truncatedErr(err)
	}
	return err
}

// truncatedErr says why a stream opened by URL stopped before its end
// (player#237). FFmpeg's http reconnects a dropped file and, when the server
// refuses that, reports the end of file it had; goffmpeg tells that apart as
// ErrStreamTruncated but FFmpeg keeps the server's answer to itself. So the
// server is asked once more, for one byte: an error status is the reason
// (a 403 is a signed link that expired), and anything else means the
// connection dropped and could not be resumed. Either way it is an error,
// never the end of the song.
func (s *FFmpegSource) truncatedErr(err error) error {
	lower := strings.ToLower(s.url)
	if !strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://") {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), httpReadTimeout)
	defer cancel()
	req, rerr := http.NewRequestWithContext(ctx, http.MethodGet, s.url, nil)
	if rerr == nil {
		req.Header.Set("Range", "bytes=0-0")
		resp, derr := client().Do(req)
		if derr == nil {
			resp.Body.Close()
			if resp.StatusCode >= 400 {
				return fmt.Errorf("%w (decoder: %w)", &statusError{url: s.url, code: resp.StatusCode}, err)
			}
		}
	}
	return fmt.Errorf("mmedia: %s stopped before its end: the connection dropped and could not be resumed (decoder: %w)", redactURL(s.url), err)
}

func (s *FFmpegSource) Close() {
	s.decMu.Lock()
	dec := s.dec
	s.dec = nil
	s.decMu.Unlock()
	if dec != nil {
		dec.Close()
	}
	// Close is final, unlike release: nothing should reacquire the device after
	// the caller has finished with the source.
	s.reopen = nil
}
