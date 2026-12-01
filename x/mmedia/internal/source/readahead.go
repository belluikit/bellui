package source

import (
	"context"
	"net"
	"net/http"
	"sync"
	"time"
)

// Buffer is how much of an http(s) file the Go reader keeps fetched ahead of
// where it is being decoded. A zero field takes its default; mmedia.NetworkBuffer
// is the public form and documents them.
type Buffer struct {
	Prefetch time.Duration // until playback first starts
	Ahead    time.Duration // from then on
	MaxBytes int64         // the most either fetches
}

const (
	defaultPrefetch = 15 * time.Second
	// defaultAhead is what rides out a gap of 40 s in the network, as the 4 MiB
	// that Go's HTTP/2 client let in did before #1679. Measured with
	// hack/slowlinkprobe at 128 and 320 kbit/s: 15 s ended such a gap in an
	// error, and 60 s stalled for 6 s. On a link that is only slow or lossy they
	// do alike.
	defaultAhead    = 90 * time.Second
	defaultMaxBytes = 4 << 20
	// minAhead is the least fetched ahead, whatever the times ask for. It is
	// what the HTTP/2 client lets a server send that nobody has read
	// (streamWindow), which cannot be changed on an open connection.
	minAhead = streamWindow
)

// streamWindow is how much of one response a connection holds unread: Go's
// HTTP/2 client by its stream window, which is 4 MiB otherwise, so opening a
// song fetched half of it (#1679), and for HTTP/1.1 the system by its socket
// buffer, which otherwise grows with what is read (measured on Linux: 4 MB
// beyond the 2 MB read). Linux can hold twice what it is asked to. It also
// bounds the speed of one response, at streamWindow per round trip: 2.6 MB/s
// at 100 ms.
const streamWindow = 256 << 10

// minOwnBuffer is the least the reader itself holds, on top of streamWindow. A
// read of readSize that starts under a limit can end past it.
const (
	minOwnBuffer = 32 << 10
	readSize     = 16 << 10
)

// withDefaults is b with its zero and negative fields defaulted.
func (b Buffer) withDefaults() Buffer {
	if b.Ahead <= 0 {
		b.Ahead = defaultAhead
	}
	if b.Prefetch <= 0 {
		b.Prefetch = min(defaultPrefetch, b.Ahead)
	}
	if b.MaxBytes <= 0 {
		b.MaxBytes = defaultMaxBytes
	}
	return b
}

// readAhead is a source's Buffer and whether playback has started, shared by
// every reader the source opens: a seek can replace its reader (chooseSeek, readForward).
type readAhead struct {
	mu      sync.Mutex
	buf     Buffer
	started bool
	seeking bool // see seek
	readers map[*httpReader]struct{}
}

func newReadAhead(b Buffer) *readAhead {
	return &readAhead{buf: b.withDefaults(), readers: map[*httpReader]struct{}{}}
}

// limit is how many bytes to keep fetched ahead in a file of bytesPerSec, 0
// when that is not known.
func (a *readAhead) limit(bytesPerSec float64) int64 {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.seeking {
		return minAhead
	}
	most := max(a.buf.MaxBytes, minAhead)
	if bytesPerSec <= 0 {
		return most
	}
	ahead := a.buf.Prefetch
	if a.started {
		ahead = a.buf.Ahead
	}
	// Compared before the conversion, which would overflow for a long time
	// of a large file.
	if want := ahead.Seconds() * bytesPerSec; want < float64(most) {
		return max(int64(want), minAhead)
	}
	return most
}

func (a *readAhead) set(b Buffer) {
	a.mu.Lock()
	a.buf = b.withDefaults()
	a.mu.Unlock()
	a.changed()
}

// seek holds reading ahead to the least from the time a source is told to seek
// until it is there: what it would fetch is at the place being left, or at the
// start of a reader opened on the way. Measured, that was about 0.4 MB
// a seek.
func (a *readAhead) seek(seeking bool) {
	a.mu.Lock()
	a.seeking = seeking
	a.mu.Unlock()
	a.changed()
}

func (a *readAhead) start() {
	a.mu.Lock()
	was := a.started
	a.started = true
	a.mu.Unlock()
	if !was {
		a.changed()
	}
}

// changed has every reader look at its limit again. limit is called with a
// reader's lock held, so the readers are told with a.mu released.
func (a *readAhead) changed() {
	a.mu.Lock()
	readers := make([]*httpReader, 0, len(a.readers))
	for r := range a.readers {
		readers = append(readers, r)
	}
	a.mu.Unlock()
	for _, r := range readers {
		r.wakeFetch()
	}
}

func (a *readAhead) add(r *httpReader) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.readers[r] = struct{}{}
}

func (a *readAhead) remove(r *httpReader) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.readers, r)
}

// Buffered is an optional capability: a source that reads ahead over the
// network by a Buffer the app can change.
type Buffered interface {
	// SetBuffer changes how much is fetched ahead, from now on. It reports
	// false when the source does not read through the Go reader, so there is
	// nothing to change: a local file, a reader, a live stream or a playlist
	// FFmpeg fetches itself, or a URL opened without a Buffer where FFmpeg can
	// open it. Safe to call from any goroutine.
	SetBuffer(b Buffer) bool
	// PlaybackStarted says playback has started, so Ahead applies from now on
	// rather than Prefetch. Safe to call from any goroutine.
	PlaybackStarted()
}

// boundedClient is http.DefaultClient with streamWindow in place of Go's 4 MiB.
// Its own connections, then, since the window is fixed when one opens. An app
// that put a RoundTripper of its own in http.DefaultTransport keeps it, and the
// window it has.
var boundedClient = sync.OnceValue(func() *http.Client {
	rt := http.DefaultClient.Transport
	if rt == nil {
		rt = http.DefaultTransport
	}
	t, ok := rt.(*http.Transport)
	if !ok {
		return http.DefaultClient
	}
	c := *http.DefaultClient
	c.Transport = boundWindow(t)
	return &c
})

// BoundWindowForProbes is t as the reader's own client has it, for a probe that
// makes the requests itself to count them.
func BoundWindowForProbes(t *http.Transport) *http.Transport { return boundWindow(t) }

// boundWindow is a copy of t whose connections hold at most streamWindow of a
// response unread. The socket buffer is set by wrapping DialContext, which
// http.DefaultTransport has. A transport with none is left its own: giving it
// one would turn its HTTP/2 off.
func boundWindow(t *http.Transport) *http.Transport {
	t = t.Clone()
	h2 := http.HTTP2Config{}
	if t.HTTP2 != nil {
		h2 = *t.HTTP2
	}
	if h2.MaxReceiveBufferPerStream == 0 || h2.MaxReceiveBufferPerStream > streamWindow {
		h2.MaxReceiveBufferPerStream = streamWindow
	}
	t.HTTP2 = &h2
	dial := t.DialContext
	if dial != nil {
		t.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
			c, err := dial(ctx, network, addr)
			if tcp, ok := c.(interface{ SetReadBuffer(int) error }); ok && err == nil {
				_ = tcp.SetReadBuffer(streamWindow) // the system's own size, if it refuses
			}
			return c, err
		}
	}
	return t
}
