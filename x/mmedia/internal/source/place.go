package source

import (
	"math"
	"time"
)

// audioPlace puts a stream's audio on the exact sample after a seek (#1560).
//
// A seek cannot land on a sample by itself. The demuxer lands on a packet, and
// a packet is 1152 samples of MP3 or 1024 of AAC; FFmpegSource.Seek used to
// stop at the first packet at or past the target and drop it, so audio started
// between one and two packets late, 46 ms for AAC, while the position said the
// target. So the stream is moved to before the target instead, and its audio
// is trimmed to the target by the frames' timestamps.
//
// A timestamp is not where a frame's audio lands, though. Measured at 48 kHz,
// an MP3 frame's runs 1220 samples ahead of its audio (the encoder delay a
// timestamp does not count, plus what the resampler holds back), an AAC
// frame's 17. So the offset, k, is measured on the stream's first frames from
// the start (calibrate), and after a seek the second frame is placed by it,
// the first going just before it: the first frame after a seek starts a fresh
// resampler, which does not yet hold any samples back, and an MP3's first
// frame of the file has a timestamp of 0 while its audio is short by the
// encoder delay. Measured on MP3 and AAC at 44.1 kHz, at targets from 0 to the
// end: placed this way, the audio matches the stream's decode from the start
// at lag 0, or 1 sample where the 44.1-to-48 kHz ratio rounds the other way.
//
// One case is placed right but not decoded the same: a seek to the very start
// of an audio-only M4A lands past its priming packet, so the first 23 ms fade
// in (belluikit/goffmpeg#108, pinned in TestASeekLandsOnTheTargetsSample).
//
// Each stream's time starts at its own first decoded sample. FFmpeg removes an
// MP3's encoder delay and an AAC's priming only when the file says how long
// they are (a LAME header, an MP4 edit list), so a file that does not say
// starts that much late: measured, 25 ms for an MP3 with no LAME header and
// 23 ms for raw AAC (.aac).
type audioPlace struct {
	// k turns a frame's timestamp into where its audio starts in the stream's
	// own time, in frames: timestamp x rate - k. frame is how long a decoded
	// frame lasts.
	k          float64
	frame      time.Duration
	calibrated bool

	// fromStart says decoding has run on from the start of the stream, with
	// no seek, so its frames can calibrate k: decoded counts the sample frames
	// they held, and sum the offsets of those after the first.
	fromStart       bool
	frames, n       int
	decoded         int64
	sum, first, end float64

	// After a seek, until place has found where the audio is: the target, in
	// sample frames, and the first frame decoded since, with its timestamp.
	placing  bool
	target   int64
	held     []byte
	heldPTS  float64
	heldSeen bool
	skip     int64 // sample frames still to drop before the target, once placed
}

// seekLead is how far before the target an audio stream is moved, at least:
// an MP3 decoder needs about three frames after a seek before its output is
// right (its bit reservoir; measured at 44.1 kHz, the first three frames are
// wrong and the fourth within 4%), and an AAC one needs one (the overlap with
// the frame before). 250 ms is ten MP3 frames at 44.1 kHz, and covers Opus's
// 80 ms preroll. A stream whose frames are long, as an 8 kHz MP3's 72 ms are,
// is moved leadFrames of them before instead.
const seekLead = 250 * time.Millisecond

// leadFrames is how many of the stream's own frames it is moved before a
// target, at least.
const leadFrames = 6

// calibrationFrames is how many decoded frames from the start calibrate k;
// the first is not used.
const calibrationFrames = 8

// lead is how far before a target to move the stream. A file with video is
// not moved before it: its seek lands on the keyframe at or before the
// target, whose audio comes before it, and a lead would take a whole GOP of
// decoding more whenever a keyframe fell inside it.
func (a *audioPlace) lead(video bool) time.Duration {
	if video {
		return 0
	}
	return max(seekLead, leadFrames*a.frame)
}

// observe counts a frame decoded from the start, at timestamp pts, holding
// frames sample frames, towards k.
func (a *audioPlace) observe(pts float64, frames int, rate int) {
	if a.calibrated || !a.fromStart {
		return
	}
	if a.frames > 0 {
		a.sum += pts*float64(rate) - float64(a.decoded)
		a.n++
		if a.n == 1 {
			a.first = pts
		}
		a.end = pts
	}
	a.decoded += int64(frames)
	a.frames++
	if a.frames >= calibrationFrames {
		a.finish()
	}
}

// finish ends calibration with what has been counted. A stream too short to
// have a second frame keeps k at 0, and a seek in it is off by its
// resampler's few samples.
func (a *audioPlace) finish() {
	if a.n > 0 {
		a.k = a.sum / float64(a.n)
	}
	if a.n > 1 {
		a.frame = time.Duration((a.end - a.first) / float64(a.n-1) * float64(time.Second))
	}
	a.calibrated = true
}

// restart forgets what was counted from the start, for a decoder opened
// again, at the start, before calibration finished.
func (a *audioPlace) restart() {
	if !a.calibrated {
		a.fromStart, a.frames, a.n, a.decoded, a.sum = true, 0, 0, 0, 0
	}
}

// start begins placing after a seek to target, in sample frames.
func (a *audioPlace) start(target int64) {
	a.fromStart = false
	a.placing, a.target = true, target
	a.held, a.heldSeen, a.skip = a.held[:0], false, 0
}

// add takes a decoded frame of fb bytes per sample frame, at timestamp pts,
// and returns what of it, and of the frame held before it, is to be played.
func (a *audioPlace) add(data []byte, pts float64, rate, fb int) []byte {
	if !a.placing {
		return a.trim(data, fb)
	}
	if !a.heldSeen {
		a.held, a.heldPTS, a.heldSeen = append(a.held[:0], data...), pts, true
		return nil
	}
	at := int64(math.Round(pts*float64(rate)-a.k)) - int64(len(a.held)/fb)
	return a.place(at, data, fb)
}

// place puts the held frame at sample frame at, next after it, and returns
// what of them is from the target on. Audio that begins after the target,
// which only the start of a file has done (an MP4's first packet), is led by
// silence, so the stream still starts on the target's sample.
func (a *audioPlace) place(at int64, next []byte, fb int) []byte {
	a.placing = false
	a.skip = a.target - at
	var out []byte
	if a.skip < 0 {
		out = make([]byte, -a.skip*int64(fb), -a.skip*int64(fb)+int64(len(a.held)+len(next)))
		a.skip = 0
	}
	out = append(out, a.trim(a.held, fb)...)
	out = append(out, a.trim(next, fb)...)
	a.held = a.held[:0]
	return out
}

// trim is data less what is before the target.
func (a *audioPlace) trim(data []byte, fb int) []byte {
	if drop := min(a.skip, int64(len(data)/fb)); drop > 0 {
		data = data[drop*int64(fb):]
		a.skip -= drop
	}
	if a.skip > 0 {
		return nil
	}
	return data
}
