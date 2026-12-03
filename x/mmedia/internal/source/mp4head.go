package source

import (
	"encoding/binary"
	"errors"
	"io"
	"time"
)

// From a server that ignores Range, two MP4 layouts need knowing before the
// file is played, and FFmpeg does not say which an MP4 is (#1694):
//
//   - its index (moov) after its media, which FFmpeg cannot go back for there
//     (mp4IndexLast);
//   - fragmented, its index saying only that fragments follow (an mvex box).
//     FFmpeg reads only the first fragment there, and reports that fragment's
//     duration as the file's: 2.08 s of a 30 s file, through FFmpeg's http and
//     through the Go reader alike. It does so even when an mehd box in the index
//     says how long the whole file is.
//
// readHead reads enough of the file's start to tell both.

// moovCap is the most readHead reads to take in an index that comes first. A
// fragmented file's is small, since its media is described in the fragments:
// 1.2 KB for two tracks. An index larger than this is taken for one that is not
// fragmented, and left to FFmpeg.
const moovCap = 64 << 10

// readHead reads the start of a file from r: headSize bytes, enough for a
// playlist's first line or an MP4's first boxes, and on to the end of an MP4's
// index where that comes first and is no larger than moovCap. All of it is
// waited for, however the network delivers it: a first read of a few bytes
// would not tell the layout. A file shorter than that is all of it, with no
// error.
func readHead(r io.Reader) ([]byte, error) {
	head := make([]byte, headSize)
	n, err := io.ReadFull(r, head)
	head = head[:n]
	if err != nil {
		return head, eofIsEnd(err)
	}
	at, size := mp4Moov(head)
	if at < 0 || at+size <= len(head) || size > moovCap {
		return head, nil
	}
	head = append(head, make([]byte, at+size-len(head))...)
	m, err := io.ReadFull(r, head[n:])
	return head[:n+m], eofIsEnd(err)
}

// eofIsEnd is err, but nil for an end that came before what was asked for.
func eofIsEnd(err error) error {
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return nil
	}
	return err
}

// mp4Moov is where an MP4's index starts in head, and how long it is, when it
// comes before the media; -1 when it does not, or head is not an MP4's.
func mp4Moov(head []byte) (at, size int) {
	for at := 0; at+8 <= len(head); {
		size := int(binary.BigEndian.Uint32(head[at:]))
		switch string(head[at+4 : at+8]) {
		case "moov":
			if size < 8 {
				return -1, 0
			}
			return at, size
		case "ftyp", "free", "skip", "wide":
			if size < 8 {
				return -1, 0
			}
			at += size
		default:
			return -1, 0
		}
	}
	return -1, 0
}

// mp4Fragments says, from a file's start, whether it is a fragmented MP4, and
// how long its index says the whole of it is (its mehd box), 0 when it does not
// say. Only an index that head holds all of is read.
func mp4Fragments(head []byte) (fragmented bool, whole time.Duration) {
	at, size := mp4Moov(head)
	if at < 0 || at+size > len(head) {
		return false, 0
	}
	var scale, dur uint64
	for _, b := range boxes(head[at+8 : at+size]) {
		switch b.name {
		case "mvhd":
			scale = fullBoxField(b.body, 12, 20, 4)
		case "mvex":
			fragmented = true
			for _, c := range boxes(b.body) {
				if c.name == "mehd" {
					dur = fullBoxField(c.body, 4, 4, 8)
				}
			}
		}
	}
	if !fragmented || scale == 0 || dur == 0 {
		return fragmented, 0
	}
	sec := dur / scale
	if sec > uint64(time.Duration(1<<62)/time.Second) {
		return true, 0 // no file lasts that long
	}
	return true, time.Duration(sec)*time.Second + time.Duration((dur%scale)*uint64(time.Second)/scale)
}

// box is one box of an MP4: its name, and what follows its header.
type box struct {
	name string
	body []byte
}

// boxes are the boxes b holds, one after another, up to the first that does
// not fit.
func boxes(b []byte) []box {
	var out []box
	for at := 0; at+8 <= len(b); {
		size := int(binary.BigEndian.Uint32(b[at:]))
		if size < 8 || at+size > len(b) {
			break
		}
		out = append(out, box{string(b[at+4 : at+8]), b[at+8 : at+size]})
		at += size
	}
	return out
}

// fullBoxField reads a field of a full box's body, which starts with a version
// byte and three of flags: at v0 and 4 bytes in version 0, at v1 and 8 bytes in
// version 1. A field of 4 bytes in both has v1Size 4. 0 when it is not there.
func fullBoxField(body []byte, v0, v1, v1Size int) uint64 {
	if len(body) < 4 {
		return 0
	}
	if body[0] == 1 {
		if len(body) < v1+v1Size {
			return 0
		}
		if v1Size == 8 {
			return binary.BigEndian.Uint64(body[v1:])
		}
		return uint64(binary.BigEndian.Uint32(body[v1:]))
	}
	if len(body) < v0+4 {
		return 0
	}
	return uint64(binary.BigEndian.Uint32(body[v0:]))
}
