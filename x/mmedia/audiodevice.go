package mmedia

import (
	"time"

	"github.com/belluikit/bellui/x/mmedia/v2/internal/audio"
	"github.com/belluikit/bellui/x/mmedia/v2/internal/pipeline"
)

// SetAudioDeviceChannels opts in to surround output: it sets the channel count
// the audio device is opened with, 6 for 5.1 or 8 for 7.1, in place of the
// default, stereo. Without it a surround stream is downmixed to stereo, which
// any output device plays. Every stream is converted to the device's channels
// by FFmpeg's swresample, so with a surround device a stereo stream plays on
// the front left and right.
//
// Call it before the first player with audio is built. A process has one audio
// device, opened by that player and never reopened (the oto library allows
// one), so after that SetAudioDeviceChannels returns an error unless n is the
// count already in use, and the device keeps its count. n must be positive.
//
// A device that refuses n channels fails the first player with audio, and the
// same error is returned by every later one, stereo files included, until the
// process restarts. Ask for surround only for an output known to take it.
func SetAudioDeviceChannels(n int) error {
	return pipeline.SetDeviceChannels(n)
}

// SetExtraOutputDelay adds d to the output delay the platform reports
// (OutputDelay), for an output that plays later than the platform knows. A
// Bluetooth headset that does not report its own delay is one: with one such
// headset on an Android phone, the sound came 437 ms after the position,
// filmed, while the platform reported about 260 ms in all (bellui#1718).
// Nothing on the device can measure what is missing, so the value comes from
// the user, as a sync setting the app keeps for each headset and sets when the
// output changes. Set 0 for an output that needs none.
//
// It applies to every player at once, as the process has one audio device.
// CurrentTime, and the picture paced on it, come d earlier, and OutputDelay
// includes d, so CurrentTime plus OutputDelay is still what has been handed to
// the device. Do not take d off CurrentTime again. d is clamped to ±1 s. A
// negative d is for an output that plays sooner than the platform reports; the
// delay does not go below zero. d is added where the platform reports no delay
// too (Windows today).
//
// Experimental: its shape may change. It is one value for the whole process,
// which the app has to change when the output does, and a value x/mmedia keeps
// for each output device may replace it. The stable alternative is to correct
// CurrentTime in the app, which reaches what the app draws but not the
// picture.
func SetExtraOutputDelay(d time.Duration) {
	audio.SetExtraDelay(d)
}

// ExtraOutputDelay is the delay SetExtraOutputDelay set, as clamped.
//
// Experimental: see SetExtraOutputDelay.
func ExtraOutputDelay() time.Duration {
	return audio.ExtraDelay()
}
