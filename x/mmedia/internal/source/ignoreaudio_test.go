package source

import (
	"testing"

	"github.com/belluikit/goffmpeg"
)

// audioCountingDecoder is a stream with sound whose audio conversions are
// counted.
type audioCountingDecoder struct {
	fakeDecoder
	converted int
}

func (d *audioCountingDecoder) AudioInfo() goffmpeg.AudioInfo {
	return goffmpeg.AudioInfo{SampleRate: 48000, Channels: 2}
}

func (d *audioCountingDecoder) GetAudio() ([]byte, error) {
	d.converted++
	return make([]byte, 4*1024), nil
}

// A source told to ignore its audio reports none, and Decode passes over the
// audio packets without converting them or handing them on (#1102).
func TestIgnoreAudioSkipsTheTrack(t *testing.T) {
	dec := &audioCountingDecoder{fakeDecoder: fakeDecoder{duration: 10, leadingAudio: 5}}
	s := newFFmpegSource(dec)
	if !s.HasAudio() {
		t.Fatal("the fake has no audio: the test measures nothing")
	}
	s.IgnoreAudio()
	if s.HasAudio() {
		t.Error("HasAudio() = true after IgnoreAudio")
	}
	var heard int
	s.SetAudioCallback(func([]byte) { heard++ })
	var frames int
	s.SetVideoCallback(func(VideoFrame) { frames++ })
	s.Decode(0)
	if frames != 1 {
		t.Errorf("%d video frames from one Decode past 5 audio packets, want 1", frames)
	}
	if dec.converted != 0 || heard != 0 {
		t.Errorf("%d audio packets converted and %d handed on, want none", dec.converted, heard)
	}
}
