package source

import (
	"encoding/binary"
	"math"
	"testing"
	"time"
)

// avNoise is a video file whose sound is noise; see mkavnoise.sh.
const avNoise = "testdata/av_noise.mp4"

// plainAudio collects channel 0 of src's audio until it has frames frames,
// or src has ended, taking any video frames without converting them.
func plainAudio(src *FFmpegSource, frames int) []float64 {
	var got []float64
	src.SetAudioCallback(func(d []byte) {
		for f := 0; f+2*deviceChannels <= len(d); f += 2 * deviceChannels {
			got = append(got, float64(int16(binary.LittleEndian.Uint16(d[f:]))))
		}
	})
	if src.HasVideo() {
		src.SetVideoCallback(func(VideoFrame) {})
	}
	for len(got) < frames && !src.HasEnded() {
		src.Decode(0)
	}
	return got
}

// TestASeekLandsOnTheTargetsSample pins #1560: after a seek, a playback's
// audio starts on the target's sample. FFmpegSource.Seek stopped at the first
// packet at or past the target and dropped it, so the audio started one to two
// packets late, measured 43 ms for AAC and 12.5 ms for MP3, while the position
// said the target; in a video file, whose clock is its audio's, the picture
// led the sound by as much. A rewind, which is a seek to 0, skipped the first
// 46 ms of an AAC song.
//
// Each file's audio after a seek is cross-correlated against its decode from
// the start: the peak must be at the target's sample, or 1 sample off where a
// fresh 44.1-to-48 kHz resampler's phase rounds the other way. The first
// 10 ms are checked on their own too, so a late start padded with silence does
// not pass on the strength of what follows.
func TestASeekLandsOnTheTargetsSample(t *testing.T) {
	targets := []time.Duration{
		0, 12 * time.Millisecond, 23 * time.Millisecond, 30 * time.Millisecond, 100 * time.Millisecond,
		777 * time.Millisecond, 2 * time.Second, 2040 * time.Millisecond, // just past a keyframe of avNoise
		3300 * time.Millisecond, 4 * time.Second, 5500 * time.Millisecond, time.Second, 0,
	}
	for _, c := range []struct {
		path   string
		maxLag int
	}{
		{layerMP3, 3000},
		{layerAAC, 3000},
		{avNoise, 3000},
		// An 8 kHz MP3, whose frames are 72 ms: a lead of seekLead is under
		// four of them, short of what its decoder needs after a seek. It is a
		// 440 Hz tone, so a lag is only told apart within half its period.
		{"testdata/long.mp3", 50},
	} {
		path := c.path
		t.Run(path, func(t *testing.T) {
			ref := ownDecode(t, path)
			src, err := NewFFmpegSourceURL(path)
			if err != nil {
				t.Fatal(err)
			}
			defer src.Close()
			toDevice(t, src)
			for _, target := range targets {
				src.Seek(target)
				got := plainAudio(src, 4800)
				if len(got) < 4800 {
					t.Fatalf("seek to %v: %d frames before the end", target, len(got))
				}
				at := int(math.Round(target.Seconds() * deviceRate))
				if lag, corr := peak(got[:4800], ref, at, c.maxLag); lag < -1 || lag > 1 || corr < 0.6 {
					t.Errorf("seek to %v: the audio is its decode from the start at a lag of %d samples (%.1f ms, correlation %.3f); want 0 or ±1",
						target, lag, float64(lag)/48, corr)
				}
				c := corrAt(got[:480], ref, at)
				if target == 0 && path == layerAAC {
					// Pinned divergence (belluikit/goffmpeg#108): a seek to
					// the start of an audio-only M4A lands on its first
					// packet, past the priming one a decode from the open
					// begins with, so the first frame is decoded with nothing
					// to overlap and fades in. In place, but not the same
					// 23 ms. (A file with video seeks by its keyframe at 0,
					// before the priming packet, and matches.) When this
					// fails, the seek reaches the priming packet: drop the
					// exception.
					if c >= 0.6 {
						t.Errorf("seek to 0: the first 10 ms of AAC now match at %.3f; goffmpeg#108 is fixed, drop this exception", c)
					}
					continue
				}
				if c < 0.6 {
					t.Errorf("seek to %v: the first 10 ms match at %.3f; want above 0.6, not a gap", target, c)
				}
			}
		})
	}
}

// TestARewindPlaysTheWholeSong: a seek to 0 then decoding to the end gives as
// many samples as decoding from the start, so nothing at the start is skipped,
// and a song that loops or is stopped and played again is whole.
func TestARewindPlaysTheWholeSong(t *testing.T) {
	for _, path := range []string{layerMP3, layerAAC, avNoise} {
		want := len(ownDecode(t, path))
		src, err := NewFFmpegSourceURL(path)
		if err != nil {
			t.Fatal(err)
		}
		toDevice(t, src)
		plainAudio(src, deviceRate) // a second in, as before a Stop
		src.Rewind()
		if got := len(plainAudio(src, 2*want)); got != want {
			t.Errorf("%s: %d frames after a rewind; want the %d from the start (%+.1f ms)", path, got, want, float64(got-want)/48)
		}
		src.Close()
	}
}

// TestASeekIntoTheLastFrame: a seek past the start of the last packet reaches
// the end while it decodes to the target, and what is left of the audio after
// the target still plays, on its sample, rather than nothing. In a layered
// source too, whose layer then has ended at the seek.
func TestASeekIntoTheLastFrame(t *testing.T) {
	// 4 ms: the AAC's last frame is stamped 9.3 ms before its end, and a
	// target before that stops on the frame rather than at the end.
	const left = 4 * time.Millisecond
	for _, path := range []string{layerMP3, layerAAC, avNoise} {
		ref := ownDecode(t, path)
		src, err := NewFFmpegSourceURL(path)
		if err != nil {
			t.Fatal(err)
		}
		toDevice(t, src)
		target := time.Duration(len(ref))*time.Second/deviceRate - left
		at := int(math.Round(target.Seconds() * deviceRate))
		src.Seek(target)
		got := plainAudio(src, 2*len(ref))
		if want := len(ref) - at; len(got) < want-1 || len(got) > want+1 {
			t.Errorf("%s: %d frames after a seek %v before the end; want %d", path, len(got), left, want)
		} else if lag, corr := peak(got[:150], ref, at, 100); lag < -1 || lag > 1 || corr < 0.6 {
			t.Errorf("%s: the last %v at a lag of %d (correlation %.3f); want 0 or ±1", path, left, lag, corr)
		}
		src.Close()
	}

	// The AAC as the song: an MP3's timestamps run 25 ms ahead of its audio,
	// so its last frame is stamped past the target and the seek stops there.
	s := layered(t, true, nil, layerAAC, layerMP3)
	song := len(ownDecode(t, layerAAC))
	target := time.Duration(song)*time.Second/deviceRate - left
	s.Seek(target)
	got := collect(s, 2*song)
	if want := song - int(math.Round(target.Seconds()*deviceRate)); len(got[0]) < want-1 || len(got[0]) > want+1 || energy(got[0]) == 0 {
		t.Errorf("layered: %d frames (energy %v) after a seek %v before the end; want %d of the song", len(got[0]), energy(got[0]), left, want)
	}
}

// TestAnInterruptWhileCalibratingCountsAgain: the timestamps' offset is
// counted on the first frames from the start. An interrupt before it is
// counted reopens the decoder at the start for the next seek, and the count
// starts again with it; carried on, it counted the old decoder's frames as
// the new one's, and a seek landed that many frames off.
func TestAnInterruptWhileCalibratingCountsAgain(t *testing.T) {
	for _, path := range []string{layerMP3, layerAAC} {
		ref := ownDecode(t, path)
		src, err := NewFFmpegSourceURL(path)
		if err != nil {
			t.Fatal(err)
		}
		toDevice(t, src)
		src.SetAudioCallback(func([]byte) {})
		for range 3 {
			src.Decode(0) // three packets: part of the count
		}
		src.Interrupt()
		src.Seek(2 * time.Second)
		got := plainAudio(src, 4800)
		if lag, corr := peak(got, ref, 2*deviceRate, 4000); lag < -1 || lag > 1 || corr < 0.6 {
			t.Errorf("%s: after an interrupt while calibrating, a seek to 2s landed at a lag of %d (correlation %.3f); want 0 or ±1", path, lag, corr)
		}
		src.Close()
	}
}
