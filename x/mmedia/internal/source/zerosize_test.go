package source

import (
	"fmt"
	"image"
	"testing"

	"github.com/belluikit/goffmpeg"
)

// zeroSizeDecoder is a capture device that declares no frame size at open and
// then delivers 1280x720 frames. goffmpeg's bridge adopts the first frame's
// size, so VideoInfo reports 0x0 until Next has returned a frame, and GetRGBA
// converts at the adopted size.
type zeroSizeDecoder struct {
	fakeDecoder
	delivered bool
}

func (z *zeroSizeDecoder) VideoInfo() goffmpeg.VideoInfo {
	if !z.delivered {
		return goffmpeg.VideoInfo{Stream: true}
	}
	return goffmpeg.VideoInfo{Width: 1280, Height: 720, Framerate: 30, Stream: true}
}

func (z *zeroSizeDecoder) Next() (goffmpeg.MediaType, error) {
	z.delivered = true
	return goffmpeg.MediaTypeVideo, nil
}

func (z *zeroSizeDecoder) GetRGBA(rgba *image.RGBA) error {
	if s := rgba.Rect.Size(); s.X != 1280 || s.Y != 720 {
		return fmt.Errorf("GetRGBA into %v, want 1280x720", s)
	}
	return nil
}

// A video stream that opens at 0x0 is still video, and its frames reach the
// callback at the size the first one brings (#1165). The open-time check used
// to read the size alone, so this source played audio-only and dropped every
// frame.
func TestZeroSizeAtOpenStillPlaysVideo(t *testing.T) {
	s := newFFmpegSource(&zeroSizeDecoder{})
	if !s.HasVideo() {
		t.Fatal("HasVideo() = false for a video stream that opened at 0x0")
	}
	var frames []VideoFrame
	s.SetVideoCallback(func(f VideoFrame) { frames = append(frames, f) })
	for range 3 {
		s.Decode(0)
	}
	if len(frames) != 3 {
		t.Fatalf("%d frames reached the callback, want 3", len(frames))
	}
	for i, f := range frames {
		if f.Width != 1280 || f.Height != 720 {
			t.Errorf("frame %d is %dx%d, want 1280x720", i, f.Width, f.Height)
		}
		if err := f.Read(image.NewRGBA(image.Rect(0, 0, f.Width, f.Height))); err != nil {
			t.Errorf("frame %d: %v", i, err)
		}
	}
	if w, h := s.VideoSize(); w != 1280 || h != 720 {
		t.Errorf("VideoSize() = %dx%d after the first frame, want 1280x720", w, h)
	}
}

// No video stream is no video: HasVideo follows VideoInfo.Stream.
func TestNoStreamIsNoVideo(t *testing.T) {
	s := newFFmpegSource(&noStreamDecoder{})
	if s.HasVideo() {
		t.Error("HasVideo() = true for a decoder that reports no video stream")
	}
}

type noStreamDecoder struct{ fakeDecoder }

func (*noStreamDecoder) VideoInfo() goffmpeg.VideoInfo { return goffmpeg.VideoInfo{} }
