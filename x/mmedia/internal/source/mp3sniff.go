package source

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// An MP3 over http seeks one of two ways (#1098). By default FFmpeg reads the
// file forward from its start to the target, which lands exactly but downloads
// everything before it: 23 MB for a seek near the end of a 12-minute song.
// With fflags=fastseek it computes the byte position and makes one ranged
// request. That is exact for a CBR file. For a VBR file it uses the file's
// 100-entry Xing table, and the seek lands up to 1% of the song early, with
// the position shown off by a second or more until the next seek. Measured on
// macOS with goffmpeg v0.13.0: CBR 717.04 s for 717 s, VBR 711.58 s.
//
// FFmpeg does not say which kind a file is, so sniffSeek reads the start of the
// file itself, and only a CBR file is opened with fast seek (owner's pick on
// #1098). A VBR file, and anything not known to be CBR, seeks as before.
//
// That read also shows whether the server honours Range. Where it does not,
// neither of FFmpeg's ways works, for any format, and the file is read forward
// (FFmpegSource.readForward, #1689).

// fastSeekOptions is what an open adds to seek a CBR MP3 by its byte position.
const fastSeekOptions = "fflags=fastseek"

// sniffFrames is how many frames sniffSeek reads past the first. A file with no
// Info, Xing or VBRI tag is taken for CBR only if they all share its bitrate.
const sniffFrames = 16

// sniffSpan covers the first frame and sniffFrames more at the largest Layer
// III frame, 1441 bytes (320 kbit/s at 32 kHz).
const sniffSpan = 32 << 10

// seekKind is how to seek in a URL.
type seekKind struct {
	cbr         bool // a CBR MP3, from a server that honours Range
	forwardOnly bool // the server ignores Range, so it is only read forward
	sized       bool // the server says how long it is, so it is a file
	// What the start of a file from a server that ignores Range says of an MP4
	// (#1694): its index comes after its media (mp4IndexLast), or it is
	// fragmented, with what its index says the whole file lasts (mp4Fragments).
	indexLast  bool
	fragmented bool
	whole      time.Duration
}

// throughGo is true of a file FFmpeg's http cannot play: an MP4 whose index
// comes after its media, from a server that ignores Range. FFmpeg downloads it
// all to find the index, and then cannot go back for the media. The Go reader
// can, by asking for the file again.
func (k seekKind) throughGo() bool { return k.forwardOnly && k.indexLast }

// playlistHead is how an HLS playlist begins.
const playlistHead = "#EXTM3U"

// sniffSeek asks the server at url for the start of the file, and says how to
// seek in it. Any failure answers neither: the file then seeks as it always
// has. A playlist answers neither as well, whatever server it is on: it is the
// segments it names that are seeked in, and its length is not theirs.
func sniffSeek(ctx context.Context, client *http.Client, url string) seekKind {
	const headLen = 64 << 10
	head, kind, err := fetchRange(ctx, client, url, 0, headLen)
	if err != nil || bytes.HasPrefix(head, []byte(playlistHead)) {
		return seekKind{}
	}
	if kind.forwardOnly {
		return kind
	}
	off := id3Size(head)
	if len(head) == headLen && off+sniffSpan > len(head) {
		// The file goes on, and the frames to read lie past what was read:
		// behind a large tag, such as one with cover art.
		next, again, err := fetchRange(ctx, client, url, int64(off), sniffSpan)
		if err != nil || again.forwardOnly {
			return seekKind{sized: kind.sized}
		}
		head, off = next, 0
	}
	kind.cbr = mp3IsCBR(head[min(off, len(head)):])
	return kind
}

// fetchRange reads n bytes of url from off, by a ranged request, and says
// whether the server honoured it and how long it says the file is. A server
// that ignores Range answers with the whole file instead, and the bytes are its
// first few: enough to tell a playlist, since the rest of a stream is sent as
// it plays, and of a file, what readHead reads, to tell an MP4's layout.
func fetchRange(ctx context.Context, client *http.Client, url string, off int64, n int) ([]byte, seekKind, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, seekKind{}, err
	}
	req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", off, off+int64(n)-1))
	resp, err := client.Do(req)
	if err != nil {
		return nil, seekKind{}, err
	}
	defer resp.Body.Close()
	var kind seekKind
	switch resp.StatusCode {
	case http.StatusOK:
		kind.forwardOnly = true
		kind.sized = resp.ContentLength >= 0
		if off == 0 && kind.sized {
			head, err := readHead(resp.Body)
			if err != nil {
				return nil, seekKind{}, err
			}
			kind.indexLast = mp4IndexLast(head)
			kind.fragmented, kind.whole = mp4Fragments(head)
			return head, kind, nil
		}
		n = len(playlistHead)
	case http.StatusPartialContent:
		_, total, ok := parseContentRange(resp.Header.Get("Content-Range"))
		kind.sized = ok && total >= 0
	default:
		return nil, seekKind{}, &statusError{url: url, code: resp.StatusCode}
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, int64(n)))
	if err != nil {
		return nil, seekKind{}, err
	}
	return b, kind, nil
}

// id3Size is the length of the ID3v2 tag at the start of b, or 0.
func id3Size(b []byte) int {
	if len(b) < 10 || !bytes.Equal(b[:3], []byte("ID3")) {
		return 0
	}
	n := int(b[6]&0x7f)<<21 | int(b[7]&0x7f)<<14 | int(b[8]&0x7f)<<7 | int(b[9]&0x7f)
	n += 10
	if b[5]&0x10 != 0 { // a footer follows the tag
		n += 10
	}
	return n
}

// mp3Frame is what a Layer III frame header says.
type mp3Frame struct {
	mpeg1   bool
	mono    bool
	bitrate int // kbit/s
	length  int // bytes, header included
}

var (
	mp3Bitrates1 = [15]int{0, 32, 40, 48, 56, 64, 80, 96, 112, 128, 160, 192, 224, 256, 320}
	mp3Bitrates2 = [15]int{0, 8, 16, 24, 32, 40, 48, 56, 64, 80, 96, 112, 128, 144, 160}
	mp3Rates     = [3]int{44100, 48000, 32000}
	errNotAFrame = errors.New("mmedia: not a Layer III frame")
)

// parseMP3Frame reads the Layer III frame header at the start of b.
func parseMP3Frame(b []byte) (mp3Frame, error) {
	if len(b) < 4 || b[0] != 0xff || b[1]&0xe0 != 0xe0 {
		return mp3Frame{}, errNotAFrame
	}
	version := b[1] >> 3 & 3 // 3 MPEG-1, 2 MPEG-2, 0 MPEG-2.5
	layer := b[1] >> 1 & 3   // 1 is Layer III
	bri := int(b[2] >> 4)
	sri := int(b[2] >> 2 & 3)
	// A free-format frame (index 0) does not say its length.
	if version == 1 || layer != 1 || bri == 0 || bri == 15 || sri == 3 {
		return mp3Frame{}, errNotAFrame
	}
	f := mp3Frame{mpeg1: version == 3, mono: b[3]>>6 == 3}
	rate := mp3Rates[sri]
	per := 144 // bytes per kbit/s at 1 Hz, for 1152 samples
	f.bitrate = mp3Bitrates1[bri]
	switch version {
	case 2:
		rate /= 2
		per, f.bitrate = 72, mp3Bitrates2[bri]
	case 0:
		rate /= 4
		per, f.bitrate = 72, mp3Bitrates2[bri]
	}
	f.length = per*f.bitrate*1000/rate + int(b[2]>>1&1)
	return f, nil
}

// mp3IsCBR reports whether the MP3 whose first frame starts b is CBR. An Info
// tag says CBR and a Xing or VBRI tag says VBR, as they say to FFmpeg. With no
// tag the file is CBR when its first frames all share one bitrate.
func mp3IsCBR(b []byte) bool {
	f, err := parseMP3Frame(b)
	if err != nil {
		return false
	}
	side := 17 // MPEG-1 stereo is 32, MPEG-2 mono 9
	switch {
	case f.mpeg1 && !f.mono:
		side = 32
	case !f.mpeg1 && f.mono:
		side = 9
	}
	if tag := b[min(len(b), 4+side):]; len(tag) >= 4 {
		switch string(tag[:4]) {
		case "Info":
			return true
		case "Xing":
			return false
		}
	}
	if len(b) >= 40 && string(b[36:40]) == "VBRI" {
		return false
	}
	pos := 0
	for range sniffFrames {
		pos += f.length
		next, err := parseMP3Frame(b[min(len(b), pos):])
		if err != nil || next.bitrate != f.bitrate {
			return false
		}
		f = next // its length, not the first's: a padded frame is a byte longer
	}
	return true
}
