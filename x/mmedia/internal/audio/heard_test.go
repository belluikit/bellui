package audio

import (
	"testing"
	"time"
)

// TestThePositionIsWhatIsHeard pins #1530: the position counted what the
// player had mixed into the device's queue as heard, and ran ahead of the
// sound by the device's delay, 123 to 152 ms on a Mac's speakers. Now it is
// what the player played less that queue, and OutputDelay reports the queue.
func TestThePositionIsWhatIsHeard(t *testing.T) {
	f := &fakePlayer{}
	o, _ := pullerOutput(f)
	o.WriteSamples(tone(time.Second, 1000))
	o.pull.Read(make([]byte, chunk))
	o.pull.Read(make([]byte, chunk))
	f.held = chunk / 2 // a chunk and a half played

	if got, want := o.PlaybackPosition(), playerChunk*3/2; got != want {
		t.Fatalf("position %v with no device delay; want %v, what the player played", got, want)
	}
	delay := audioBytes(DeviceSampleRate, 2, 130*time.Millisecond)
	f.queued = delay
	if got, want := o.PlaybackPosition(), playerChunk*3/2-130*time.Millisecond; got != want {
		t.Errorf("position %v with 130ms in the device's queue; want %v, what is heard", got, want)
	}
	if got := o.OutputDelay(); got != 130*time.Millisecond {
		t.Errorf("OutputDelay %v; want the 130ms queued", got)
	}
}

// What the device still has queued at the end of a track is the player's
// padding, silence, once the audio has been heard: it does not hold the
// position back from the track's end.
func TestQueuedPaddingIsNotUnheardAudio(t *testing.T) {
	f := &fakePlayer{}
	o, now := pullerOutput(f)
	o.WriteSamples(tone(100*time.Millisecond, 1000)) // the whole track
	o.pull.Read(make([]byte, chunk))                 // 100 ms of it, then 50 ms of silence
	*now = now.Add(playerChunk)
	f.held = 0 // all mixed

	f.queued = audioBytes(DeviceSampleRate, 2, 80*time.Millisecond) // 30 ms of audio and the silence
	if got := o.PlaybackPosition(); got != 70*time.Millisecond {
		t.Errorf("position %v with 30ms of the track and 50ms of padding queued; want 70ms", got)
	}
	f.queued = audioBytes(DeviceSampleRate, 2, 50*time.Millisecond) // only the padding
	if got := o.PlaybackPosition(); got != 100*time.Millisecond {
		t.Errorf("position %v with only padding queued; want the track's 100ms", got)
	}
}

// After a seek the device still sounds what it queued from before it. The
// position holds at the target meanwhile rather than going below it, so a
// slider that follows it does not jump back (#1530).
func TestASeekHoldsAtTheTargetWhileTheQueuePlaysOut(t *testing.T) {
	f := &fakePlayer{}
	o, now := pullerOutput(f)
	o.WriteSamples(tone(time.Second, 1000))
	o.pull.Read(make([]byte, chunk))
	*now = now.Add(playerChunk)
	f.held, f.queued = 0, audioBytes(DeviceSampleRate, 2, 100*time.Millisecond)

	o.Rebase(5 * time.Second)
	o.WriteSamples(tone(time.Second, 2000))
	if got := o.PlaybackPosition(); got != 5*time.Second {
		t.Errorf("position %v with the old position's 100ms still queued; want the 5s target", got)
	}
	o.pull.Read(make([]byte, chunk)) // the new position, all mixed and still queued
	*now = now.Add(playerChunk)
	f.queued = audioBytes(DeviceSampleRate, 2, 100*time.Millisecond) + chunk
	if got := o.PlaybackPosition(); got != 5*time.Second {
		t.Errorf("position %v, nothing of the new position heard; want 5s", got)
	}
	f.queued = chunk / 3 // the old audio and two thirds of the new one heard
	if got, want := o.PlaybackPosition(), 5*time.Second+playerChunk*2/3; got != want {
		t.Errorf("position %v; want %v", got, want)
	}
}

// Level is the loudness of what is sounding, so it lags what was mixed by the
// device's delay too.
func TestLevelIsWhatIsHeard(t *testing.T) {
	f := &fakePlayer{}
	o, now := pullerOutput(f)
	o.WriteSamples(tone(playerChunk, 16000)) // loud
	o.WriteSamples(tone(playerChunk, 1600))  // then quiet
	o.pull.Read(make([]byte, chunk))
	o.pull.Read(make([]byte, chunk))
	*now = now.Add(playerChunk)
	f.held = 0 // both mixed

	quiet := o.Level()
	f.queued = chunk + audioBytes(DeviceSampleRate, 2, 40*time.Millisecond) // the quiet chunk and the end of the loud one are queued
	loud := o.Level()
	if loud < 0.4 || quiet > 0.1 {
		t.Errorf("level %v with the loud chunk sounding and %v with the quiet one; want about 0.49 and 0.05", loud, quiet)
	}
}
