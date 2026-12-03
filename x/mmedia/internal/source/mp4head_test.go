package source

import (
	"bytes"
	"encoding/binary"
	"io"
	"slices"
	"testing"
	"testing/iotest"
	"time"
)

// mp4Box is a box named name around body.
func mp4Box(name string, body ...[]byte) []byte {
	b := slices.Concat(body...)
	return slices.Concat(binary.BigEndian.AppendUint32(nil, uint32(8+len(b))), []byte(name), b)
}

// mvhd is a movie header of the given version with the given timescale.
func mvhd(version byte, scale uint32) []byte {
	if version == 1 {
		b := make([]byte, 4+8+8+4+8)
		b[0] = 1
		binary.BigEndian.PutUint32(b[20:], scale)
		return mp4Box("mvhd", b)
	}
	b := make([]byte, 4+4+4+4+4)
	binary.BigEndian.PutUint32(b[12:], scale)
	return mp4Box("mvhd", b)
}

// mehd says the whole file lasts dur, in a box of the given version.
func mehd(version byte, dur uint64) []byte {
	if version == 1 {
		return mp4Box("mehd", []byte{1, 0, 0, 0}, binary.BigEndian.AppendUint64(nil, dur))
	}
	return mp4Box("mehd", []byte{0, 0, 0, 0}, binary.BigEndian.AppendUint32(nil, uint32(dur)))
}

func TestMP4Fragments(t *testing.T) {
	ftyp := mp4Box("ftyp", make([]byte, 16))
	trak := mp4Box("trak", make([]byte, 40))
	trex := mp4Box("trex", make([]byte, 24))
	for _, c := range []struct {
		name       string
		head       []byte
		fragmented bool
		whole      time.Duration
	}{
		{"not fragmented", slices.Concat(ftyp, mp4Box("moov", mvhd(0, 1000), trak)), false, 0},
		{"fragmented", slices.Concat(ftyp, mp4Box("moov", mvhd(0, 1000), trak, mp4Box("mvex", trex))), true, 0},
		{
			"fragmented, saying how long",
			slices.Concat(ftyp, mp4Box("moov", mvhd(0, 192000), trak, mp4Box("mvex", mehd(0, 192000*30+96000), trex))),
			true, 30500 * time.Millisecond,
		},
		{
			"version 1 boxes",
			slices.Concat(ftyp, mp4Box("free"), mp4Box("moov", mvhd(1, 1000), mp4Box("mvex", mehd(1, 7_200_000)))),
			true, 2 * time.Hour,
		},
		{"a whole of 0", slices.Concat(ftyp, mp4Box("moov", mvhd(0, 1000), mp4Box("mvex", mehd(0, 0)))), true, 0},
		{"no timescale", slices.Concat(ftyp, mp4Box("moov", mvhd(0, 0), mp4Box("mvex", mehd(0, 9)))), true, 0},
		{"an mehd cut short", slices.Concat(ftyp, mp4Box("moov", mvhd(0, 1000), mp4Box("mvex", mp4Box("mehd", []byte{1, 0, 0, 0, 0})))), true, 0},
		{"no end of time", slices.Concat(ftyp, mp4Box("moov", mvhd(1, 1), mp4Box("mvex", mehd(1, 1<<63)))), true, 0},
		{"index after the media", slices.Concat(ftyp, mp4Box("mdat", make([]byte, 8)), mp4Box("moov", mp4Box("mvex"))), false, 0},
		{"index not all read", slices.Concat(ftyp, mp4Box("moov", mvhd(0, 1000), mp4Box("mvex", trex)))[:60], false, 0},
		{"not an MP4", []byte("ID3\x04\x00\x00\x00\x00\x00\x00 and a moov and an mvex"), false, 0},
		{"nothing", nil, false, 0},
	} {
		fragmented, whole := mp4Fragments(c.head)
		if fragmented != c.fragmented || whole != c.whole {
			t.Errorf("%s: %v, %v; want %v, %v", c.name, fragmented, whole, c.fragmented, c.whole)
		}
	}
}

// TestReadHead: it reads an MP4's index when it comes first and is small, and
// otherwise no more than headSize, in however many reads it comes.
func TestReadHead(t *testing.T) {
	ftyp := mp4Box("ftyp", make([]byte, 16))
	small := slices.Concat(ftyp, mp4Box("moov", make([]byte, 1000)), mp4Box("mdat", make([]byte, 4000)))
	large := slices.Concat(ftyp, mp4Box("moov", make([]byte, moovCap)), mp4Box("mdat", make([]byte, 100)))
	mp3 := slices.Concat([]byte("ID3\x04"), make([]byte, 5000))
	for _, c := range []struct {
		name string
		data []byte
		want int
	}{
		{"an MP4's index", small, 24 + 1008},
		{"an index past moovCap", large, headSize},
		{"index at the end", indexLastHead(), headSize},
		{"an MP3", mp3, headSize},
		{"a file shorter than a head", mp3[:20], 20},
		{"an index cut short", small[:500], 500},
	} {
		got, err := readHead(iotest.OneByteReader(bytes.NewReader(c.data)))
		if err != nil || len(got) != c.want || !bytes.Equal(got, c.data[:len(got)]) {
			t.Errorf("%s: %d bytes, %v; want the first %d", c.name, len(got), err, c.want)
		}
	}
	if _, err := readHead(iotest.ErrReader(io.ErrClosedPipe)); err != io.ErrClosedPipe {
		t.Errorf("a failed read: %v; want it", err)
	}
}

func indexLastHead() []byte {
	return slices.Concat(mp4Box("ftyp", make([]byte, 16)), mp4Box("mdat", make([]byte, 500)), mp4Box("moov", make([]byte, 100)))
}
