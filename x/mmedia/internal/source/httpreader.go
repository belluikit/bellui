package source

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/belluikit/goffmpeg"
)

// httpsInGo routes an https URL through httpReader instead of FFmpeg's own
// protocol handler. The Android FFmpeg libraries have no TLS
// (belluikit/goffmpeg-libs#10): every https open failed with "failed to open
// decoder: -1" (#871). Go's client has TLS and reads Android's system roots, so
// apps need no CA bundle. A variable so the tests can take this path anywhere.
var httpsInGo = runtime.GOOS == "android"

// errHLSOverReader reports an https playlist where only the Go reader can carry
// https. A playlist names its segments by URL, and a demuxer reading bytes has
// no protocol handler to fetch them with (TestHLSViaReaderFails).
var errHLSOverReader = errors.New("mmedia: https HLS cannot play on this platform: " +
	"its FFmpeg has no TLS, and a playlist cannot be read through Go " +
	"(belluikit/goffmpeg-libs#10)")

// The reader rides out a network that drops or stalls as httpOptions makes
// FFmpeg do (#839): httpReadTimeout turns a silent server into a drop, and a
// drop is resumed from the byte it stopped at, after each of httpRetryDelays in
// turn, which add up to about reconnect_delay_max.
//
// An open is retried the same way, which FFmpeg's is not (#873): on a phone
// the network goes away for a moment more often than a link dies, and two
// opens failed together in one such moment. httpOpenTimeout bounds the whole
// open, retries included, so a link that never answers still fails in bounded
// time.
var (
	httpReadTimeout = 5 * time.Second
	httpRetryDelays = []time.Duration{250 * time.Millisecond, 500 * time.Millisecond, time.Second}
	httpOpenTimeout = 10 * time.Second
)

// httpSkipLimit is how far ahead a seek reads through the open response
// rather than starting a new request. FFmpeg seeks a few kilobytes forward all
// the time, over a gap between packets, and a round trip costs more than that.
var httpSkipLimit int64 = 256 << 10

// httpClient makes the reader's requests, in place of boundedClient; a test
// swaps in its TLS server's.
var httpClient *http.Client

// client is what requests are made with: httpClient, or boundedClient. Not
// resolved until an app opens something, so one it set up as http.DefaultClient
// in main is used.
func client() *http.Client {
	if httpClient != nil {
		return httpClient
	}
	return boundedClient()
}

// UseGoHTTPSForProbes reads https through Go on any platform, with requests
// made by c, or by the reader's own client when c is nil, until restore is
// called. It is for the probes in hack/, which count what the reader fetches;
// tests set the variables directly.
func UseGoHTTPSForProbes(c *http.Client) (restore func()) {
	oldGo, oldClient := httpsInGo, httpClient
	httpsInGo, httpClient = true, c
	return func() { httpsInGo, httpClient = oldGo, oldClient }
}

// httpReader is an io.ReadSeeker over an http(s) URL. It streams one response
// from the read position, and starts another with a Range header only when a
// seek leaves what that response has fetched, so a file plays as one request
// plus one per real seek. A server that ignores Range is read through from the
// start up to the position, but for a live stream: one that drops is picked up
// with what the station sends then (#1682). Read through, it was silent for as
// long as it had played. A stream with no length counts as live when it has no
// duration either, as it does for FFmpeg's http (urlOpen.open), and its server has
// not answered with a range.
//
// The response is read ahead of the decoder, on a goroutine of its own (fetch),
// as far as readAhead says. So a connection that drops is picked up again
// while the decoder still has something to play.
//
// An open response keeps working after a signed link expires, since the
// signature is checked once, per request. A request made after that, for a seek
// or a reconnect, fails, and Err says so.
//
// Read and Seek are called from the decoding goroutine; Close may be called
// from any.
type httpReader struct {
	url    string
	client *http.Client
	ctx    context.Context
	cancel context.CancelFunc
	ahead  *readAhead // nil reads ahead no more than it must

	// httpReadTimeout and httpRetryDelays, taken once: the fetch outlives a
	// test that sets them.
	readTimeout time.Duration
	retryDelays []time.Duration

	mu      sync.Mutex
	pos     int64
	size    int64   // -1 when the server did not say
	rate    float64 // the file's bytes per second; 0 when not known
	opened  bool    // the decoder is open, so rate is as known as it will be
	ranged  bool    // the server answers a Range with that part of the file
	live    bool    // a stream with no length, no duration and no ranges
	joined  bool    // a live stream was picked up after a drop
	refuses bool    // the server ignores Range: it sends the whole file every time
	atEnd   bool    // an MP4 whose index is not before its media, so it must be seeked in to play
	// fragmented is a fragmented MP4, and whole what its index says the whole
	// file lasts, 0 when it does not say (mp4Fragments).
	fragmented bool
	whole      time.Duration
	fetch      *fetch // reading ahead; nil when there is none, after a failure
	waiting    bool   // Read is waiting for bytes
	err        error  // why reading stopped, for Err
}

// response is the body of one request.
type response struct {
	body io.ReadCloser
	stop context.CancelFunc
}

func (b *response) close() {
	b.body.Close()
	b.stop()
}

// newHTTPReader opens url and reads its first bytes, so that a link that does
// not resolve fails here, as FFmpeg's open does, and a playlist is recognised.
func newHTTPReader(rawURL string, ahead *readAhead) (*httpReader, error) {
	ctx, cancel := context.WithCancel(context.Background())
	r := &httpReader{
		url: rawURL, client: client(), ctx: ctx, cancel: cancel, size: -1, ahead: ahead,
		readTimeout: httpReadTimeout, retryDelays: httpRetryDelays,
	}
	deadline := time.Now().Add(httpOpenTimeout)
	for attempt := 0; ; attempt++ {
		err := r.start(deadline)
		if err == nil {
			if ahead != nil {
				ahead.add(r)
			}
			return r, nil
		}
		if !openRetryable(err) || attempt == len(httpRetryDelays) ||
			time.Until(deadline) <= httpRetryDelays[attempt] {
			r.Close()
			return nil, err
		}
		time.Sleep(httpRetryDelays[attempt])
	}
}

// start opens the response at 0 and reads its first bytes, each within the
// read timeout and before deadline, and leaves the rest to a fetch.
func (r *httpReader) start(deadline time.Time) error {
	fctx, cancel := context.WithCancel(r.ctx)
	timed := func(stop context.CancelFunc, f func()) {
		withTimeout(min(httpReadTimeout, time.Until(deadline)), stop, f)
	}
	b, err := r.open(fctx, 0, timed)
	if err != nil {
		cancel()
		return err
	}
	var head []byte
	timed(b.stop, func() { head, err = readHead(b.body) })
	if err != nil {
		b.close()
		cancel()
		return fmt.Errorf("mmedia: reading %s: %w", redactURL(r.url), err)
	}
	if bytes.HasPrefix(head, []byte(playlistHead)) {
		b.close()
		cancel()
		return errHLSOverReader
	}
	f := newFetch(fctx, cancel, 0)
	f.add(head)
	r.mu.Lock()
	r.atEnd = mp4IndexLast(head)
	r.fragmented, r.whole = mp4Fragments(head)
	r.fetch = f
	r.mu.Unlock()
	go r.run(f, b)
	return nil
}

// headSize is the most of a file start reads, what comes at first of it: a playlist's first line, or the
// first boxes of an MP4.
const headSize = 64

// mp4IndexLast is true of an MP4 whose index (moov) may not come before its
// media, from the file's first bytes. Such a file plays only if it can be
// seeked in.
func mp4IndexLast(head []byte) bool {
	for at := 0; at+8 <= len(head); {
		switch string(head[at+4 : at+8]) {
		case "moov":
			return false
		case "ftyp", "free", "skip", "wide":
			size := int(binary.BigEndian.Uint32(head[at:]))
			if size < 8 {
				return true
			}
			at += size
		case "mdat":
			return true
		default:
			return at > 0 // nothing that comes before an MP4's media is another format's start
		}
	}
	return len(head) >= 8
}

// openRetryable is true of an open that failed on the network or on a server
// error, which a moment can fix. A certificate the client does not trust, a
// client error such as a 404 or an expired signature, and a playlist stay.
func openRetryable(err error) bool {
	var se *statusError
	if errors.As(err, &se) {
		return se.retryable()
	}
	var cert *tls.CertificateVerificationError
	if errors.As(err, &cert) {
		return false
	}
	var ue *url.Error
	var ne net.Error
	return errors.As(err, &ue) || errors.As(err, &ne) || errors.Is(err, context.Canceled)
}

// open starts a response at off; timed bounds the wait for its headers, by
// running it and calling stop if it takes too long.
func (r *httpReader) open(parent context.Context, off int64, timed func(stop context.CancelFunc, f func())) (*response, error) {
	ctx, stop := context.WithCancel(parent)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.url, nil)
	if err != nil {
		stop()
		return nil, err
	}
	r.mu.Lock()
	resume := off > 0 && r.live
	r.mu.Unlock()
	if !resume {
		req.Header.Set("Range", "bytes="+strconv.FormatInt(off, 10)+"-")
	}
	// A compressed body would make the offsets the server's, not the file's.
	req.Header.Set("Accept-Encoding", "identity")
	var resp *http.Response
	timed(stop, func() { resp, err = r.client.Do(req) })
	if err != nil {
		stop()
		var ue *url.Error
		if errors.As(err, &ue) {
			ue.URL = redactURL(ue.URL)
		}
		return nil, err
	}

	b := &response{body: resp.Body, stop: stop}
	switch resp.StatusCode {
	case http.StatusPartialContent:
		start, total, ok := parseContentRange(resp.Header.Get("Content-Range"))
		if !ok || start != off {
			b.close()
			return nil, fmt.Errorf("mmedia: %s answered range %d- with %q",
				redactURL(r.url), off, resp.Header.Get("Content-Range"))
		}
		r.mu.Lock()
		r.ranged = true
		if total >= 0 {
			r.size = total
		}
		r.mu.Unlock()
	case http.StatusOK:
		r.mu.Lock()
		if resp.ContentLength >= 0 {
			r.size = resp.ContentLength
		}
		// Some servers that honour a range answer the first request, which asks
		// for all of the file, with a plain 200, and say so here.
		r.refuses = !strings.EqualFold(resp.Header.Get("Accept-Ranges"), "bytes")
		r.mu.Unlock()
		// The server ignored Range and sent the file from its start. A live
		// stream has no start, and what it sends now is what comes next.
		if resume {
			r.mu.Lock()
			r.joined = true
			r.mu.Unlock()
		}
		if off > 0 && !resume {
			if _, err := io.CopyN(io.Discard, resp.Body, off); err != nil {
				b.close()
				return nil, err
			}
		}
	case http.StatusRequestedRangeNotSatisfiable:
		// At or past the end: nothing to read, which Read reports as EOF.
		resp.Body.Close()
		b.body = http.NoBody
	default:
		b.close()
		return nil, &statusError{url: r.url, code: resp.StatusCode}
	}
	return b, nil
}

// withTimeout runs f, cancelling the request through stop if it takes longer
// than d, which is httpReadTimeout but in an open near its deadline. f is a
// request or a read, which a server that goes silent without closing would
// otherwise block forever.
func withTimeout(d time.Duration, stop context.CancelFunc, f func()) {
	t := time.AfterFunc(d, stop)
	defer t.Stop()
	f()
}

// decoding tells the reader the decoder is open and how long the file plays, 0
// for a live stream, from which its bytes per second follow.
func (r *httpReader) decoding(d time.Duration) {
	r.mu.Lock()
	r.opened = true
	r.live = d <= 0 && r.size < 0 && !r.ranged
	if d > 0 && r.size > 0 {
		r.rate = float64(r.size) / d.Seconds()
	}
	r.mu.Unlock()
	r.wakeFetch()
}

// limit is how many bytes a fetch holds itself. The connection holds up to
// streamWindow more of the response, so it is what is wanted ahead, less that.
// The time Prefetch covers is not known until the decoder is open, so the open
// itself reads ahead the least. Called with r.mu held.
func (r *httpReader) limit() int64 {
	want := int64(minAhead)
	if r.ahead != nil && r.opened {
		want = r.ahead.limit(r.rate)
	}
	return max(want-streamWindow, minOwnBuffer)
}

// wakeFetch has the fetch look again at how much it may hold.
func (r *httpReader) wakeFetch() {
	r.mu.Lock()
	f := r.fetch
	r.mu.Unlock()
	if f != nil {
		f.signal(f.room)
	}
}

func (r *httpReader) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	for {
		n, more, err := r.readFetched(p)
		if n > 0 || err != nil {
			return n, err
		}
		r.wait(more)
	}
}

// wait waits for more, or the reader's end, giving up on what is fetching it
// after readTimeout.
func (r *httpReader) wait(more <-chan struct{}) {
	t := time.NewTimer(r.readTimeout)
	defer t.Stop()
	for {
		select {
		case <-more:
			return
		case <-r.ctx.Done():
			return
		case <-t.C:
			t.Reset(r.giveUp())
		}
	}
}

// readFetched reads what has been fetched at pos, starting a fetch there if
// none is on its way to it. With nothing to read yet it returns a channel that
// says when to look again.
func (r *httpReader) readFetched(p []byte) (int, <-chan struct{}, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.waiting = false
	if r.ctx.Err() != nil {
		return 0, nil, errReaderClosed
	}
	if r.size >= 0 && r.pos >= r.size {
		return 0, nil, io.EOF
	}
	f := r.fetch
	if f != nil && (r.pos < f.start || r.pos > f.end()+httpSkipLimit) {
		f.cancel()
		f = nil
	}
	if f == nil {
		ctx, cancel := context.WithCancel(r.ctx)
		f = newFetch(ctx, cancel, r.pos)
		r.fetch = f
		go r.run(f, nil)
	}
	if f.skipTo(r.pos) {
		f.signal(f.room)
	}
	if f.start == r.pos && f.len() > 0 {
		n := f.read(p)
		r.pos += int64(n)
		r.err = nil
		f.signal(f.room)
		return n, nil, nil
	}
	if f.err != nil {
		if !errors.Is(f.err, io.EOF) {
			r.err = f.err
			r.fetch = nil // the next Read tries again
		}
		return 0, nil, f.err
	}
	r.waiting = true
	f.signal(f.wanted)
	return 0, f.more, nil
}

// fetch is one stretch of the file being read ahead, from a goroutine (run)
// that requests it again from where it stopped when the connection drops. Its
// fields but the channels are guarded by the reader's mu.
type fetch struct {
	ctx    context.Context
	cancel context.CancelFunc

	start  int64    // where the first byte held is in the file
	chunks [][]byte // the bytes held
	n      int64    // how many
	err    error    // why it stopped; io.EOF at the end of the file

	began time.Time          // when the request or read in progress began
	stop  context.CancelFunc // cancels it; nil between them

	more   chan struct{} // bytes or an error arrived
	room   chan struct{} // there may be room for more
	wanted chan struct{} // Read is waiting
}

func newFetch(ctx context.Context, cancel context.CancelFunc, at int64) *fetch {
	return &fetch{
		ctx: ctx, cancel: cancel, start: at,
		more: make(chan struct{}, 1), room: make(chan struct{}, 1), wanted: make(chan struct{}, 1),
	}
}

// signal marks c, if it is not marked already.
func (f *fetch) signal(c chan struct{}) {
	select {
	case c <- struct{}{}:
	default:
	}
}

func (f *fetch) len() int64 { return f.n }
func (f *fetch) end() int64 { return f.start + f.n }

// add appends a copy of p, filling the last chunk first, since a connection
// delivers a few KB at a time.
func (f *fetch) add(p []byte) {
	f.n += int64(len(p))
	for len(p) > 0 {
		last := len(f.chunks) - 1
		if last < 0 || len(f.chunks[last]) == cap(f.chunks[last]) {
			f.chunks = append(f.chunks, make([]byte, 0, minOwnBuffer))
			last++
		}
		c := f.chunks[last]
		k := copy(c[len(c):cap(c)], p)
		f.chunks[last] = c[:len(c)+k]
		p = p[k:]
	}
}

// read moves what is held into p, from its start.
func (f *fetch) read(p []byte) int {
	n := 0
	for n < len(p) && len(f.chunks) > 0 {
		k := copy(p[n:], f.chunks[0])
		n += k
		f.drop(int64(k))
	}
	return n
}

// drop drops the first n bytes held, or all of them.
func (f *fetch) drop(n int64) {
	n = min(n, f.n)
	f.start += n
	f.n -= n
	for n > 0 {
		k := min(n, int64(len(f.chunks[0])))
		f.chunks[0] = f.chunks[0][k:]
		n -= k
		// A chunk read out to its capacity, or to the last byte, is done with.
		if len(f.chunks[0]) == 0 {
			f.chunks = f.chunks[1:]
		}
	}
}

// skipTo drops what is held before pos, and reports whether that was anything.
func (f *fetch) skipTo(pos int64) bool {
	n := min(pos-f.start, f.n)
	if n <= 0 {
		return false
	}
	f.drop(n)
	return true
}

// run reads f's stretch of the file from b, the response open at its end, or
// from one it opens. A dropped or stalled connection is picked up again after
// each of httpRetryDelays in turn while Read waits for it, and then Read is
// given the error. While there is still something to decode the network has
// until that runs out, so run keeps trying, less and less often.
func (r *httpReader) run(f *fetch, b *response) {
	defer f.cancel()
	scratch := make([]byte, readSize)
	failed, quiet := 0, 0 // attempts that failed with Read waiting, and without
	for {
		var n int
		var err error
		if !r.awaitRoom(f) {
			err = f.ctx.Err()
		} else if b == nil {
			r.mu.Lock()
			at := f.end()
			r.mu.Unlock()
			b, err = r.open(f.ctx, at, func(stop context.CancelFunc, do func()) { r.watched(f, stop, do) })
		}
		if err == nil {
			r.watched(f, b.stop, func() { n, err = b.body.Read(scratch) })
		}
		waiting, size, end := r.fetched(f, scratch[:n])
		if n > 0 {
			failed, quiet = 0, 0
		}
		if err == nil {
			continue
		}
		if b != nil {
			b.close()
			b = nil
		}
		if f.ctx.Err() != nil {
			return
		}
		if errors.Is(err, io.EOF) {
			if size < 0 || end >= size {
				r.fail(f, io.EOF)
				return
			}
			err = io.ErrUnexpectedEOF
		}
		var se *statusError
		if errors.As(err, &se) && !se.retryable() {
			r.fail(f, err)
			return
		}
		var delay time.Duration
		if waiting {
			if failed == len(r.retryDelays) {
				r.fail(f, err)
				return
			}
			delay = r.retryDelays[failed]
			failed++
		} else {
			delay = min(r.retryDelays[0]<<min(quiet, 10), httpQuietDelay)
			quiet++
		}
		var wanted <-chan struct{} // nil, which never fires
		if !waiting {
			wanted = f.wanted // a Read that starts waiting cuts a quiet delay short
		}
		t := time.NewTimer(delay)
		select {
		case <-t.C:
		case <-wanted:
		case <-f.ctx.Done():
		}
		t.Stop()
	}
}

// giveUp cancels the request or read in progress, if Read, having waited
// readTimeout, has waited that long for it too. It returns how long to wait
// before asking again.
//
// Only silence that Read waits on counts. A slow link with a lost packet goes
// silent for longer than that and recovers, and giving up the response throws
// away everything on its way. Nor is a longer silence given up early: measured
// with hack/slowlinkprobe, that fetched more and stalled for longer.
func (r *httpReader) giveUp() time.Duration {
	r.mu.Lock()
	defer r.mu.Unlock()
	f := r.fetch
	if f == nil || f.stop == nil {
		return r.readTimeout // between attempts
	}
	if left := r.readTimeout - time.Since(f.began); left > 0 {
		return left
	}
	f.stop()
	f.stop = nil
	return r.readTimeout
}

// watched runs do, which stop cancels, where giveUp can.
func (r *httpReader) watched(f *fetch, stop context.CancelFunc, do func()) {
	r.mu.Lock()
	f.began, f.stop = time.Now(), stop
	r.mu.Unlock()
	do()
	r.mu.Lock()
	f.stop = nil
	r.mu.Unlock()
}

// httpQuietDelay is the longest run waits between attempts to pick up a
// connection that dropped while there is still something to decode.
const httpQuietDelay = 30 * time.Second

// awaitRoom waits until f may hold more, and reports false once f is over.
func (r *httpReader) awaitRoom(f *fetch) bool {
	for {
		r.mu.Lock()
		ok := f.n < r.limit()
		r.mu.Unlock()
		if ok {
			return f.ctx.Err() == nil
		}
		select {
		case <-f.room:
		case <-f.ctx.Done():
			return false
		}
	}
}

// fetched adds p to f. It reports whether Read is waiting, the file's size, and
// where f has got to.
func (r *httpReader) fetched(f *fetch, p []byte) (waiting bool, size, end int64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	waiting = r.waiting && r.fetch == f
	if !waiting {
		// Read marks this with r.mu held, so from here it means a Read that
		// started to wait after waiting was read.
		select {
		case <-f.wanted:
		default:
		}
	}
	if len(p) > 0 {
		f.add(p)
		f.signal(f.more)
	}
	return waiting, r.size, f.end()
}

// fail ends f on err.
func (r *httpReader) fail(f *fetch, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	f.err = err
	f.signal(f.more)
}

func (r *httpReader) Seek(offset int64, whence int) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var pos int64
	switch whence {
	case io.SeekStart:
		pos = offset
	case io.SeekCurrent:
		pos = r.pos + offset
	case io.SeekEnd:
		if r.size < 0 {
			return 0, errors.New("mmedia: the server did not say how long the stream is")
		}
		pos = r.size + offset
	default:
		return 0, errors.New("mmedia: bad whence")
	}
	if pos < 0 {
		return 0, errors.New("mmedia: seek before the start")
	}
	// Nothing is fetched until the next Read, so a seek that FFmpeg follows
	// with another costs no request.
	r.pos = pos
	return pos, nil
}

// brokenJoin is true where an error of the decoder's may be the join of a live
// stream that was picked up after a drop, which falls anywhere in a frame,
// rather than a failure to read.
func (r *httpReader) brokenJoin() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.joined && r.err == nil && r.ctx.Err() == nil
}

// Err reports why reading stopped, which goffmpeg cannot pass on: the reader
// callback reports any failure to FFmpeg as -1.
func (r *httpReader) Err() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.err
}

func (r *httpReader) unsized() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.size < 0
}

// forwardOnly is true of a file that is only to be read forward: the server
// sends all of it whatever part is asked for, so each seek back downloads it
// again up to there. FFmpeg makes many as it opens some formats (#1691).
func (r *httpReader) forwardOnly() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.refuses && r.size >= 0 && !r.atEnd
}

// ignoresRange is true when the server sent the whole file for the open's
// Range, and did not say that it has ranges.
func (r *httpReader) ignoresRange() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.refuses
}

// fragments is what mp4Fragments says of the file's start.
func (r *httpReader) fragments() (fragmented bool, whole time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.fragmented, r.whole
}

// forwardReader is an httpReader without its Seek, whose length is known.
type forwardReader struct{ r *httpReader }

func (f forwardReader) Read(p []byte) (int, error) { return f.r.Read(p) }

func (f forwardReader) Size() int64 {
	f.r.mu.Lock()
	defer f.r.mu.Unlock()
	return f.r.size
}

// Close ends any request in flight, which unblocks a Read waiting on one.
func (r *httpReader) Close() error {
	r.cancel()
	if r.ahead != nil {
		r.ahead.remove(r)
	}
	return nil
}

var errReaderClosed = errors.New("mmedia: reader is closed")

// statusError is a response that is not the media.
type statusError struct {
	url  string
	code int
}

func (e *statusError) Error() string {
	msg := fmt.Sprintf("mmedia: %s: %s", redactURL(e.url), http.StatusText(e.code))
	if e.code == http.StatusForbidden || e.code == http.StatusUnauthorized {
		msg += " (a signed link may have expired)"
	}
	return fmt.Sprintf("%s (%d)", msg, e.code)
}

// retryable is true of a server error, which a moment can fix; a client error,
// such as an expired signature, stays.
func (e *statusError) retryable() bool {
	return e.code >= 500 || e.code == http.StatusTooManyRequests
}

// parseContentRange reads "bytes start-end/total"; total is -1 for "*".
func parseContentRange(v string) (start, total int64, ok bool) {
	v, found := strings.CutPrefix(v, "bytes ")
	if !found {
		return 0, 0, false
	}
	span, size, found := strings.Cut(v, "/")
	if !found {
		return 0, 0, false
	}
	first, _, found := strings.Cut(span, "-")
	if !found {
		return 0, 0, false
	}
	start, err := strconv.ParseInt(first, 10, 64)
	if err != nil {
		return 0, 0, false
	}
	if size == "*" {
		return start, -1, true
	}
	total, err = strconv.ParseInt(size, 10, 64)
	if err != nil {
		return 0, 0, false
	}
	return start, total, true
}

// redactURL drops the query, which in a signed link is the credential.
func redactURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return "the link"
	}
	u.RawQuery, u.Fragment, u.User = "", "", nil
	return u.String()
}

// readerDecoder is a decoder over an httpReader, which it closes with itself.
type readerDecoder struct {
	goffmpeg.IDecoder
	r *httpReader
}

// Interrupt ends the request in flight as well: FFmpeg's interrupt stops it
// calling the reader again, but cannot reach a Read already blocked inside it.
func (d *readerDecoder) Interrupt() {
	d.IDecoder.Interrupt()
	d.r.cancel()
}

func (d *readerDecoder) Close() {
	d.IDecoder.Close()
	d.r.Close()
}

// readErr is the reader's error, when there is one, in place of the decoder's
// opaque one. With none, a server that sent no length is the likely cause: the
// stream could not seek, and a file with its index at the end cannot play
// forward-only. FFmpeg's own http fails on such a server as well, with -5.
func (d *readerDecoder) readErr(err error) error {
	if rerr := d.r.Err(); rerr != nil {
		return fmt.Errorf("%w (decoder: %v)", rerr, err)
	}
	if d.r.unsized() {
		return fmt.Errorf("mmedia: %s sent no length, so it could only be read "+
			"forward, without seeking (decoder: %w)", redactURL(d.r.url), err)
	}
	return err
}

// openHTTPSInGo opens url through httpReader, with options for the demuxer;
// see httpsInGo.
func openHTTPSInGo(url, options string, ahead *readAhead) (goffmpeg.IDecoder, error) {
	r, err := newHTTPReader(url, ahead)
	if err != nil {
		return nil, err
	}
	return openReaderDecoder(r, options)
}

// openReaderDecoder opens a decoder over r, which it closes if that fails.
func openReaderDecoder(r *httpReader, options string) (goffmpeg.IDecoder, error) {
	var in io.Reader = r
	if r.forwardOnly() {
		in = forwardReader{r}
	}
	dec, err := goffmpeg.OpenReaderWithOptions(in, options)
	if err != nil {
		r.Close()
		if rerr := r.Err(); rerr != nil {
			return nil, rerr
		}
		return nil, err
	}
	r.decoding(time.Duration(dec.Duration() * float64(time.Second)))
	return &readerDecoder{IDecoder: dec, r: r}, nil
}
