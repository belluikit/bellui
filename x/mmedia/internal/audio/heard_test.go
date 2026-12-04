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

// TestExtraDelayIsAddedToTheReported pins #1718: a Bluetooth headset that
// reports no delay of its own left the sound 437 ms behind the position on an
// Android phone, filmed. SetExtraDelay adds what the platform leaves out to
// what it reports: the position is that much earlier, and OutputDelay is the
// sum, so the position and OutputDelay still add up to what the player played.
func TestExtraDelayIsAddedToTheReported(t *testing.T) {
	t.Cleanup(func() { SetExtraDelay(0) })
	f := &fakePlayer{}
	o, now := pullerOutput(f)
	o.WriteSamples(tone(3*time.Second, 1000))
	for range 6 {
		o.pull.Read(make([]byte, chunk))
	}
	*now = now.Add(playerChunk)
	f.held = 0 // 900 ms mixed
	f.queued = audioBytes(DeviceSampleRate, 2, 130*time.Millisecond)

	SetExtraDelay(440 * time.Millisecond)
	if got, want := o.PlaybackPosition(), 900*time.Millisecond-570*time.Millisecond; got != want {
		t.Errorf("position %v with 130ms reported and 440ms extra; want %v", got, want)
	}
	if got := o.OutputDelay(); got != 570*time.Millisecond {
		t.Errorf("OutputDelay %v; want the 130ms reported and the 440ms extra", got)
	}

	// A negative extra, for a device that over-reports, takes the delay down
	// to zero and no further.
	SetExtraDelay(-200 * time.Millisecond)
	if got := o.OutputDelay(); got != 0 {
		t.Errorf("OutputDelay %v with 130ms reported and -200ms extra; want 0", got)
	}
	if got := o.PlaybackPosition(); got != 900*time.Millisecond {
		t.Errorf("position %v with no delay left; want the 900ms played", got)
	}
}

// The extra delay is clamped to MaxExtraDelay, so that with a long reported
// delay on top what is heard still lies within the pulls the puller
// remembers, and the position is found.
func TestExtraDelayIsClampedWithinThePullHistory(t *testing.T) {
	t.Cleanup(func() { SetExtraDelay(0) })
	SetExtraDelay(5 * time.Second)
	if got := ExtraDelay(); got != MaxExtraDelay {
		t.Fatalf("ExtraDelay %v after setting 5s; want it clamped to %v", got, MaxExtraDelay)
	}
	SetExtraDelay(-5 * time.Second)
	if got := ExtraDelay(); got != -MaxExtraDelay {
		t.Fatalf("ExtraDelay %v after setting -5s; want it clamped to %v", got, -MaxExtraDelay)
	}

	f := &fakePlayer{}
	o, now := pullerOutput(f)
	o.WriteSamples(tone(3*time.Second, 1000))
	for range 16 { // 2.4 s
		o.pull.Read(make([]byte, chunk))
	}
	*now = now.Add(playerChunk)
	f.held = 0 // all mixed
	f.queued = audioBytes(DeviceSampleRate, 2, time.Second)

	SetExtraDelay(5 * time.Second)
	if got := o.PlaybackPosition(); got != 400*time.Millisecond {
		t.Errorf("position %v with 1s reported and the most extra, 1s, after 2.4s mixed; want 400ms", got)
	}
}
